package vips

import (
	"bytes"
	"os"
	"testing"
)

// Run with GOVIPS_BENCH_FILE=/path/to/image go test ./vips -run '^$'
// -bench BenchmarkFileLoading -benchmem -count 5. Use a fresh process so
// Startup applies this benchmark's cache/concurrency settings.
func BenchmarkFileLoading(b *testing.B) {
	path := os.Getenv("GOVIPS_BENCH_FILE")
	if path == "" {
		b.Skip("set GOVIPS_BENCH_FILE to a TIFF, JPEG, or JPEG2000 fixture")
	}
	LoggingSettings(nil, LogLevelError)
	if err := Startup(&Config{ConcurrencyLevel: 1, MaxCacheSize: 0}); err != nil {
		b.Fatal(err)
	}
	for _, operation := range []string{"info", "thumbnail", "region", "rotate"} {
		b.Run(operation, func(b *testing.B) {
			var expected []byte
			for _, loader := range []string{"buffer", "reader", "direct"} {
				// Check equivalent results outside the measured loop. Every
				// timed iteration opens a fresh image and forces pixel evaluation
				// by encoding, except info (intentionally header-only).
				output := fileLoadingWork(b, path, loader, operation)
				if expected == nil {
					expected = output
				} else if !bytes.Equal(expected, output) {
					b.Fatalf("%s/%s output differs from buffer loader", operation, loader)
				}
				b.Run(loader, func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						fileLoadingWork(b, path, loader, operation)
					}
				})
			}
		})
	}
}

func fileLoadingWork(b *testing.B, path, loader, operation string) []byte {
	params := NewImportParams()
	if operation == "region" || operation == "rotate" {
		params.Access.Set(AccessRandom)
	} else {
		params.Access.Set(AccessSequential)
	}
	var img *ImageRef
	var err error
	switch loader {
	case "buffer":
		img, err = LoadImageFromFile(path, params)
	case "reader":
		var f *os.File
		f, err = os.Open(path)
		if err != nil {
			b.Fatal(err)
		}
		defer f.Close()
		img, err = LoadImageFromReader(f, params)
	case "direct":
		img, err = LoadImageFromFileDirect(path, params)
	}
	if err != nil {
		b.Fatal(err)
	}
	defer img.Close()
	if operation == "info" {
		// Encode dimensions without causing a pixel read.
		return []byte{byte(img.Width()), byte(img.Width() >> 8), byte(img.Width() >> 16), byte(img.Height()), byte(img.Height() >> 8), byte(img.Height() >> 16)}
	}
	if operation == "region" {
		w, h := img.Width()/8, img.Height()/8
		err = img.ExtractArea(img.Width()/2, img.Height()/2, w, h)
	} else if operation == "rotate" {
		err = img.Rotate(Angle90)
	}
	if err != nil {
		b.Fatal(err)
	}
	if err = img.Resize(256/float64(img.Width()), KernelLanczos3); err != nil {
		b.Fatal(err)
	}
	export := NewJpegExportParams()
	export.StripMetadata = true
	output, _, err := img.ExportJpeg(export)
	if err != nil {
		b.Fatal(err)
	}
	return output
}
