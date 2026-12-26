// SPDX-License-Identifier: Apache-2.0

package picture

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
)

// cleaned is a picture without its metadata, and what of the metadata is needed to turn it.
type cleaned struct {
	data []byte
	// orientation is the EXIF orientation, 1 to 8. 1 means that the picture stands right.
	orientation int
	// animated is set for a PNG or WebP with more than one frame, which is never turned.
	animated bool
	// jpegProfile holds the APP2 segments of the color profile of a JPEG.
	jpegProfile []byte
	// pngColor holds the color chunks of a PNG.
	pngColor []byte
	// webpProfile holds the color profile of a WebP.
	webpProfile []byte
}

// Clean removes the metadata of a picture that passed Inspect, such as the place, the device and the
// time, and applies its EXIF orientation. It keeps only the blocks that are needed to show the
// picture, so an unknown block is dropped. The picture is encoded again only when it has to be
// turned: see turn. One picture at a time is turned, and the wait for that ends with ctx or after a
// fixed time, with ErrBusy.
func Clean(ctx context.Context, img Image) (Image, error) {
	var (
		c   cleaned
		err error
	)
	switch img.Type {
	case TypeJPEG:
		c, err = cleanJPEG(img.Data)
	case TypePNG:
		c, err = cleanPNG(img.Data)
	case TypeGIF:
		c, err = cleanGIF(img.Data)
	case TypeWebP:
		c, err = cleanWebP(img.Data)
	default:
		return Image{}, ErrUnsupported
	}
	if err != nil {
		return Image{}, err
	}
	out := img
	out.Data = c.data
	// The header of the result must say what Inspect accepted: the limits of the size hold for what
	// is decoded and stored, also when a crafted file reads differently without its dropped blocks.
	if w, h, err := size(out.Type, out.Data); err != nil || w != img.Width || h != img.Height {
		return Image{}, unreadable("the size changes without the metadata")
	}
	if c.orientation <= 1 || c.animated {
		return out, nil
	}
	return turn(ctx, out, c)
}

func unreadable(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrUnreadable, fmt.Sprintf(format, args...))
}

// JPEG markers, the byte after 0xFF.
const (
	markerTEM   = 0x01
	markerSOF0  = 0xc0
	markerJPG   = 0xc8
	markerSOF15 = 0xcf
	markerRST0  = 0xd0
	markerRST7  = 0xd7
	markerSOI   = 0xd8
	markerEOI   = 0xd9
	markerSOS   = 0xda
	markerDRI   = 0xdd
	markerAPP0  = 0xe0
	markerAPP1  = 0xe1
	markerAPP2  = 0xe2
	markerAPP14 = 0xee
)

const (
	exifHeader = "Exif\x00\x00"
	iccHeader  = "ICC_PROFILE\x00"
	jfifHeader = "JFIF\x00"
	// jfifSize is the payload of a JFIF segment without its thumbnail.
	jfifSize = 14
	// maxScans bounds the work of a decoder: each scan of a progressive JPEG walks over all of its
	// blocks, and a scan is only a few bytes. Encoders write about 10.
	maxScans = 100
)

// cleanJPEG keeps the markers that a decoder needs, the scan data, the JFIF, Adobe and color profile
// segments, and nothing after the end marker. A file that ends inside its scan data gets an end
// marker, because browsers show such files.
func cleanJPEG(data []byte) (cleaned, error) {
	c := cleaned{orientation: 1}
	if len(data) < 2 || data[0] != 0xff || data[1] != markerSOI {
		return c, unreadable("no start marker")
	}
	out := append(make([]byte, 0, len(data)+2), 0xff, markerSOI)
	seenExif, seenScanData := false, false
	scans := 0
	for p := 2; p < len(data); {
		// Bytes between two segments that belong to none are dropped, as are fill bytes.
		if data[p] != 0xff {
			p++
			continue
		}
		if p+1 >= len(data) {
			break
		}
		m := data[p+1]
		switch {
		case m == 0xff:
			p++
			continue
		case m == markerEOI:
			p = len(data)
			continue
		case m == 0x00 || m == markerTEM || (m >= markerRST0 && m <= markerRST7):
			p += 2
			continue
		case m == markerSOI:
			return c, unreadable("a second start marker")
		}
		if p+4 > len(data) {
			return c, unreadable("truncated segment")
		}
		length := int(binary.BigEndian.Uint16(data[p+2:]))
		end := p + 2 + length
		if length < 2 || end > len(data) {
			return c, unreadable("segment length past the end")
		}
		segment, payload := data[p:end], data[p+4:end]
		p = end
		switch {
		case m == markerSOS:
			if scans++; scans > maxScans {
				return c, unreadable("more than %d scans", maxScans)
			}
			out = append(out, segment...)
			next := endOfScan(data, p)
			scan := data[p:next]
			// A file that was cut off can end in the first byte of a marker.
			if next == len(data) {
				scan = bytes.TrimRight(scan, "\xff")
			}
			seenScanData = seenScanData || len(scan) > 0
			out = append(out, scan...)
			p = next
		case m >= markerSOF0 && m <= markerSOF15 && m != markerJPG, m > markerSOS && m <= markerDRI:
			out = append(out, segment...)
		case m == markerAPP14 && bytes.HasPrefix(payload, []byte("Adobe")):
			out = append(out, segment...)
		case m == markerAPP2 && bytes.HasPrefix(payload, []byte(iccHeader)):
			out = append(out, segment...)
			c.jpegProfile = append(c.jpegProfile, segment...)
		case m == markerAPP0 && bytes.HasPrefix(payload, []byte(jfifHeader)) && len(payload) >= jfifSize:
			out = append(out, 0xff, markerAPP0, 0, jfifSize+2)
			out = append(out, payload[:jfifSize-2]...)
			// No thumbnail: it is a second copy of the picture.
			out = append(out, 0, 0)
		case m == markerAPP1 && !seenExif && bytes.HasPrefix(payload, []byte(exifHeader)):
			seenExif = true
			c.orientation = exifOrientation(payload[len(exifHeader):])
		}
	}
	if !seenScanData {
		return c, unreadable("no image data")
	}
	out = append(out, 0xff, markerEOI)
	c.data = out
	return c, nil
}

// endOfScan returns where the scan data that starts at p ends: at the next marker that is no restart
// marker, or at the end of the data.
func endOfScan(data []byte, p int) int {
	for ; p < len(data); p++ {
		if data[p] != 0xff || p+1 >= len(data) {
			continue
		}
		switch m := data[p+1]; {
		case m == 0x00 || (m >= markerRST0 && m <= markerRST7):
			p++
		case m != 0xff:
			return p
		}
	}
	return len(data)
}

const pngSignature = "\x89PNG\r\n\x1a\n"

// pngKept are the chunks of a PNG that stay. The value says whether the chunk describes the colors
// of the picture and goes into a turned one as well.
var pngKept = map[string]bool{
	"IHDR": false, "PLTE": false, "tRNS": false, "IDAT": false, "IEND": false,
	"gAMA": true, "cHRM": true, "sRGB": true, "iCCP": true, "cICP": true, "mDCV": true, "cLLI": true,
	// sBIT describes the depth of the channels, which a turned picture does not keep.
	"sBIT": false, "bKGD": false, "pHYs": false,
	"acTL": false, "fcTL": false, "fdAT": false,
}

// cleanPNG keeps the chunks of pngKept, up to the end chunk. A PNG may hold one color profile, so
// only the first one is kept and looked at.
func cleanPNG(data []byte) (cleaned, error) {
	c := cleaned{orientation: 1}
	if !bytes.HasPrefix(data, []byte(pngSignature)) {
		return c, unreadable("no signature")
	}
	out := append(make([]byte, 0, len(data)), pngSignature...)
	seenExif, seenData, seenProfile := false, false, false
	for p := len(pngSignature); ; {
		// A chunk is a length, a type, the data and a checksum.
		if len(data)-p < 12 {
			return c, unreadable("truncated chunk")
		}
		length := int(binary.BigEndian.Uint32(data[p:]))
		if length < 0 || length > len(data)-p-12 {
			return c, unreadable("chunk length past the end")
		}
		typ, chunk, payload := string(data[p+4:p+8]), data[p:p+12+length], data[p+8:p+8+length]
		p += len(chunk)
		if typ == "eXIf" && !seenExif {
			seenExif = true
			c.orientation = exifOrientation(payload)
		}
		color, keep := pngKept[typ]
		if !keep || (typ == "iCCP" && seenProfile) {
			continue
		}
		seenProfile = seenProfile || typ == "iCCP"
		out = append(out, chunk...)
		if color && (typ != "iCCP" || isRGBProfile(inflateProfileHeader(payload))) {
			c.pngColor = append(c.pngColor, chunk...)
		}
		switch typ {
		case "IDAT":
			seenData = seenData || length > 0
		case "acTL":
			c.animated = true
		case "IEND":
			if !seenData {
				return c, unreadable("no image data")
			}
			c.data = out
			return c, nil
		}
	}
}

// GIF block introducers and extension labels.
const (
	gifExtension      = 0x21
	gifImage          = 0x2c
	gifTrailer        = 0x3b
	gifGraphicControl = 0xf9
	gifPlainText      = 0x01
	gifApplication    = 0xff
)

// cleanGIF keeps the header, the color tables, the frames with their graphic control blocks and the
// loop count, up to the trailer.
func cleanGIF(data []byte) (cleaned, error) {
	c := cleaned{orientation: 1}
	// The header and the logical screen descriptor.
	const screenEnd = 13
	if len(data) < screenEnd || (string(data[:6]) != "GIF87a" && string(data[:6]) != "GIF89a") {
		return c, unreadable("no header")
	}
	p := screenEnd + colorTableSize(data[10])
	if p > len(data) {
		return c, unreadable("truncated color table")
	}
	out := append(make([]byte, 0, len(data)), data[:p]...)
	// control is the graphic control block that waits for its frame.
	var control []byte
	seenData := false
	for p < len(data) {
		switch data[p] {
		case gifTrailer:
			if !seenData {
				return c, unreadable("no image data")
			}
			out = append(out, gifTrailer)
			c.data = out
			return c, nil
		case gifImage:
			// The descriptor, a color table of its own, the code size and the data.
			if len(data)-p < 10 {
				return c, unreadable("truncated image descriptor")
			}
			start := p
			p += 10 + colorTableSize(data[p+9]) + 1
			blocks, end, err := subBlocks(data, p)
			if err != nil {
				return c, err
			}
			seenData = seenData || len(blocks) > 0
			out = append(out, control...)
			out = append(out, data[start:end]...)
			control, p = nil, end
		case gifExtension:
			if len(data)-p < 2 {
				return c, unreadable("truncated extension")
			}
			label := data[p+1]
			blocks, end, err := subBlocks(data, p+2)
			if err != nil {
				return c, err
			}
			p = end
			switch {
			case label == gifGraphicControl && len(blocks) > 0 && len(blocks[0]) == 4:
				control = append([]byte{gifExtension, gifGraphicControl, 4}, blocks[0]...)
				control = append(control, 0)
			case label == gifPlainText:
				// The control block before it belongs to the text, which is dropped.
				control = nil
			case label == gifApplication:
				out = appendLoop(out, blocks)
			}
		default:
			return c, unreadable("unknown block %#x", data[p])
		}
	}
	return c, unreadable("no trailer")
}

// colorTableSize is the size of the color table that the packed field of a descriptor announces.
func colorTableSize(packed byte) int {
	if packed&0x80 == 0 {
		return 0
	}
	return 3 << (packed&0x07 + 1)
}

// subBlocks reads the data sub-blocks that start at p, and returns them and the position after the
// block of length zero that ends them.
func subBlocks(data []byte, p int) ([][]byte, int, error) {
	var blocks [][]byte
	for p < len(data) {
		n := int(data[p])
		p++
		if n == 0 {
			return blocks, p, nil
		}
		if n > len(data)-p {
			break
		}
		blocks = append(blocks, data[p:p+n])
		p += n
	}
	return nil, 0, unreadable("truncated data blocks")
}

// appendLoop writes an application extension again when it is the loop count of an animation, and
// only the loop count: the block can hold more.
func appendLoop(out []byte, blocks [][]byte) []byte {
	if len(blocks) < 2 {
		return out
	}
	name := string(blocks[0])
	if name != "NETSCAPE2.0" && name != "ANIMEXTS1.0" {
		return out
	}
	for _, b := range blocks[1:] {
		if len(b) == 3 && b[0] == 1 {
			out = append(out, gifExtension, gifApplication, byte(len(name))) //nolint:gosec // One of the two names above.
			out = append(out, name...)
			out = append(out, 3)
			out = append(out, b...)
			return append(out, 0)
		}
	}
	return out
}

const (
	riffHeader = 12
	// Bits of the flags in a VP8X chunk.
	webpXMPBit  = 0x04
	webpEXIFBit = 0x08
)

// cleanWebP keeps the chunks that hold the picture and its color profile, up to the length in the
// RIFF header.
func cleanWebP(data []byte) (cleaned, error) {
	c := cleaned{orientation: 1}
	if len(data) < riffHeader || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return c, unreadable("not a webp container")
	}
	size := int(binary.LittleEndian.Uint32(data[4:]))
	if size < 4 || size > len(data)-8 {
		return c, unreadable("file length past the end")
	}
	data = data[:8+size]
	out := append(make([]byte, 0, len(data)+1), data[:riffHeader]...)
	seenExif, seenData := false, false
	for p := riffHeader; p < len(data); {
		if len(data)-p < 8 {
			return c, unreadable("truncated chunk")
		}
		fourcc := string(data[p : p+4])
		length := int(binary.LittleEndian.Uint32(data[p+4:]))
		if length < 0 || length > len(data)-p-8 {
			return c, unreadable("chunk length past the end")
		}
		payload := data[p+8 : p+8+length]
		// A chunk of odd length is followed by a padding byte, which the last one may lack.
		p += 8 + length + length&1
		switch fourcc {
		case "VP8X":
			if length < 10 {
				return c, unreadable("short extended header")
			}
			payload = bytes.Clone(payload)
			payload[0] &^= webpEXIFBit | webpXMPBit
		case "VP8 ", "VP8L":
			seenData = seenData || length > 0
		case "ANMF":
			seenData = seenData || length > 0
			c.animated = true
		case "ANIM":
			c.animated = true
		case "ICCP":
			c.webpProfile = payload
		case "ALPH":
		case "EXIF":
			if !seenExif {
				seenExif = true
				// Some writers put the header of a JPEG segment in front.
				c.orientation = exifOrientation(bytes.TrimPrefix(payload, []byte(exifHeader)))
			}
			continue
		default:
			continue
		}
		out = append(out, fourcc...)
		out = binary.LittleEndian.AppendUint32(out, uint32(length)) //nolint:gosec // Read from 32 bits above.
		out = append(out, payload...)
		if length&1 == 1 {
			out = append(out, 0)
		}
	}
	if !seenData {
		return c, unreadable("no image data")
	}
	binary.LittleEndian.PutUint32(out[4:], uint32(len(out)-8)) //nolint:gosec // At most MaxBytes and a byte.
	c.data = out
	return c, nil
}

// exifOrientation reads the orientation from the first directory of an EXIF block, which is a TIFF
// structure. A missing, broken or unknown value is 1.
func exifOrientation(tiff []byte) int {
	const (
		tagOrientation = 0x0112
		typeShort      = 3
		entrySize      = 12
	)
	if len(tiff) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(tiff[:4]) {
	case "II*\x00":
		order = binary.LittleEndian
	case "MM\x00*":
		order = binary.BigEndian
	default:
		return 1
	}
	ifd := int(order.Uint32(tiff[4:]))
	if ifd < 8 || ifd > len(tiff)-2 {
		return 1
	}
	entries := tiff[ifd+2:]
	for i := range int(order.Uint16(tiff[ifd:])) {
		if (i+1)*entrySize > len(entries) {
			break
		}
		e := entries[i*entrySize:]
		if order.Uint16(e) != tagOrientation {
			continue
		}
		v := int(order.Uint16(e[8:]))
		if order.Uint16(e[2:]) != typeShort || order.Uint32(e[4:]) != 1 || v < 1 || v > 8 {
			return 1
		}
		return v
	}
	return 1
}
