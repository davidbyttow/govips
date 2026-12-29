package vips

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadImageFromFileDirectParity(t *testing.T) {
	require.NoError(t, Startup(nil))
	defer AssertNoLeaks(t)
	for _, file := range []string{"jpg-24bit.jpg", "png-24bit.png", "tif.tif", "avif-8bit.avif", "bmp.bmp", "psd.example.psd", "svg.svg", "jp2k-orientation-6.jp2"} {
		t.Run(file, func(t *testing.T) {
			buffer, err := LoadImageFromFile(resources+file, nil)
			if err != nil {
				t.Skipf("codec unavailable: %v", err)
			}
			defer buffer.Close()
			direct, err := LoadImageFromFileDirect(resources+file, nil)
			require.NoError(t, err)
			defer direct.Close()
			assert.Equal(t, buffer.Format(), direct.Format())
			assert.Equal(t, buffer.OriginalFormat(), direct.OriginalFormat())
			assert.Equal(t, buffer.Width(), direct.Width())
			assert.Equal(t, buffer.Height(), direct.Height())
			assert.Nil(t, direct.buf)
			want, _, err := buffer.ExportPng(nil)
			require.NoError(t, err)
			got, _, err := direct.ExportPng(nil)
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

func TestLoadImageFromFileDirectImportParams(t *testing.T) {
	require.NoError(t, Startup(nil))
	params := NewImportParams()
	params.JpegShrinkFactor.Set(2)
	buffer, err := LoadImageFromFile(resources+"jpg-24bit.jpg", params)
	require.NoError(t, err)
	defer buffer.Close()
	direct, err := LoadImageFromFileDirect(resources+"jpg-24bit.jpg", params)
	require.NoError(t, err)
	defer direct.Close()
	assert.Equal(t, buffer.Width(), direct.Width())
	assert.Equal(t, buffer.Height(), direct.Height())
}

func TestLoadImageFromFileDirectPage(t *testing.T) {
	require.NoError(t, Startup(nil))
	params := NewImportParams()
	params.Page.Set(1)
	params.NumPages.Set(1)
	buffer, err := LoadImageFromFile(resources+"webp-animated.webp", params)
	require.NoError(t, err)
	defer buffer.Close()
	direct, err := LoadImageFromFileDirect(resources+"webp-animated.webp", params)
	require.NoError(t, err)
	defer direct.Close()
	want, _, err := buffer.ExportPng(nil)
	require.NoError(t, err)
	got, _, err := direct.ExportPng(nil)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestLoadImageFromFileDirectUnknownPrefixOptions(t *testing.T) {
	require.NoError(t, Startup(nil))
	// The complete SVG is longer than the prefix inspected in Go. libvips
	// can identify it; its loader must still receive the density option.
	path := filepath.Join(t.TempDir(), "large.svg")
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="1in" height="1in"><!--` + strings.Repeat("x", 2048) + `--></svg>`
	require.NoError(t, os.WriteFile(path, []byte(svg), 0600))
	params := NewImportParams()
	params.Density.Set(144)
	// Physical SVG units can render differently across libvips/librsvg
	// versions. Compare loaders instead of assuming a fixed pixel size.
	buffer, err := LoadImageFromBuffer([]byte(svg), params)
	require.NoError(t, err)
	defer buffer.Close()
	defaults, err := LoadImageFromFileDirect(path, nil)
	require.NoError(t, err)
	defer defaults.Close()
	require.Greater(t, buffer.Width(), defaults.Width(), "density must affect the fixture")
	require.Greater(t, buffer.Height(), defaults.Height(), "density must affect the fixture")
	img, err := LoadImageFromFileDirect(path, params)
	require.NoError(t, err)
	defer img.Close()
	assert.Equal(t, buffer.Width(), img.Width())
	assert.Equal(t, buffer.Height(), img.Height())
	assert.Equal(t, ImageTypeSVG, img.OriginalFormat())
}

func TestLoadImageFromFileDirectInvalidInput(t *testing.T) {
	require.NoError(t, Startup(nil))
	defer AssertNoLeaks(t)
	dir := t.TempDir()
	bad := filepath.Join(dir, "invalid.tif")
	require.NoError(t, os.WriteFile(bad, []byte("not an image"), 0600))
	for _, path := range []string{filepath.Join(dir, "missing.tif"), bad, dir, ""} {
		img, err := LoadImageFromFileDirect(path, nil)
		require.Error(t, err)
		require.Nil(t, img)
	}
}

func TestLoadImageFromFileDirect(t *testing.T) {
	require.NoError(t, Startup(&Config{}))

	img, err := LoadImageFromFileDirect(resources+"tif.tif", nil)
	require.NoError(t, err)
	defer img.Close()

	assert.Greater(t, img.Width(), 0)
	assert.Greater(t, img.Height(), 0)
	assert.Equal(t, ImageTypeTIFF, img.Format())
	assert.Equal(t, ImageTypeTIFF, img.OriginalFormat())
	assert.Nil(t, img.buf)
}

func TestLoadImageFromFileDirectCopy(t *testing.T) {
	require.NoError(t, Startup(&Config{}))

	img, err := LoadImageFromFileDirect(resources+"tif.tif", nil)
	require.NoError(t, err)
	defer img.Close()

	copy, err := img.Copy()
	require.NoError(t, err)
	defer copy.Close()

	assert.Equal(t, img.Width(), copy.Width())
	assert.Equal(t, img.Height(), copy.Height())
	assert.Equal(t, img.Format(), copy.Format())
	assert.Equal(t, img.OriginalFormat(), copy.OriginalFormat())
	assert.Nil(t, copy.buf)
	img.Close()
	// The copy owns its image graph even after the original is closed.
	_, _, err = copy.ExportPng(nil)
	require.NoError(t, err)
}

func TestLoadImageFromFileDirectRejectsNULFilename(t *testing.T) {
	require.NoError(t, Startup(&Config{}))

	img, err := LoadImageFromFileDirect(resources+"tif.tif\x00ignored", nil)
	require.Error(t, err)
	assert.Nil(t, img)
	assert.Contains(t, err.Error(), "filename contains NUL")
}

func TestLoadImageFromFileDirectReplacedFile(t *testing.T) {
	require.NoError(t, Startup(nil))
	filename := filepath.Join(t.TempDir(), "photo.jpg")
	for _, width := range []int{32, 64} {
		src, err := Black(width, 8)
		require.NoError(t, err)
		data, _, err := src.ExportJpeg(nil)
		src.Close()
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filename+".tmp", data, 0600))
		require.NoError(t, os.Rename(filename+".tmp", filename))

		img, err := NewImageFromFileDirect(filename)
		require.NoError(t, err)
		got := img.Width()
		_, err = img.ToBytes()
		img.Close()
		require.NoError(t, err)
		require.Equal(t, width, got)
	}
}
