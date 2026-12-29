//go:build fpng

package vips

import (
	"os"
	"testing"
)

// BenchmarkPNGConversion includes decode, PNG export and Close, with no
// file I/O in the timed loop. Use -cpu=1,4 to compare one and four workers.
func BenchmarkPNGConversion(b *testing.B) {
	if err := Startup(nil); err != nil {
		b.Fatal(err)
	}
	for _, file := range []string{
		"jpg-24bit-rgb-no-icc.jpg", "has-icc-profile.png", "png-24bit.png",
		"png-24bit+alpha.png", "copyright.jpeg", "with_alpha.png", "jpg-24bit-icc-iec.jpg",
	} {
		b.Run(file, func(b *testing.B) {
			data, err := os.ReadFile(resources + file)
			if err != nil {
				b.Fatal(err)
			}
			for _, name := range []string{"default", "sub1", "fast"} {
				b.Run(name, func(b *testing.B) {
					p := NewPngExportParams()
					p.StripMetadata = true
					switch name {
					case "sub1":
						p.Compression, p.Filter = 1, PngFilterSub
					case "fast":
						p.Encoder = PngEncoderFast
					}
					convert := func() (int, error) {
						img, err := NewImageFromBuffer(data)
						if err != nil {
							return 0, err
						}
						defer img.Close()
						buf, _, err := img.ExportPng(p)
						return len(buf), err
					}
					size, err := convert()
					if err != nil {
						b.Fatal(err)
					}
					b.ResetTimer()
					b.RunParallel(func(pb *testing.PB) {
						for pb.Next() {
							if _, err := convert(); err != nil {
								b.Error(err)
								return
							}
						}
					})
					b.ReportMetric(float64(size), "PNG-bytes/op")
				})
			}
		})
	}
}
