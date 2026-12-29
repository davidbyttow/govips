//go:build !fpng

package vips

// #include <vips/vips.h>
import "C"

import "errors"

var errFastPNGDisabled = errors.New("PngEncoderFast requires building with -tags fpng")

func validateFastPNG(*C.VipsImage, PngExportParams) error { return errFastPNGDisabled }
func saveFastPNG(*C.VipsImage) ([]byte, error)            { return nil, errFastPNGDisabled }
