//go:build fpng

// Package fpng encodes packed RGB and RGBA pixels with the bundled fpng encoder.
package fpng

// #cgo CXXFLAGS: -std=c++11 -O3 -fno-strict-aliasing -DNDEBUG -DFPNG_NO_STDIO -DFPNG_NO_SSE=1 -DFPNG_USE_UNALIGNED_LOADS=0
// #include "encode.h"
import "C"

import (
	"errors"
	"math"
	"unsafe"
)

// ValidSize checks the limits before libvips materializes the image.
func ValidSize(w, h, bands int) bool {
	// fpng 1.0.6 writes only the low 16 bits of each dimension to IHDR.
	if w < 1 || w > math.MaxUint16 || h < 1 || h > math.MaxUint16 || (bands != 3 && bands != 4) {
		return false
	}
	// Worst case: one filter byte per row, stored DEFLATE blocks, zlib
	// and PNG framing. Both fpng's offsets and C.GoBytes must fit.
	raw := int64(w*bands+1) * int64(h)
	return raw+5*((raw+65534)/65535)+80 <= math.MaxInt32
}

// Encode borrows pixels for the call and returns a Go-owned PNG.
func Encode(pixels []byte, w, h, bands int) ([]byte, error) {
	if !ValidSize(w, h, bands) || len(pixels) != w*h*bands {
		return nil, errors.New("fpng: invalid pixel buffer")
	}
	out := C.govips_fpng_encode(unsafe.Pointer(&pixels[0]), C.int(w), C.int(h), C.int(bands))
	if out.owner == nil {
		return nil, errors.New("fpng: encoding failed")
	}
	defer C.govips_fpng_free(out.owner)
	return C.GoBytes(out.data, C.int(out.size)), nil
}
