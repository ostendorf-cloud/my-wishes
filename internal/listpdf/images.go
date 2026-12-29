// SPDX-License-Identifier: Apache-2.0

// Package listpdf renders printable owner data without access to storage or the network.
package listpdf

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"

	"github.com/boombuler/barcode/qr"
	"github.com/signintech/gopdf"
	"golang.org/x/image/draw"

	// Register WebP for image.DecodeConfig and image.Decode.
	_ "golang.org/x/image/webp"

	"github.com/ostendorf-cloud/my-wishes/internal/picture"
)

type graphic struct {
	data []byte
	w, h int
}

func thumbnail(data []byte) graphic {
	if len(data) == 0 || len(data) > picture.MaxBytes {
		return graphic{}
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > picture.MaxSide || cfg.Height > picture.MaxSide || cfg.Width*cfg.Height > picture.MaxPixels {
		return graphic{}
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return graphic{}
	}
	side := max(cfg.Width, cfg.Height)
	w, h := max(1, cfg.Width*192/side), max(1, cfg.Height*192/side)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.BiLinear.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Over, nil)
	var buf bytes.Buffer
	if jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 85}) != nil {
		return graphic{}
	}
	return graphic{buf.Bytes(), w, h}
}

func qrImage(link string) graphic {
	code, err := qr.Encode(link, qr.M, qr.Unicode)
	if err != nil {
		return graphic{}
	}
	side := code.Bounds().Dx() + 8
	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds().Inset(4), code, image.Point{}, draw.Src)
	var buf bytes.Buffer
	if png.Encode(&buf, dst) != nil {
		return graphic{}
	}
	return graphic{buf.Bytes(), side, side}
}

func (d *document) place(g graphic, x, y, size float64) error {
	if g.data == nil {
		return nil
	}
	holder, err := gopdf.ImageHolderByBytes(g.data)
	if err != nil {
		return err
	}
	scale := size / float64(max(g.w, g.h))
	return d.ImageByHolder(holder, x, y, &gopdf.Rect{W: float64(g.w) * scale, H: float64(g.h) * scale})
}
