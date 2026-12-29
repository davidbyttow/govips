//go:build !fpng

package vips

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPngEncoderFastDisabled(t *testing.T) {
	img, err := NewImageFromFile(resources + "with_alpha.png")
	require.NoError(t, err)
	defer img.Close()
	p := &PngExportParams{Encoder: PngEncoderFast, StripMetadata: true}
	_, _, err = img.ExportPng(p)
	require.Error(t, err)
	require.Contains(t, err.Error(), "-tags fpng")
	require.EqualError(t, img.SaveToWriterPng(io.Discard, p), err.Error())
}
