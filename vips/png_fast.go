//go:build fpng

package vips

// #include <vips/vips.h>
import "C"

import (
	"errors"
	"unsafe"

	"github.com/davidbyttow/govips/v2/vips/internal/fpng"
)

func validateFastPNG(in *C.VipsImage, p PngExportParams) error {
	strip := p.StripMetadata
	if p.Keep != 0 {
		strip = p.Keep == ForeignKeepNone
	}
	switch {
	case !strip:
		return errors.New("PngEncoderFast requires StripMetadata or Keep: ForeignKeepNone")
	case p.Profile != "" || p.Palette || p.Interlace || p.Quality != 0 || p.Dither != 0 ||
		(p.Bitdepth != 0 && p.Bitdepth != 8):
		return errors.New("PngEncoderFast only supports 8-bit output without profiles, palette, quality, dither or interlace")
	case (p.Compression != 0 && p.Compression != 6) || (p.Filter != 0 && p.Filter != PngFilterNone):
		return errors.New("PngEncoderFast chooses its own compression and filter")
	case in == nil:
		return errors.New("attempt to save a closed ImageRef")
	case in.Coding != C.VIPS_CODING_NONE || in.BandFmt != C.VIPS_FORMAT_UCHAR ||
		in.Type != C.VIPS_INTERPRETATION_sRGB || (in.Bands != 3 && in.Bands != 4):
		return errors.New("PngEncoderFast requires 8-bit sRGB or sRGBA pixels")
	case vipsGetPageHeight(in) != int(in.Ysize):
		return errors.New("PngEncoderFast requires a single frame")
	case !fpng.ValidSize(int(in.Xsize), int(in.Ysize), int(in.Bands)):
		return errors.New("image dimensions exceed PngEncoderFast limits")
	}
	return nil
}

func saveFastPNG(in *C.VipsImage) ([]byte, error) {
	// Borrow the packed libvips pixels directly, avoiding a second
	// full-frame copy into the Go heap via ImageRef.ToBytes.
	var size C.size_t
	data := C.vips_image_write_to_memory(in, &size)
	if data == nil {
		return nil, handleVipsError()
	}
	defer gFreePointer(data)
	return fpng.Encode(unsafe.Slice((*byte)(data), size), int(in.Xsize), int(in.Ysize), int(in.Bands))
}
