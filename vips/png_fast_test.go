//go:build fpng

package vips

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"math/rand"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPngEncoderFastRoundTrip(t *testing.T) {
	defer assertNoNewImageRefs(t, OpenImageRefs())
	for _, tc := range []struct {
		name        string
		w, h, bands int
	}{
		{"tiny", 1, 1, 3},
		{"rgb", 127, 19, 3},
		{"rgba", 131, 257, 4},
		{"wide", 65535, 1, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pixels := make([]byte, tc.w*tc.h*tc.bands)
			// High entropy also exercises the stored DEFLATE block path.
			rand.New(rand.NewSource(42)).Read(pixels)
			if tc.bands == 4 {
				pixels[3] = 0 // Preserve RGB even behind zero alpha.
			}
			img, err := NewImageFromMemory(pixels, tc.w, tc.h, tc.bands, BandFormatUchar, InterpretationSRGB)
			require.NoError(t, err)
			defer img.Close()

			p := NewPngExportParams()
			p.Encoder = PngEncoderFast
			p.StripMetadata = true
			buf, meta, err := img.ExportPng(p)
			require.NoError(t, err)
			require.Equal(t, ImageTypePNG, meta.Format)
			require.Equal(t, tc.w, meta.Width)
			require.Equal(t, tc.h, meta.Height)
			decoded, err := png.Decode(bytes.NewReader(buf))
			require.NoError(t, err)
			require.Equal(t, image.Rect(0, 0, tc.w, tc.h), decoded.Bounds())
			for i := 0; i < tc.w*tc.h; i++ {
				src := pixels[i*tc.bands:]
				want := color.NRGBA{R: src[0], G: src[1], B: src[2], A: 255}
				if tc.bands == 4 {
					want.A = src[3]
				}
				got := color.NRGBAModel.Convert(decoded.At(i%tc.w, i/tc.w))
				if got != want {
					t.Fatalf("pixel %d: got %v, want %v", i, got, want)
				}
			}
			var out bytes.Buffer
			require.NoError(t, img.SaveToWriterPng(&out, p))
			require.Equal(t, buf, out.Bytes())
		})
	}
}

func TestPngEncoderFastOptions(t *testing.T) {
	img, err := NewImageFromFile(resources + "with_alpha.png")
	require.NoError(t, err)
	defer img.Close()
	for _, tc := range []struct {
		name   string
		change func(*PngExportParams)
	}{
		{"unknown", func(p *PngExportParams) { p.Encoder = 99 }},
		{"metadata", func(p *PngExportParams) { p.StripMetadata = false }},
		{"keep-overrides-strip", func(p *PngExportParams) { p.Keep = ForeignKeepIcc }},
		{"profile", func(p *PngExportParams) { p.Profile = "sRGB" }},
		{"interlace", func(p *PngExportParams) { p.Interlace = true }},
		{"palette", func(p *PngExportParams) { p.Palette = true }},
		{"bitdepth", func(p *PngExportParams) { p.Bitdepth = 16 }},
		{"quality", func(p *PngExportParams) { p.Quality = 80 }},
		{"dither", func(p *PngExportParams) { p.Dither = 0.5 }},
		{"filter", func(p *PngExportParams) { p.Filter = PngFilterSub }},
		{"compression", func(p *PngExportParams) { p.Compression = 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &PngExportParams{Encoder: PngEncoderFast, StripMetadata: true}
			tc.change(p)
			checkFastPNGError(t, img, p)
		})
	}
}

func checkFastPNGError(t *testing.T, img *ImageRef, p *PngExportParams) {
	t.Helper()
	buf, meta, err := img.ExportPng(p)
	require.Error(t, err)
	require.Nil(t, buf)
	require.Nil(t, meta)
	var out bytes.Buffer
	require.EqualError(t, img.SaveToWriterPng(&out, p), err.Error())
	require.Zero(t, out.Len())
}

func TestPngEncoderFastUnsupportedInput(t *testing.T) {
	for _, tc := range []struct {
		name   string
		bands  int
		format BandFormat
		interp Interpretation
	}{
		{"gray", 1, BandFormatUchar, InterpretationBW},
		{"gray-alpha", 2, BandFormatUchar, InterpretationBW},
		{"cmyk", 4, BandFormatUchar, InterpretationCMYK},
		{"16bit", 3, BandFormatUshort, InterpretationSRGB},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img, err := NewImageFromMemory(make([]byte, tc.bands*bandFormatSizes[tc.format]), 1, 1, tc.bands, tc.format, tc.interp)
			require.NoError(t, err)
			defer img.Close()
			checkFastPNGError(t, img, &PngExportParams{Encoder: PngEncoderFast, StripMetadata: true})
		})
	}
	img, err := NewImageFromFile(resources + "with_alpha.png")
	require.NoError(t, err)
	defer img.Close()
	require.NoError(t, img.SetPageHeight(img.Height()/2))
	checkFastPNGError(t, img, &PngExportParams{Encoder: PngEncoderFast, StripMetadata: true})
}

type pngShortWriter struct{}

func (pngShortWriter) Write(data []byte) (int, error) { return len(data) - 1, nil }

func TestPngEncoderFastWriter(t *testing.T) {
	img, err := NewImageFromFile(resources + "has-icc-profile.png")
	require.NoError(t, err)
	defer img.Close()
	p := &PngExportParams{Encoder: PngEncoderFast, StripMetadata: true, Bitdepth: 8}
	buf, _, err := img.ExportPng(p)
	require.NoError(t, err)
	require.True(t, img.HasICCProfile())
	require.Equal(t, keepMeta{}, readKeepMeta(t, buf))
	if keepSupported() {
		p.Keep, p.StripMetadata = ForeignKeepNone, false
	}
	var out bytes.Buffer
	require.NoError(t, img.SaveToWriterPng(&out, p))
	require.Equal(t, buf, out.Bytes())

	writeErr := errors.New("write failed")
	require.True(t, errors.Is(img.SaveToWriterPng(&errWriter{err: writeErr}, p), writeErr))
	require.True(t, errors.Is(img.SaveToWriterPng(pngShortWriter{}, p), io.ErrShortWrite))
}

func TestPngEncoderFastSequential(t *testing.T) {
	data, err := os.ReadFile(resources + "png-24bit+alpha.png")
	require.NoError(t, err)
	params := NewImportParams()
	params.Access.Set(AccessSequential)
	src, err := LoadImageFromReader(bytes.NewReader(data), params)
	require.NoError(t, err)
	defer src.Close()

	p := &PngExportParams{Encoder: PngEncoderFast, StripMetadata: true}
	var out bytes.Buffer
	require.NoError(t, src.SaveToWriterPng(&out, p))
	input, err := png.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	got, err := png.Decode(&out)
	require.NoError(t, err)
	require.Equal(t, input, got)
}
