package vips

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImageRef_ExportAvif_Encoder(t *testing.T) {
	require.NoError(t, Startup(nil))
	probe, err := Black(1, 1)
	require.NoError(t, err)
	_, _, err = probe.ExportAvif(NewAvifExportParams())
	probe.Close()
	if err != nil {
		t.Skip("AVIF save is not supported in this environment")
	}

	for _, encoder := range []HeifEncoder{HeifEncoderAuto, HeifEncoderAom} {
		img, err := Black(64, 64)
		require.NoError(t, err)

		buf, _, err := img.ExportAvif(&AvifExportParams{Quality: 50, Bitdepth: 8, Effort: 3, Encoder: encoder})
		img.Close()
		require.NoError(t, err, "encoder %d", encoder)
		assert.Equal(t, ImageTypeAVIF, DetermineImageType(buf), "encoder %d", encoder)
	}
}
