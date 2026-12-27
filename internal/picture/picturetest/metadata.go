// SPDX-License-Identifier: Apache-2.0

package picturetest

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"slices"
)

// Marker is the text that stands for the metadata of a person in the fixtures, such as a place.
const Marker = "SECRET-PLACE"

// The colors of the quadrants of Corners: top left, top right, bottom left, bottom right.
var (
	Red   = color.RGBA{R: 255, A: 255}
	Green = color.RGBA{G: 255, A: 255}
	Blue  = color.RGBA{B: 255, A: 255}
	White = color.RGBA{R: 255, G: 255, B: 255, A: 255}
)

// GrowsWhenTurned returns a PNG within the limits of an upload whose turned copy is over the limit
// of the object store: noise in 256 colors with transparency takes one byte per pixel before the
// turn and four after it.
func GrowsWhenTurned() []byte {
	palette := make(color.Palette, 256)
	noise := rand.NewChaCha8([32]byte{})
	for i := range palette {
		v := noise.Uint64()
		// Values around the middle make the encoder filter the rows of the turned copy, and the
		// differences of noise do not repeat.
		mid := func(shift int) byte { return 96 + byte(v>>shift&63) }
		palette[i] = color.NRGBA{R: mid(0), G: mid(8), B: mid(16), A: mid(24)}
	}
	img := image.NewPaletted(image.Rect(0, 0, 2560, 2040), palette)
	_, _ = noise.Read(img.Pix) // never fails
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return PNGWith(buf.Bytes(), PNGChunk("eXIf", EXIF(binary.BigEndian, 6)))
}

// Corners returns a picture with a color of its own in each quadrant, so a turn or a mirror shows.
func Corners(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	quadrants := [2][2]color.RGBA{{Red, Green}, {Blue, White}}
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, quadrants[2*y/h][2*x/w])
		}
	}
	return img
}

// CornersJPEG returns Corners as a JPEG.
func CornersJPEG(w, h int) []byte {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, Corners(w, h), &jpeg.Options{Quality: 95}); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// CornersPNG returns Corners as a PNG.
func CornersPNG(w, h int) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, Corners(w, h)); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// Go cannot write WebP, so real files of 32 by 16 pixels are kept here. Two are lossless: Corners,
// and the same with a bottom right quadrant that is fully transparent. Two are lossy, with the
// quadrants black, white, gray (128) and red (200, 40, 40), once more with the last one fully
// transparent.
const (
	webpCorners      = "\x52\x49\x46\x46\xdc\x00\x00\x00\x57\x45\x42\x50\x56\x50\x38\x4c\xcf\x00\x00\x00\x2f\x1f\xc0\x03\x10\x38\xc0\xff\x01\xfe\x0f\xf0\xdf\xff\x90\x24\x49\x92\x24\x49\x4a\x92\x24\x49\x92\x24\x91\x24\x49\x92\x24\x49\x4a\x92\x24\x49\x92\x24\x91\x24\x49\x92\x24\x49\x4a\x92\x24\x49\x92\x24\x91\x24\x49\x92\x24\x49\x4a\x92\x24\x49\x92\x24\x91\x24\x49\x92\x24\x49\x4a\x92\x24\x49\x92\x24\x91\x24\x49\x92\x24\x49\x4a\x92\x24\x49\x92\x24\x91\x24\x49\x92\x24\x49\x4a\x92\x24\x49\x92\x24\x91\x24\x49\x92\x24\x49\x4a\x92\x24\x49\x92\x24\x21\x49\x92\x24\x49\x92\xfc\xff\xff\xff\xff\xff\x27\x49\x92\x24\x49\x92\xfc\xff\xff\xff\xff\xff\x27\x49\x92\x24\x49\x92\xfc\xff\xff\xff\xff\xff\x27\x49\x92\x24\x49\x92\xfc\xff\xff\xff\xff\xff\x27\x49\x92\x24\x49\x92\xfc\xff\xff\xff\xff\xff\x27\x49\x92\x24\x49\x92\xfc\xff\xff\xff\xff\xff\x27\x49\x92\x24\x49\x92\xfc\xff\xff\xff\xff\xff\x27\x49\x92\x24\x49\x92\xfc\xff\xff\xff\xff\xff\x07\x00"
	webpCornersAlpha = "\x52\x49\x46\x46\x1c\x01\x00\x00\x57\x45\x42\x50\x56\x50\x38\x4c\x10\x01\x00\x00\x2f\x1f\xc0\x03\x10\x38\xc0\xff\x01\xfe\x0f\xf0\x7f\x80\xff\x50\x55\x55\x55\x55\x55\x55\x55\xcd\xcc\xcc\xcc\xcc\xcc\xcc\xcc\x54\x55\x55\x55\x55\x55\x55\x55\xcd\xcc\xcc\xcc\xcc\xcc\xcc\xcc\x54\x55\x55\x55\x55\x55\x55\x55\xcd\xcc\xcc\xcc\xcc\xcc\xcc\xcc\x54\x55\x55\x55\x55\x55\x55\x55\xcd\xcc\xcc\xcc\xcc\xcc\xcc\xcc\x54\x55\x55\x55\x55\x55\x55\x55\xcd\xcc\xcc\xcc\xcc\xcc\xcc\xcc\x54\x55\x55\x55\x55\x55\x55\x55\xcd\xcc\xcc\xcc\xcc\xcc\xcc\xcc\x54\x55\x55\x55\x55\x55\x55\x55\xcd\xcc\xcc\xcc\xcc\xcc\xcc\xcc\x54\x55\x55\x55\x55\x55\x55\x55\xcd\xcc\xcc\xcc\xcc\xcc\xcc\xcc\x64\x66\x66\x66\x66\x66\x66\x66\xbe\xbb\xbb\xbb\xbb\xbb\xbb\xbb\x63\x66\x66\x66\x66\x66\x66\x66\xbe\xbb\xbb\xbb\xbb\xbb\xbb\xbb\x63\x66\x66\x66\x66\x66\x66\x66\xbe\xbb\xbb\xbb\xbb\xbb\xbb\xbb\x63\x66\x66\x66\x66\x66\x66\x66\xbe\xbb\xbb\xbb\xbb\xbb\xbb\xbb\x63\x66\x66\x66\x66\x66\x66\x66\xbe\xbb\xbb\xbb\xbb\xbb\xbb\xbb\x63\x66\x66\x66\x66\x66\x66\x66\xbe\xbb\xbb\xbb\xbb\xbb\xbb\xbb\x63\x66\x66\x66\x66\x66\x66\x66\xbe\xbb\xbb\xbb\xbb\xbb\xbb\xbb\x63\x66\x66\x66\x66\x66\x66\x66\xbe\xbb\xbb\xbb\xbb\xbb\xbb\xbb\x03"
	webpLossy        = "\x52\x49\x46\x46\x4a\x00\x00\x00\x57\x45\x42\x50\x56\x50\x38\x20\x3e\x00\x00\x00\x90\x02\x00\x9d\x01\x2a\x20\x00\x10\x00\x3e\x31\x14\x88\x42\xa2\x21\x21\x18\x04\x00\x20\x03\x04\xa0\x00\x13\x69\x00\x00\xfe\xfd\xd5\x07\xff\xff\xd6\x37\x47\xf9\x81\xaf\xff\xfe\xa8\x16\x7f\xff\xcc\x13\xff\x7f\x5f\xff\xf9\xc4\x5f\xff\xcd\xc0\x00\x00"
	webpLossyAlpha   = "\x52\x49\x46\x46\x66\x00\x00\x00\x57\x45\x42\x50\x56\x50\x38\x58\x0a\x00\x00\x00\x10\x00\x00\x00\x1f\x00\x00\x0f\x00\x00\x41\x4c\x50\x48\x14\x00\x00\x00\x01\x0f\x30\xff\x11\x11\x42\x48\x40\xf8\x7f\x5a\x66\x41\x44\xff\x27\xc0\x21\x34\x56\x50\x38\x20\x2c\x00\x00\x00\x50\x02\x00\x9d\x01\x2a\x20\x00\x10\x00\x2e\x25\x18\x8c\x46\x11\x11\x11\x01\x00\x12\x25\xa4\x00\x03\xd9\x40\x00\xfe\xfc\x2c\x17\xff\xff\x3a\x2f\x0a\x5f\xff\xff\x47\x18\x00\x00"
)

// WebPCorners returns a real WebP of 32 by 16 pixels, opaque or with a transparent quadrant.
func WebPCorners(transparent bool) []byte {
	if transparent {
		return []byte(webpCornersAlpha)
	}
	return []byte(webpCorners)
}

// WebPLossyQuadrants returns a real lossy WebP, opaque or with a transparent quadrant.
func WebPLossyQuadrants(transparent bool) []byte {
	if transparent {
		return []byte(webpLossyAlpha)
	}
	return []byte(webpLossy)
}

// EXIF returns an EXIF block with the orientation, followed by Marker.
func EXIF(order binary.AppendByteOrder, orientation int) []byte {
	b := []byte("MM")
	if order == binary.AppendByteOrder(binary.LittleEndian) {
		b = []byte("II")
	}
	b = order.AppendUint16(b, 42)
	b = order.AppendUint32(b, 8) // The first directory follows.
	b = order.AppendUint16(b, 1) // One entry.
	b = order.AppendUint16(b, 0x0112)
	b = order.AppendUint16(b, 3) // A short.
	b = order.AppendUint32(b, 1)
	b = order.AppendUint16(b, uint16(orientation)) //nolint:gosec // Test values are small.
	b = order.AppendUint16(b, 0)
	b = order.AppendUint32(b, 0) // No further directory.
	return append(b, Marker...)
}

// JPEGSegment returns a segment with the marker and the parts of its payload.
func JPEGSegment(marker byte, parts ...string) []byte {
	var payload []byte
	for _, p := range parts {
		payload = append(payload, p...)
	}
	b := []byte{0xff, marker}
	b = binary.BigEndian.AppendUint16(b, uint16(len(payload)+2)) //nolint:gosec // Test payloads are small.
	return append(b, payload...)
}

// JPEGWith puts segments behind the start marker of a JPEG.
func JPEGWith(data []byte, segments ...[]byte) []byte {
	return slices.Concat(append([][]byte{data[:2]}, append(segments, data[2:])...)...)
}

// JPEGExif returns the APP1 segment of an EXIF block with the orientation.
func JPEGExif(orientation int) []byte {
	return JPEGSegment(0xe1, "Exif\x00\x00", string(EXIF(binary.BigEndian, orientation)))
}

// JPEGProfile returns the APP2 segment of a color profile that fits into one.
func JPEGProfile(profile []byte) []byte {
	return JPEGSegment(0xe2, "ICC_PROFILE\x00\x01\x01", string(profile))
}

// ICCProfile returns the header of a color profile of the color space, such as "RGB ".
func ICCProfile(space string) []byte {
	p := make([]byte, 132)
	binary.BigEndian.PutUint32(p, uint32(len(p))) //nolint:gosec // A few bytes.
	copy(p[16:], space)
	copy(p[36:], "acsp")
	return p
}

// PNGChunk returns a chunk of a PNG.
func PNGChunk(typ string, data []byte) []byte {
	b := binary.BigEndian.AppendUint32(nil, uint32(len(data))) //nolint:gosec // Test data is small.
	b = append(append(b, typ...), data...)
	return binary.BigEndian.AppendUint32(b, crc32.ChecksumIEEE(b[4:]))
}

// PNGWith puts chunks behind the header chunk of a PNG.
func PNGWith(data []byte, chunks ...[]byte) []byte {
	const afterIHDR = 8 + 25
	return slices.Concat(append([][]byte{data[:afterIHDR]}, append(chunks, data[afterIHDR:])...)...)
}

// WebPChunk returns a chunk of a WebP with its padding.
func WebPChunk(fourcc string, data []byte) []byte {
	b := binary.LittleEndian.AppendUint32([]byte(fourcc), uint32(len(data))) //nolint:gosec // Test data is small.
	b = append(b, data...)
	return append(b, make([]byte, len(data)&1)...)
}

// WebPContainer returns a WebP file of the chunks.
func WebPContainer(chunks ...[]byte) []byte {
	body := slices.Concat(append([][]byte{[]byte("WEBP")}, chunks...)...)
	b := binary.LittleEndian.AppendUint32([]byte("RIFF"), uint32(len(body))) //nolint:gosec // Test data is small.
	return append(b, body...)
}

// VP8X returns the extended header chunk of a WebP with the flags and the canvas size.
func VP8X(flags byte, w, h int) []byte {
	p := make([]byte, 10)
	p[0] = flags
	put24(p[4:], w-1)
	put24(p[7:], h-1)
	return WebPChunk("VP8X", p)
}

// ProgressiveJPEG returns a gray progressive JPEG of 8 by 8 pixels with two scans and a table
// between them.
func ProgressiveJPEG() []byte {
	return slices.Concat(
		[]byte{0xff, 0xd8},
		quantization(),
		JPEGSegment(0xc2, "\x08\x00\x08\x00\x08\x01\x01\x11\x00"),
		oneSymbolTable(0x00),
		JPEGSegment(0xda, "\x01\x01\x00\x00\x00\x00"), []byte{0x7f},
		oneSymbolTable(0x10),
		JPEGSegment(0xda, "\x01\x01\x00\x01\x3f\x00"), []byte{0x7f},
		[]byte{0xff, 0xd9},
	)
}

// RestartJPEG returns a gray JPEG of 16 by 8 pixels with a restart marker between its two blocks.
func RestartJPEG() []byte {
	return slices.Concat(
		[]byte{0xff, 0xd8},
		quantization(),
		JPEGSegment(0xc0, "\x08\x00\x08\x00\x10\x01\x01\x11\x00"),
		oneSymbolTable(0x00),
		oneSymbolTable(0x10),
		JPEGSegment(0xdd, "\x00\x01"),
		JPEGSegment(0xda, "\x01\x01\x00\x00\x3f\x00"), []byte{0x3f, 0xff, 0xd0, 0x3f},
		[]byte{0xff, 0xd9},
	)
}

func quantization() []byte {
	return JPEGSegment(0xdb, "\x00", string(bytes.Repeat([]byte{1}, 64)))
}

// oneSymbolTable is a Huffman table that knows the symbol 0 with the code 0.
func oneSymbolTable(class byte) []byte {
	return JPEGSegment(0xc4, string([]byte{class, 1}), string(make([]byte, 15)), "\x00")
}
