// SPDX-License-Identifier: Apache-2.0

package picture

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"time"

	"golang.org/x/image/webp"

	"github.com/ostendorf-cloud/my-wishes/internal/objectstore"
)

// jpegQuality is the quality of a JPEG that was turned.
const jpegQuality = 90

// turning serializes uploads, avatar imports and PDF thumbnail decoding: a picture of MaxPixels takes
// well over 100 MB meanwhile. Whoever sends into it has the turn and receives to give it back.
var turning = make(chan struct{}, 1)

// TryAcquireDecodeTurn takes the shared turn without waiting for other decoders.
func TryAcquireDecodeTurn() (release func(), ok bool) {
	select {
	case turning <- struct{}{}:
		return func() { <-turning }, true
	default:
		return nil, false
	}
}

// turnWait is how long a picture waits for its turn. It is well below the time the server has to
// write its answer.
var turnWait = 10 * time.Second

// AcquireDecodeTurn takes the turn and returns how to give it back. It gives up with ErrBusy when ctx ends
// or after turnWait.
func AcquireDecodeTurn(ctx context.Context) (func(), error) {
	timer := time.NewTimer(turnWait)
	defer timer.Stop()
	select {
	case turning <- struct{}{}:
	case <-ctx.Done():
		return nil, fmt.Errorf("%w: %w", ErrBusy, ctx.Err())
	case <-timer.C:
		return nil, ErrBusy
	}
	release := func() { <-turning }
	// With a free turn and an ended context, select picks either one.
	if err := ctx.Err(); err != nil {
		release()
		return nil, fmt.Errorf("%w: %w", ErrBusy, err)
	}
	return release, nil
}

// turn decodes the cleaned picture, applies its orientation and encodes it again, with its color
// profile. A JPEG stays a JPEG and a PNG a PNG. WebP cannot be written here, so it becomes a JPEG
// when it is opaque and a PNG when it has transparency.
func turn(ctx context.Context, img Image, c cleaned) (Image, error) {
	release, err := AcquireDecodeTurn(ctx)
	if err != nil {
		return Image{}, err
	}
	defer release()

	var src image.Image
	switch img.Type {
	case TypeJPEG:
		src, err = jpeg.Decode(bytes.NewReader(img.Data))
	case TypePNG:
		src, err = png.Decode(bytes.NewReader(img.Data))
	case TypeWebP:
		src, err = webp.Decode(bytes.NewReader(img.Data))
	default:
		return img, nil
	}
	if err != nil {
		return Image{}, fmt.Errorf("%w: %w", ErrUnreadable, err)
	}

	out := Image{Type: img.Type}
	// A lossy WebP holds its colors in the video range, a JPEG in the full one.
	turned, opaque := orient(src, c.orientation, img.Type == TypeWebP)
	out.Width, out.Height = turned.Bounds().Dx(), turned.Bounds().Dy()
	if img.Type == TypeWebP {
		out.Type = TypePNG
		if opaque {
			out.Type = TypeJPEG
		}
	}

	var buf bytes.Buffer
	// header is what goes into the new file, and at is where: behind the start marker of a JPEG, or
	// behind the header chunk of a PNG.
	var header []byte
	var at int
	if out.Type == TypeJPEG {
		err = jpeg.Encode(&buf, turned, &jpeg.Options{Quality: jpegQuality})
		at, header = 2, c.jpegProfile
		if img.Type == TypeJPEG && !isRGBProfile(jpegProfileHeader(header)) {
			header = nil
		}
		if isRGBProfile(c.webpProfile) {
			header = jpegProfileSegments(c.webpProfile)
		}
	} else {
		err = png.Encode(&buf, turned)
		at, header = len(pngSignature)+25, c.pngColor
		if isRGBProfile(c.webpProfile) {
			header = pngProfileChunk(c.webpProfile)
		}
	}
	if err != nil {
		return Image{}, fmt.Errorf("encode the turned picture: %w", err)
	}
	if buf.Len()+len(header) > objectstore.DefaultMaxObjectBytes {
		return Image{}, ErrTooLarge
	}
	data := buf.Bytes()
	out.Data = make([]byte, 0, len(data)+len(header))
	out.Data = append(append(append(out.Data, data[:at]...), header...), data[at:]...)
	return out, nil
}

// orient returns src turned and mirrored as the EXIF orientation 2 to 8 says, and whether it is
// opaque. An opaque picture is an *image.RGBA and another one an *image.NRGBA. It works row by row,
// so there is no bitmap besides the decoded and the turned one. videoRange says that luma and chroma
// of src, if it holds them, are in the limited range of video.
func orient(src image.Image, orientation int, videoRange bool) (image.Image, bool) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	opaque := false
	if o, ok := src.(interface{ Opaque() bool }); ok {
		opaque = o.Opaque()
	}
	dw, dh := w, h
	if orientation >= 5 {
		dw, dh = h, w
	}
	// The pixel (x, y) of src goes to the pixel first+x*stepX+y*stepY of the new picture.
	var first, stepX, stepY int
	switch orientation {
	case 2: // Mirrored left to right.
		first, stepX, stepY = w-1, -1, dw
	case 3: // Turned by 180°.
		first, stepX, stepY = w*h-1, -1, -dw
	case 4: // Mirrored top to bottom.
		first, stepX, stepY = (h-1)*dw, 1, -dw
	case 5: // Transposed.
		first, stepX, stepY = 0, dw, 1
	case 6: // Turned by 90° clockwise.
		first, stepX, stepY = dw-1, dw, -1
	case 7: // Transverse.
		first, stepX, stepY = dw*dh-1, -dw, -1
	case 8: // Turned by 270° clockwise.
		first, stepX, stepY = (dh-1)*dw, -dw, 1
	default:
		first, stepX, stepY = 0, 1, dw
	}

	pix := make([]byte, 4*w*h)
	row := image.NewRGBA(image.Rect(0, 0, w, 1))
	for y := range h {
		if opaque && !videoRange {
			// Without transparency, RGBA and NRGBA are the same bytes.
			draw.Draw(row, row.Rect, src, image.Pt(b.Min.X, b.Min.Y+y), draw.Src)
		} else {
			straightRow(row.Pix, src, b.Min.Y+y, videoRange)
		}
		at := first + y*stepY
		for x := range w {
			copy(pix[4*at:4*at+4], row.Pix[4*x:4*x+4])
			at += stepX
		}
	}
	r := image.Rect(0, 0, dw, dh)
	if opaque {
		return &image.RGBA{Pix: pix, Stride: 4 * dw, Rect: r}, true
	}
	return &image.NRGBA{Pix: pix, Stride: 4 * dw, Rect: r}, false
}

// straightRow writes the row y of src into dst, with colors that are not multiplied by the alpha.
func straightRow(dst []byte, src image.Image, y int, videoRange bool) {
	convert := color.YCbCrToRGB
	if videoRange {
		convert = videoToRGB
	}
	b := src.Bounds()
	for x := b.Min.X; x < b.Max.X; x++ {
		var c color.NRGBA
		switch s := src.(type) {
		case *image.NRGBA:
			c = s.NRGBAAt(x, y)
		case *image.YCbCr:
			p := s.YCbCrAt(x, y)
			r, g, bl := convert(p.Y, p.Cb, p.Cr)
			c = color.NRGBA{R: r, G: g, B: bl, A: 0xff}
		case *image.NYCbCrA:
			p := s.NYCbCrAAt(x, y)
			r, g, bl := convert(p.Y, p.Cb, p.Cr)
			c = color.NRGBA{R: r, G: g, B: bl, A: p.A}
		default:
			c, _ = color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
		}
		i := 4 * (x - b.Min.X)
		dst[i], dst[i+1], dst[i+2], dst[i+3] = c.R, c.G, c.B, c.A
	}
}

// videoToRGB converts BT.601 colors of the limited range, luma 16 to 235, with the integer formula
// of libwebp, so a turned picture shows the colors that a browser shows for the upload.
func videoToRGB(y, cb, cr uint8) (r, g, b uint8) {
	luma := int(y) * 19077 >> 8
	u, v := int(cb), int(cr)
	clip := func(c int) uint8 { return uint8(min(max(c>>6, 0), 255)) } //nolint:gosec // Within a byte.
	return clip(luma + v*26149>>8 - 14234),
		clip(luma - u*6419>>8 - v*13320>>8 + 8708),
		clip(luma + u*33050>>8 - 17685)
}

// isRGBProfile reports whether the header of a color profile names the color space RGB. A turned
// picture is always RGB, so another profile does not fit it.
func isRGBProfile(profile []byte) bool {
	return len(profile) >= 20 && string(profile[16:20]) == "RGB "
}

// maxProfileChunk is the most profile bytes that one APP2 segment of a JPEG holds.
const maxProfileChunk = 65519

// jpegProfileHeader returns the start of the profile in the APP2 segments of a JPEG: it is in the
// segment with the number 1.
func jpegProfileHeader(segments []byte) []byte {
	for len(segments) >= 4 {
		end := min(2+int(binary.BigEndian.Uint16(segments[2:])), len(segments))
		// The segment number and the number of segments follow the name.
		start := 4 + len(iccHeader)
		if end >= start+2 && segments[start] == 1 {
			return segments[start+2 : end]
		}
		segments = segments[end:]
	}
	return nil
}

// jpegProfileSegments writes a color profile as APP2 segments.
func jpegProfileSegments(profile []byte) []byte {
	count := (len(profile) + maxProfileChunk - 1) / maxProfileChunk
	// The number of segments is one byte. A profile of an upload is far below that.
	if count > 255 {
		return nil
	}
	var out []byte
	for i := range count {
		part := profile[i*maxProfileChunk : min((i+1)*maxProfileChunk, len(profile))]
		out = append(out, 0xff, markerAPP2)
		out = binary.BigEndian.AppendUint16(out, uint16(2+len(iccHeader)+2+len(part))) //nolint:gosec // At most 65535.
		out = append(out, iccHeader...)
		out = append(out, byte(i+1), byte(count)) //nolint:gosec // Checked above.
		out = append(out, part...)
	}
	return out
}

// pngProfileChunk writes a color profile as an iCCP chunk.
func pngProfileChunk(profile []byte) []byte {
	var data bytes.Buffer
	// The name of the profile and the compression method, which is zlib.
	data.WriteString("iCCPICC Profile\x00\x00")
	z := zlib.NewWriter(&data)
	// A write into a buffer does not fail.
	_, _ = z.Write(profile)
	_ = z.Close()
	out := binary.BigEndian.AppendUint32(nil, uint32(data.Len()-4)) //nolint:gosec // At most a few MB.
	out = append(out, data.Bytes()...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(data.Bytes()))
}

// inflateProfileHeader returns the start of the profile in an iCCP chunk: a name, a zero byte, the
// compression method and the compressed profile. It reads no more than the header.
func inflateProfileHeader(chunk []byte) []byte {
	_, rest, found := bytes.Cut(chunk, []byte{0})
	if !found || len(rest) < 1 {
		return nil
	}
	z, err := zlib.NewReader(bytes.NewReader(rest[1:]))
	if err != nil {
		return nil
	}
	header := make([]byte, 128)
	n, _ := io.ReadFull(z, header)
	return header[:n]
}
