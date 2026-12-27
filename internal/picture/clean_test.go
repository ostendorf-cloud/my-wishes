// SPDX-License-Identifier: Apache-2.0

package picture_test

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"slices"
	"testing"

	"golang.org/x/image/webp"

	"github.com/ostendorf-cloud/my-wishes/internal/picture"
	"github.com/ostendorf-cloud/my-wishes/internal/picture/picturetest"
)

const secret = picturetest.Marker

// clean runs a picture the way an upload does: Inspect, then Clean.
func clean(t *testing.T, data []byte) picture.Image {
	t.Helper()
	img, err := picture.Inspect(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	out, err := picture.Clean(t.Context(), img)
	if err != nil {
		t.Fatalf("Clean() error = %v", err)
	}
	if _, err := picture.Inspect(bytes.NewReader(out.Data)); err != nil {
		t.Fatalf("Inspect() of the result: %v", err)
	}
	return out
}

func decode(t *testing.T, data []byte) image.Image {
	t.Helper()
	var (
		img image.Image
		err error
	)
	if bytes.HasPrefix(data, []byte("RIFF")) {
		img, err = webp.Decode(bytes.NewReader(data))
	} else {
		img, _, err = image.Decode(bytes.NewReader(data))
	}
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return img
}

func samePixels(t *testing.T, got, want []byte) {
	t.Helper()
	a, b := decode(t, got), decode(t, want)
	if a.Bounds() != b.Bounds() {
		t.Fatalf("size = %v, want %v", a.Bounds(), b.Bounds())
	}
	for y := range a.Bounds().Dy() {
		for x := range a.Bounds().Dx() {
			if color.NRGBAModel.Convert(a.At(x, y)) != color.NRGBAModel.Convert(b.At(x, y)) {
				t.Fatalf("pixel %d,%d = %v, want %v", x, y, a.At(x, y), b.At(x, y))
			}
		}
	}
}

// animatedGIF has two frames and repeats three times.
func animatedGIF(t *testing.T) []byte {
	t.Helper()
	g := &gif.GIF{LoopCount: 3}
	for i := range 2 {
		frame := image.NewPaletted(image.Rect(0, 0, 4, 4), palette.Plan9)
		frame.SetColorIndex(i, i, 200)
		g.Image = append(g.Image, frame)
		g.Delay = append(g.Delay, 5)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// gifExtension is an extension block with one sub-block for each part.
func gifExtension(label byte, parts ...string) []byte {
	b := []byte{0x21, label}
	for _, p := range parts {
		b = append(append(b, byte(len(p))), p...) //nolint:gosec // Test parts are short.
	}
	return append(b, 0)
}

// gifWith puts blocks in front of the first block of a GIF and bytes behind its trailer.
func gifWith(data []byte, behind string, blocks ...[]byte) []byte {
	start := 13
	if data[10]&0x80 != 0 {
		start += 3 << (data[10]&0x07 + 1)
	}
	return slices.Concat(data[:start], slices.Concat(blocks...), data[start:], []byte(behind))
}

func TestClean_DropsMetadata(t *testing.T) {
	t.Parallel()
	rgb := picturetest.ICCProfile("RGB ")

	jpg := picturetest.CornersJPEG(32, 16)
	jfif := picturetest.JPEGSegment(0xe0, "JFIF\x00\x01\x02\x00\x00\x48\x00\x48\x01\x01", secret)
	cleanJFIF := picturetest.JPEGSegment(0xe0, "JFIF\x00\x01\x02\x00\x00\x48\x00\x48\x00\x00")
	adobe := picturetest.JPEGSegment(0xee, "Adobe\x00\x64\x00\x00\x00\x00\x01")
	dirtyJPEG := picturetest.JPEGWith(jpg,
		jfif, picturetest.JPEGProfile(rgb), adobe,
		picturetest.JPEGExif(1),
		picturetest.JPEGSegment(0xe1, "http://ns.adobe.com/xap/1.0/\x00", secret),
		picturetest.JPEGSegment(0xed, "Photoshop 3.0\x00", secret),
		picturetest.JPEGSegment(0xe2, "MPF\x00", secret),
		picturetest.JPEGSegment(0xe0, "JFXX\x00", secret),
		picturetest.JPEGSegment(0xfe, secret),
		picturetest.JPEGSegment(0xee, secret),
	)
	// Phones put second pictures and videos behind the end marker.
	dirtyJPEG = slices.Concat(dirtyJPEG, picturetest.JPEGWith(jpg, picturetest.JPEGExif(1)), []byte(secret))

	pngData := picturetest.CornersPNG(32, 16)
	gama := picturetest.PNGChunk("gAMA", []byte{0, 0, 0xb1, 0x8f})
	animation := [][]byte{
		picturetest.PNGChunk("acTL", []byte{0, 0, 0, 1, 0, 0, 0, 0}),
		picturetest.PNGChunk("fcTL", []byte{
			0, 0, 0, 0, 0, 0, 0, 32, 0, 0, 0, 16, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 10, 0, 0,
		}),
	}
	keptPNG := picturetest.PNGWith(pngData, append([][]byte{gama}, animation...)...)
	dirtyPNG := picturetest.PNGWith(pngData, append([][]byte{
		gama,
		picturetest.PNGChunk("eXIf", picturetest.EXIF(binary.BigEndian, 1)),
		picturetest.PNGChunk("tEXt", []byte("Comment\x00"+secret)),
		picturetest.PNGChunk("zTXt", []byte(secret)),
		picturetest.PNGChunk("iTXt", []byte(secret)),
		picturetest.PNGChunk("tIME", []byte(secret)),
		picturetest.PNGChunk("prVt", []byte(secret)),
	}, animation...)...)
	dirtyPNG = append(dirtyPNG, secret...)

	gifData := animatedGIF(t)
	dirtyGIF := gifWith(gifData, secret,
		gifExtension(0xfe, secret),
		gifExtension(0xf9, "\x00\x00\x00\x00", secret),
		gifExtension(0x01, "\x00\x00\x00\x00\x04\x00\x04\x00\x01\x01\x00\x01", secret),
		gifExtension(0xff, "XMP DataXMP", secret),
		gifExtension(0x42, secret),
	)

	plain := picturetest.WebPCorners(false)
	image := plain[12:]
	dirtyWebP := append(picturetest.WebPContainer(
		picturetest.VP8X(0x2c, 32, 16),
		picturetest.WebPChunk("ICCP", rgb),
		image,
		picturetest.WebPChunk("EXIF", picturetest.EXIF(binary.LittleEndian, 1)),
		picturetest.WebPChunk("XMP ", []byte(secret)),
		picturetest.WebPChunk("abcd", []byte(secret)),
	), secret...)
	cleanWebP := picturetest.WebPContainer(picturetest.VP8X(0x20, 32, 16), picturetest.WebPChunk("ICCP", rgb), image)

	tests := []struct {
		name string
		in   []byte
		// want is the exact result, and pixels a picture that decodes to the same pixels.
		want, pixels []byte
	}{
		{name: "jpeg", in: dirtyJPEG, want: picturetest.JPEGWith(jpg, cleanJFIF, picturetest.JPEGProfile(rgb), adobe), pixels: jpg},
		{name: "png", in: dirtyPNG, want: keptPNG, pixels: pngData},
		{name: "gif", in: dirtyGIF, want: gifData, pixels: gifData},
		{name: "webp", in: dirtyWebP, want: cleanWebP, pixels: plain},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := clean(t, tt.in)
			if bytes.Contains(got.Data, []byte(secret)) {
				t.Error("the result holds the marker")
			}
			if !bytes.Equal(got.Data, tt.want) {
				t.Errorf("result of %d bytes differs from the wanted %d bytes", len(got.Data), len(tt.want))
			}
			samePixels(t, got.Data, tt.pixels)
		})
	}
}

func TestClean_KeepsFramesAndTheLoopCount(t *testing.T) {
	t.Parallel()
	in := gifWith(animatedGIF(t), "", gifExtension(0xfe, secret))
	g, err := gif.DecodeAll(bytes.NewReader(clean(t, in).Data))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) != 2 || g.LoopCount != 3 || g.Delay[1] != 5 {
		t.Errorf("frames = %d, loop count = %d, delays = %v", len(g.Image), g.LoopCount, g.Delay)
	}
}

func TestClean_LeavesACleanPictureAsItIs(t *testing.T) {
	t.Parallel()
	for name, in := range map[string][]byte{
		"jpeg":             picturetest.JPEG(4, 5),
		"progressive jpeg": picturetest.ProgressiveJPEG(),
		"restart markers":  picturetest.RestartJPEG(),
		"png":              picturetest.PNG(3, 2),
		"gif":              picturetest.GIF(6, 7),
		"animated gif":     animatedGIF(t),
		"webp":             picturetest.WebPCorners(false),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := clean(t, in)
			if !bytes.Equal(got.Data, in) {
				t.Errorf("the bytes changed: %d, was %d", len(got.Data), len(in))
			}
			decode(t, got.Data)
		})
	}
}

func TestClean_AcceptsAJPEGThatEndsInItsScanData(t *testing.T) {
	t.Parallel()
	whole := picturetest.CornersJPEG(32, 16)
	for _, cut := range [][]byte{whole[:len(whole)-2], whole[:len(whole)-1], whole[:len(whole)-10]} {
		got := clean(t, cut)
		if !bytes.HasSuffix(got.Data, []byte{0xff, 0xd9}) {
			t.Errorf("no end marker: % x", got.Data[len(got.Data)-4:])
		}
	}
}

// upright tells the colors of the corners of Corners after each orientation: top left, top right,
// bottom left, bottom right.
var upright = map[int][4]color.RGBA{
	1: {picturetest.Red, picturetest.Green, picturetest.Blue, picturetest.White},
	2: {picturetest.Green, picturetest.Red, picturetest.White, picturetest.Blue},
	3: {picturetest.White, picturetest.Blue, picturetest.Green, picturetest.Red},
	4: {picturetest.Blue, picturetest.White, picturetest.Red, picturetest.Green},
	5: {picturetest.Red, picturetest.Blue, picturetest.Green, picturetest.White},
	6: {picturetest.Blue, picturetest.Red, picturetest.White, picturetest.Green},
	7: {picturetest.White, picturetest.Green, picturetest.Blue, picturetest.Red},
	8: {picturetest.Green, picturetest.White, picturetest.Red, picturetest.Blue},
}

// checkCorners looks at the middle of each quadrant, with room for the losses of a JPEG.
func checkCorners(t *testing.T, got picture.Image, wantW, wantH int, want [4]color.RGBA) {
	t.Helper()
	img := decode(t, got.Data)
	b := img.Bounds()
	if got.Width != wantW || got.Height != wantH || b.Dx() != wantW || b.Dy() != wantH {
		t.Fatalf("size = %dx%d, decoded %v, want %dx%d", got.Width, got.Height, b, wantW, wantH)
	}
	for i, c := range want {
		x, y := wantW/4+(i%2)*wantW/2, wantH/4+(i/2)*wantH/2
		r, g, bl, _ := img.At(x, y).RGBA()
		for _, pair := range [][2]int{{int(r >> 8), int(c.R)}, {int(g >> 8), int(c.G)}, {int(bl >> 8), int(c.B)}} {
			if d := pair[0] - pair[1]; d < -20 || d > 20 {
				t.Errorf("corner %d = %v, want %v", i, img.At(x, y), c)
				break
			}
		}
	}
	if bytes.Contains(got.Data, []byte(secret)) || bytes.Contains(got.Data, []byte("Exif")) || bytes.Contains(got.Data, []byte("eXIf")) {
		t.Error("the result holds EXIF")
	}
}

func TestClean_AppliesTheOrientation(t *testing.T) {
	t.Parallel()
	for o := 1; o <= 8; o++ {
		got := clean(t, picturetest.JPEGWith(picturetest.CornersJPEG(64, 32), picturetest.JPEGExif(o)))
		w, h := 64, 32
		if o >= 5 {
			w, h = h, w
		}
		if got.Type != picture.TypeJPEG {
			t.Errorf("orientation %d: type = %s", o, got.Type)
		}
		checkCorners(t, got, w, h, upright[o])
	}
}

func TestClean_AppliesTheOrientationOfPNGAndWebP(t *testing.T) {
	t.Parallel()
	exif := picturetest.EXIF(binary.LittleEndian, 6)
	turnedWebP := func(transparent bool) []byte {
		flags := byte(0x08)
		if transparent {
			flags |= 0x10
		}
		return picturetest.WebPContainer(picturetest.VP8X(flags, 32, 16),
			picturetest.WebPCorners(transparent)[12:], picturetest.WebPChunk("EXIF", exif))
	}
	tests := []struct {
		name     string
		in       []byte
		wantType string
		w, h     int
	}{
		{name: "png", in: picturetest.PNGWith(picturetest.CornersPNG(64, 32), picturetest.PNGChunk("eXIf", exif)), wantType: picture.TypePNG, w: 32, h: 64},
		{name: "opaque webp", in: turnedWebP(false), wantType: picture.TypeJPEG, w: 16, h: 32},
		{name: "transparent webp", in: turnedWebP(true), wantType: picture.TypePNG, w: 16, h: 32},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := clean(t, tt.in)
			if got.Type != tt.wantType {
				t.Fatalf("type = %s, want %s", got.Type, tt.wantType)
			}
			want := upright[6]
			if tt.name == "transparent webp" {
				// The transparent quadrant was at the bottom right, and is at the bottom left now.
				if _, _, _, a := decode(t, got.Data).At(tt.w/4, 3*tt.h/4).RGBA(); a != 0 {
					t.Errorf("the transparent corner has alpha %d", a)
				}
				_, _, _, a := decode(t, got.Data).At(tt.w/4, tt.h/4).RGBA()
				if a != 0xffff {
					t.Errorf("an opaque corner has alpha %d", a)
				}
				// The color of a transparent pixel does not show: compare it as black.
				want[2] = color.RGBA{}
			}
			checkCorners(t, got, tt.w, tt.h, want)
		})
	}
}

// A lossy WebP holds its colors in the limited video range, where black is 16 and white is 235. A
// turned one must not show them as they are stored.
func TestClean_KeepsTheColorsOfATurnedLossyWebP(t *testing.T) {
	t.Parallel()
	var (
		black = color.RGBA{A: 255}
		gray  = color.RGBA{R: 128, G: 128, B: 128, A: 255}
		red   = color.RGBA{R: 200, G: 40, B: 40, A: 255}
	)
	tests := []struct {
		name        string
		transparent bool
		wantType    string
		// The quadrants after the turn by 90° clockwise.
		want [4]color.RGBA
	}{
		{name: "opaque", wantType: picture.TypeJPEG, want: [4]color.RGBA{gray, black, red, picturetest.White}},
		{name: "transparent", transparent: true, wantType: picture.TypePNG, want: [4]color.RGBA{gray, black, {}, picturetest.White}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			flags := byte(0x08)
			if tt.transparent {
				flags |= 0x10
			}
			// The transparent file has an extended header of its own, which the new one replaces.
			chunks := picturetest.WebPLossyQuadrants(tt.transparent)[12:]
			if tt.transparent {
				chunks = chunks[18:]
			}
			got := clean(t, picturetest.WebPContainer(picturetest.VP8X(flags, 32, 16), chunks,
				picturetest.WebPChunk("EXIF", picturetest.EXIF(binary.LittleEndian, 6))))
			if got.Type != tt.wantType {
				t.Fatalf("type = %s, want %s", got.Type, tt.wantType)
			}
			img := decode(t, got.Data)
			for i, want := range tt.want {
				x, y := 4+(i%2)*8, 8+(i/2)*16
				c, _ := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
				for _, d := range []int{int(c.R) - int(want.R), int(c.G) - int(want.G), int(c.B) - int(want.B), int(c.A) - int(want.A)} {
					// Room for the losses, and less than the 16 levels of a range read wrong.
					if d < -6 || d > 6 {
						t.Errorf("quadrant %d = %v, want %v", i, c, want)
						break
					}
				}
			}
		})
	}
}

func TestClean_ReadsBothByteOrdersAndIgnoresABrokenBlock(t *testing.T) {
	t.Parallel()
	jpg := picturetest.CornersJPEG(64, 32)
	with := func(exif []byte) []byte {
		return picturetest.JPEGWith(jpg, picturetest.JPEGSegment(0xe1, "Exif\x00\x00", string(exif)))
	}
	broken := func(at int, b byte) []byte {
		e := picturetest.EXIF(binary.BigEndian, 6)
		e[at] = b
		return e
	}
	for name, tt := range map[string]struct {
		exif []byte
		want int
	}{
		"little endian":           {picturetest.EXIF(binary.LittleEndian, 6), 6},
		"big endian":              {picturetest.EXIF(binary.BigEndian, 6), 6},
		"empty":                   {nil, 1},
		"no byte order":           {broken(0, 'X'), 1},
		"directory past the end":  {broken(4, 0xff), 1},
		"directory is cut off":    {picturetest.EXIF(binary.BigEndian, 6)[:12], 1},
		"wrong type of the value": {broken(13, 2), 1},
		"unknown orientation":     {picturetest.EXIF(binary.BigEndian, 9), 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w, h := 64, 32
			if tt.want >= 5 {
				w, h = h, w
			}
			checkCorners(t, clean(t, with(tt.exif)), w, h, upright[tt.want])
		})
	}
}

// pngProfile returns the profile in the iCCP chunk of a PNG, nil without one.
func pngProfile(t *testing.T, data []byte) []byte {
	t.Helper()
	_, after, found := bytes.Cut(data, []byte("iCCP"))
	if !found {
		return nil
	}
	_, compressed, _ := bytes.Cut(after, []byte{0})
	return inflate(t, compressed[1:])
}

func TestClean_KeepsTheProfileOfATurnedPicture(t *testing.T) {
	t.Parallel()
	exif := picturetest.EXIF(binary.BigEndian, 3)
	for _, space := range []string{"RGB ", "GRAY", "CMYK"} {
		t.Run(space, func(t *testing.T) {
			t.Parallel()
			profile, kept := picturetest.ICCProfile(space), space == "RGB "

			jpg := clean(t, picturetest.JPEGWith(picturetest.CornersJPEG(64, 32),
				picturetest.JPEGExif(3), picturetest.JPEGProfile(profile)))
			if bytes.Contains(jpg.Data, picturetest.JPEGProfile(profile)) != kept {
				t.Errorf("jpeg: profile kept = %v, want %v", !kept, kept)
			}
			decode(t, jpg.Data)

			sbit := picturetest.PNGChunk("sBIT", []byte{8, 8, 8})
			gama := picturetest.PNGChunk("gAMA", []byte{0, 0, 0xb1, 0x8f})
			pngOut := clean(t, picturetest.PNGWith(picturetest.CornersPNG(64, 32),
				picturetest.PNGChunk("iCCP", iccpData(profile)), gama, sbit, picturetest.PNGChunk("eXIf", exif)))
			if got := pngProfile(t, pngOut.Data); bytes.Equal(got, profile) != kept {
				t.Errorf("png: profile kept = %v, want %v", !kept, kept)
			}
			if !bytes.Contains(pngOut.Data, gama) || bytes.Contains(pngOut.Data, []byte("sBIT")) {
				t.Error("png: want the gamma chunk and no sBIT chunk")
			}
			if _, err := png.Decode(bytes.NewReader(pngOut.Data)); err != nil {
				t.Errorf("png: %v", err)
			}

			for _, transparent := range []bool{false, true} {
				flags := byte(0x28)
				if transparent {
					flags |= 0x10
				}
				out := clean(t, picturetest.WebPContainer(picturetest.VP8X(flags, 32, 16),
					picturetest.WebPChunk("ICCP", profile),
					picturetest.WebPCorners(transparent)[12:], picturetest.WebPChunk("EXIF", exif)))
				found := bytes.Contains(out.Data, picturetest.JPEGProfile(profile))
				if transparent {
					found = bytes.Equal(pngProfile(t, out.Data), profile)
				}
				if found != kept {
					t.Errorf("webp, transparent %v: profile kept = %v, want %v", transparent, found, kept)
				}
				decode(t, out.Data)
			}
		})
	}
}

func TestClean_SplitsALargeProfileIntoSegments(t *testing.T) {
	t.Parallel()
	profile := append(picturetest.ICCProfile("RGB "), bytes.Repeat([]byte{7}, 70_000)...)
	out := clean(t, picturetest.WebPContainer(picturetest.VP8X(0x28, 32, 16),
		picturetest.WebPChunk("ICCP", profile), picturetest.WebPCorners(false)[12:],
		picturetest.WebPChunk("EXIF", picturetest.EXIF(binary.BigEndian, 3))))
	first := picturetest.JPEGSegment(0xe2, "ICC_PROFILE\x00\x01\x02", string(profile[:65519]))
	second := picturetest.JPEGSegment(0xe2, "ICC_PROFILE\x00\x02\x02", string(profile[65519:]))
	if !bytes.Contains(out.Data, slices.Concat(first, second)) {
		t.Error("the profile is not in two segments")
	}
	if _, err := jpeg.Decode(bytes.NewReader(out.Data)); err != nil {
		t.Error(err)
	}
}

func TestClean_DoesNotTurnAnAnimation(t *testing.T) {
	t.Parallel()
	exif := picturetest.EXIF(binary.BigEndian, 6)
	actl := picturetest.PNGChunk("acTL", []byte{0, 0, 0, 1, 0, 0, 0, 0})
	frame := picturetest.WebPChunk("ANMF", append(make([]byte, 16), picturetest.WebPCorners(false)[12:]...))
	anim := picturetest.WebPChunk("ANIM", make([]byte, 6))
	for name, tt := range map[string]struct{ in, want []byte }{
		"png": {
			in:   picturetest.PNGWith(picturetest.CornersPNG(64, 32), actl, picturetest.PNGChunk("eXIf", exif)),
			want: picturetest.PNGWith(picturetest.CornersPNG(64, 32), actl),
		},
		"webp": {
			in: picturetest.WebPContainer(picturetest.VP8X(0x0a, 32, 16), anim, frame, frame,
				picturetest.WebPChunk("EXIF", exif)),
			want: picturetest.WebPContainer(picturetest.VP8X(0x02, 32, 16), anim, frame, frame),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := clean(t, tt.in); !bytes.Equal(got.Data, tt.want) {
				t.Errorf("result of %d bytes differs from the wanted %d bytes", len(got.Data), len(tt.want))
			}
		})
	}
}

// A PNG may hold one color profile. A second one could hold anything.
func TestClean_KeepsOneProfileOfAPNG(t *testing.T) {
	t.Parallel()
	first := picturetest.PNGChunk("iCCP", iccpData(picturetest.ICCProfile("RGB ")))
	second := picturetest.PNGChunk("iCCP", []byte("MARKER\x00\x00"))
	data := picturetest.PNGWith(picturetest.PNG(3, 2), first, second)
	out, err := picture.Clean(t.Context(), picture.Image{Type: picture.TypePNG, Width: 3, Height: 2, Data: data})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out.Data, first) || bytes.Contains(out.Data, []byte("MARKER")) {
		t.Error("want the first profile and not the second")
	}
}

// Each scan of a progressive JPEG costs the decoder a walk over the whole picture, so their number
// is limited before a picture is turned.
func TestClean_LimitsTheScansOfAJPEG(t *testing.T) {
	t.Parallel()
	jpg := picturetest.ProgressiveJPEG()
	// The last scan and its data stand before the end marker.
	start := bytes.LastIndex(jpg, []byte{0xff, 0xda})
	scan := jpg[start : len(jpg)-2]
	for _, tt := range []struct {
		scans int
		want  error
	}{{scans: 100}, {scans: 101, want: picture.ErrUnreadable}} {
		// The file has two scans already.
		data := slices.Concat(jpg[:start], bytes.Repeat(scan, tt.scans-1), []byte{0xff, 0xd9})
		data = picturetest.JPEGWith(data, picturetest.JPEGExif(6))
		_, err := picture.Clean(t.Context(), picture.Image{Type: picture.TypeJPEG, Width: 8, Height: 8, Data: data})
		if !errors.Is(err, tt.want) {
			t.Errorf("Clean() of %d scans: error = %v, want %v", tt.scans, err, tt.want)
		}
	}
}

func TestClean_Unreadable(t *testing.T) {
	t.Parallel()
	jpg := picturetest.JPEG(4, 4)
	pngData := picturetest.PNG(3, 2)
	gifData := picturetest.GIF(6, 7)
	webpData := picturetest.WebPCorners(false)
	frame, scanAt := bytes.Index(jpg, []byte{0xff, 0xc0}), bytes.Index(jpg, []byte{0xff, 0xda})
	turned := picturetest.JPEGWith(picturetest.CornersJPEG(64, 32), picturetest.JPEGExif(6))
	tests := []struct {
		name string
		typ  string
		in   []byte
	}{
		{name: "jpeg cut in a segment", typ: picture.TypeJPEG, in: jpg[:frame+6]},
		{name: "jpeg without scan data", typ: picture.TypeJPEG, in: jpg[:scanAt]},
		{name: "jpeg with a length past the end", typ: picture.TypeJPEG, in: picturetest.JPEGWith(jpg, []byte{0xff, 0xfe, 0xff, 0xff})},
		{name: "jpeg that cannot be turned", typ: picture.TypeJPEG, in: turned[:len(turned)-40]},
		{name: "png cut in a chunk", typ: picture.TypePNG, in: pngData[:len(pngData)-14]},
		{name: "png without the end", typ: picture.TypePNG, in: pngData[:len(pngData)-12]},
		{name: "png without image data", typ: picture.TypePNG, in: slices.Concat(pngData[:33], picturetest.PNGChunk("IEND", nil))},
		{name: "gif cut in a frame", typ: picture.TypeGIF, in: gifData[:len(gifData)-4]},
		{name: "gif without the trailer", typ: picture.TypeGIF, in: gifData[:len(gifData)-1]},
		{name: "gif without a frame", typ: picture.TypeGIF, in: append(bytes.Clone(gifData[:13+2*3]), 0x3b)},
		{name: "webp cut", typ: picture.TypeWebP, in: webpData[:len(webpData)-4]},
		{name: "webp with a chunk past the end", typ: picture.TypeWebP, in: picturetest.WebPContainer(webpData[12:40])},
		{name: "webp without image data", typ: picture.TypeWebP, in: picturetest.WebPContainer(picturetest.VP8X(0, 32, 16))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w, h := 4, 4
			if got, err := picture.Inspect(bytes.NewReader(tt.in)); err == nil {
				w, h = got.Width, got.Height
			}
			_, err := picture.Clean(t.Context(), picture.Image{Type: tt.typ, Width: w, Height: h, Data: tt.in})
			if !errors.Is(err, picture.ErrUnreadable) {
				t.Errorf("Clean() error = %v, want ErrUnreadable", err)
			}
		})
	}
}

func FuzzClean(f *testing.F) {
	f.Add(picturetest.JPEGWith(picturetest.CornersJPEG(16, 8), picturetest.JPEGExif(6), picturetest.JPEGProfile(picturetest.ICCProfile("RGB "))))
	f.Add(picturetest.ProgressiveJPEG())
	f.Add(picturetest.RestartJPEG())
	f.Add(picturetest.PNGWith(picturetest.CornersPNG(16, 8), picturetest.PNGChunk("eXIf", picturetest.EXIF(binary.BigEndian, 5))))
	f.Add(picturetest.GIF(6, 7))
	f.Add(picturetest.WebPContainer(picturetest.VP8X(0x08, 32, 16), picturetest.WebPCorners(false)[12:],
		picturetest.WebPChunk("EXIF", picturetest.EXIF(binary.LittleEndian, 8))))
	f.Fuzz(func(t *testing.T, data []byte) {
		img, err := picture.Inspect(bytes.NewReader(data))
		// A large header over few bytes only costs the time of the fuzzer.
		if err != nil || img.Width*img.Height > 1<<16 {
			return
		}
		out, err := picture.Clean(t.Context(), img)
		if err != nil || len(out.Data) > picture.MaxBytes {
			return
		}
		if _, err := picture.Inspect(bytes.NewReader(out.Data)); err != nil {
			t.Errorf("Inspect() of the result: %v", err)
		}
	})
}

// iccpData is the data of an iCCP chunk with the profile.
func iccpData(profile []byte) []byte {
	var b bytes.Buffer
	b.WriteString("profile\x00\x00")
	z := zlib.NewWriter(&b)
	_, _ = z.Write(profile)
	_ = z.Close()
	return b.Bytes()
}

func inflate(t *testing.T, data []byte) []byte {
	t.Helper()
	z, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(z)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
