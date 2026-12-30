package vips

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	stdjpeg "image/jpeg"
	"math"
	"math/rand"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	ret := m.Run()
	Shutdown()
	os.Exit(ret)
}

func TestOpenImageRefs(t *testing.T) {
	require.NoError(t, Startup(nil))

	before := OpenImageRefs()

	img1, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	img2, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	img3, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	assert.Equal(t, before+3, OpenImageRefs())

	img1.Close()
	img2.Close()
	assert.Equal(t, before+1, OpenImageRefs())

	// Double close should not go negative
	img1.Close()
	assert.Equal(t, before+1, OpenImageRefs())

	img3.Close()
	assert.Equal(t, before, OpenImageRefs())
}

func TestAssertNoLeaks(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	img.Close()

	// Should pass with no leaks
	AssertNoLeaks(t)
}

func TestImageRef_WebP(t *testing.T) {
	require.NoError(t, Startup(nil))

	srcBytes, err := os.ReadFile(resources + "webp+alpha.webp")
	require.NoError(t, err)

	src := bytes.NewReader(srcBytes)
	img, err := NewImageFromReader(src)
	require.NoError(t, err)
	require.NotNil(t, img)

	_, _, err = img.ExportWebp(nil)
	assert.NoError(t, err)
}

func TestImageRef_WebP__ReducedEffort(t *testing.T) {
	require.NoError(t, Startup(nil))

	srcBytes, err := os.ReadFile(resources + "webp+alpha.webp")
	require.NoError(t, err)

	src := bytes.NewReader(srcBytes)
	img, err := NewImageFromReader(src)
	require.NoError(t, err)
	require.NotNil(t, img)

	params := NewWebpExportParams()
	params.ReductionEffort = 2
	_, _, err = img.ExportWebp(params)
	assert.NoError(t, err)
}

func TestImageRef_WebP__NearLossless(t *testing.T) {
	require.NoError(t, Startup(nil))

	srcBytes, err := os.ReadFile(resources + "webp+alpha.webp")
	require.NoError(t, err)

	src := bytes.NewReader(srcBytes)
	img, err := NewImageFromReader(src)
	require.NoError(t, err)
	require.NotNil(t, img)

	params := NewWebpExportParams()
	params.NearLossless = true
	_, _, err = img.ExportWebp(params)
	assert.NoError(t, err)
}

func TestImageRef_WebP__TargetSize(t *testing.T) {
	require.NoError(t, Startup(nil))

	if MajorVersion < 8 || (MajorVersion == 8 && MinorVersion < 17) ||
		(MajorVersion == 8 && MinorVersion == 17 && MicroVersion < 4) {
		t.Skipf("webpsave target_size requires libvips 8.17.4+, found %s", Version)
	}

	srcBytes, err := os.ReadFile(resources + "png-24bit.png")
	require.NoError(t, err)

	src := bytes.NewReader(srcBytes)
	img, err := NewImageFromReader(src)
	require.NoError(t, err)
	require.NotNil(t, img)

	defaultOut, _, err := img.ExportWebp(NewWebpExportParams())
	require.NoError(t, err)

	// TargetSize asks libvips to search for a quality that lands near this
	// budget instead of the default fixed Quality. Setting it well below the
	// default-quality output size should shrink the result.
	params := NewWebpExportParams()
	params.TargetSize = len(defaultOut) / 4
	targetOut, _, err := img.ExportWebp(params)
	require.NoError(t, err)

	assert.Less(t, len(targetOut), len(defaultOut))
}

func TestImageRef_PNG(t *testing.T) {
	require.NoError(t, Startup(nil))

	srcBytes, err := os.ReadFile(resources + "png-24bit.png")
	require.NoError(t, err)

	src := bytes.NewReader(srcBytes)
	img, err := NewImageFromReader(src)
	require.NoError(t, err)
	require.NotNil(t, img)

	// check random access by encoding twice
	_, _, err = img.ExportNative()
	assert.NoError(t, err)
	_, _, err = img.ExportNative()
	assert.NoError(t, err)
}

func TestImageRef_HEIF(t *testing.T) {
	skipIfHeifSaveUnsupported(t)

	raw, err := os.ReadFile(resources + "heic-24bit-exif.heic")
	require.NoError(t, err)

	img, err := NewImageFromBuffer(raw)
	require.NoError(t, err)
	require.NotNil(t, img)

	_, metadata, err := img.ExportNative()
	assert.NoError(t, err)
	assert.Equal(t, ImageTypeHEIF, metadata.Format)
}

func TestImageRef_HEIF_MIF1(t *testing.T) {
	skipIfHeifSaveUnsupported(t)

	raw, err := os.ReadFile(resources + "heic-24bit.heic")
	require.NoError(t, err)

	img, err := NewImageFromBuffer(raw)
	require.NoError(t, err)
	require.NotNil(t, img)

	_, metadata, err := img.ExportNative()
	assert.NoError(t, err)
	assert.Equal(t, ImageTypeHEIF, metadata.Format)
}

func TestImageRef_HEIF_ftypmsf1(t *testing.T) {
	skipIfHeifSaveUnsupported(t)

	raw, err := os.ReadFile(resources + "heic-ftypmsf1.heic")
	require.NoError(t, err)

	img, err := NewImageFromBuffer(raw)
	require.NoError(t, err)
	require.NotNil(t, img)

	_, metadata, err := img.ExportNative()
	assert.NoError(t, err)
	assert.Equal(t, ImageTypeHEIF, metadata.Format)
}

func TestImageRef_SVG(t *testing.T) {
	require.NoError(t, Startup(nil))

	raw, err := os.ReadFile(resources + "svg.svg")
	require.NoError(t, err)

	img, err := NewImageFromBuffer(raw)
	require.NoError(t, err)
	require.NotNil(t, img)

	assert.Equal(t, ImageTypeSVG, img.Metadata().Format)
}

func TestImageRef_SVG_1(t *testing.T) {
	require.NoError(t, Startup(nil))

	raw, err := os.ReadFile(resources + "svg_1.svg")
	require.NoError(t, err)

	img, err := NewImageFromBuffer(raw)
	require.NoError(t, err)
	require.NotNil(t, img)

	assert.Equal(t, ImageTypeSVG, img.Metadata().Format)
}

func TestImageRef_SVG_2(t *testing.T) {
	require.NoError(t, Startup(nil))

	raw, err := os.ReadFile(resources + "svg_2.svg")
	require.NoError(t, err)

	img, err := NewImageFromBuffer(raw)
	require.NoError(t, err)
	require.NotNil(t, img)

	assert.Equal(t, ImageTypeSVG, img.Metadata().Format)
}

func TestImageRef_OverSizedMetadata(t *testing.T) {
	require.NoError(t, Startup(nil))

	srcBytes, err := os.ReadFile(resources + "png-bad-metadata.png")
	require.NoError(t, err)

	src := bytes.NewReader(srcBytes)
	img, err := NewImageFromReader(src)
	assert.NoError(t, err)
	assert.NotNil(t, img)
}

func TestImageRef_Resize__Error(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.Resize(-1, KernelLanczos3)
	require.Error(t, err)
}

func TestImageRef_ExtractArea__Error(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.ExtractArea(1, 2, 10000, 4)
	require.Error(t, err)
}

func TestImageRef_HasAlpha__True(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit+alpha.png")
	require.NoError(t, err)

	assert.True(t, img.HasAlpha())
}

func TestImageRef_HasAlpha__False(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	assert.False(t, img.HasAlpha())
}

func TestImageRef_AddAlpha(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	require.NotNil(t, img)

	err = img.AddAlpha()
	assert.NoError(t, err)
	assert.True(t, img.HasAlpha(), "has alpha")

	_, _, err = img.ExportNative()
	assert.NoError(t, err)
}

func TestImageRef_AddAlpha__Idempotent(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit+alpha.png")
	require.NoError(t, err)
	require.NotNil(t, img)

	err = img.AddAlpha()
	assert.NoError(t, err)

	assert.True(t, img.HasAlpha(), "has alpha")
	_, _, err = img.ExportNative()
	assert.NoError(t, err)
}

func TestImageRef_HasProfile__True(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "jpg-24bit-icc-adobe-rgb.jpg")
	require.NoError(t, err)
	require.NotNil(t, img)

	assert.True(t, img.HasProfile())
}

func TestImageRef_HasIPTC__True(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "jpg-24bit-icc-adobe-rgb.jpg")
	require.NoError(t, err)
	require.NotNil(t, img)

	assert.True(t, img.HasIPTC())
}

func TestImageRef_HasIPTC__False(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)
	require.NotNil(t, img)

	assert.False(t, img.HasIPTC())
}

func TestImageRef_HasProfile__False(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)

	assert.False(t, img.HasProfile())
}

func TestImageRef_GetOrientation__HasEXIF(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "jpg-orientation-6.jpg")
	require.NoError(t, err)

	assert.Equal(t, 6, image.Orientation())
}

func TestImageRef_GetOrientation__NoEXIF(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	assert.Equal(t, 0, image.Orientation())
}

func TestImageRef_SetOrientation__HasEXIF(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "jpg-orientation-6.jpg")
	require.NoError(t, err)

	err = image.SetOrientation(5)
	require.NoError(t, err)

	assert.Equal(t, 5, image.Orientation())
}

func TestImageRef_SetOrientation__NoEXIF(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.SetOrientation(5)
	require.NoError(t, err)

	assert.Equal(t, 5, image.Orientation())
}

func TestImageRef_RemoveOrientation__HasEXIF(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "jpg-orientation-6.jpg")
	require.NoError(t, err)

	err = image.RemoveOrientation()
	require.NoError(t, err)

	assert.Equal(t, 0, image.Orientation())
}

func TestImageRef_RemoveOrientation__NoEXIF(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.RemoveOrientation()
	require.NoError(t, err)

	assert.Equal(t, 0, image.Orientation())
}

func TestImageRef_RemoveMetadata__RetainsProfile(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "jpg-24bit-icc-adobe-rgb.jpg")
	require.NoError(t, err)

	require.True(t, image.HasIPTC())

	err = image.RemoveMetadata()
	require.NoError(t, err)

	assert.False(t, image.HasIPTC())
	assert.True(t, image.HasICCProfile())
}

func TestImageRef_RemoveMetadata__RetainsOrientation(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "jpg-orientation-5.jpg")
	require.NoError(t, err)

	err = image.RemoveMetadata()
	require.NoError(t, err)

	assert.Equal(t, 5, image.Orientation())
}

func TestImageRef_RemoveMetadata__RetainsNPages(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "gif-animated.gif")
	require.NoError(t, err)

	err = image.RemoveMetadata()
	require.NoError(t, err)

	assert.Equal(t, 8, image.Pages())
}

func TestImageRef_RemoveMetadata__RetainsPageHeight(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "gif-animated.gif")
	require.NoError(t, err)

	err = image.RemoveMetadata()
	require.NoError(t, err)

	assert.Equal(t, 128, image.PageHeight())
}

func TestImageRef_Loop(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "gif-animated.gif")
	require.NoError(t, err)

	err = image.SetLoop(3)
	require.NoError(t, err)

	assert.Equal(t, 3, image.Loop())

	err = image.SetLoop(0)
	require.NoError(t, err)

	assert.Equal(t, 0, image.Loop())
}

func TestImageRef_RemoveMetadata__RetainsLoop(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "gif-animated.gif")
	require.NoError(t, err)

	err = image.SetLoop(5)
	require.NoError(t, err)

	err = image.RemoveMetadata()
	require.NoError(t, err)

	assert.Equal(t, 5, image.Loop())
}

func TestImageRef_RemoveMetadata__RetainsDelay(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "gif-animated.gif")
	require.NoError(t, err)

	delay, err := image.PageDelay()
	require.NoError(t, err)
	require.NotNil(t, delay)

	err = image.RemoveMetadata()
	require.NoError(t, err)

	delayAfter, err := image.PageDelay()
	require.NoError(t, err)
	assert.Equal(t, delay, delayAfter)
}

// Known issue: libvips does not write EXIF into WebP:
// https://github.com/libvips/libvips/pull/1745
func TestImageRef_RemoveMetadata__RetainsOrientation__WebP(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "webp-orientation-6.webp")
	require.NoError(t, err)

	err = image.RemoveMetadata()
	require.NoError(t, err)

	assert.Equal(t, 6, image.Orientation())
}

func TestImageRef_RemoveICCProfile(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "jpg-24bit-icc-adobe-rgb.jpg")
	require.NoError(t, err)

	require.True(t, image.HasIPTC())

	err = image.RemoveICCProfile()
	require.NoError(t, err)

	assert.False(t, image.HasICCProfile())
	assert.True(t, image.HasIPTC())
}

func TestImageRef_TransformICCProfile(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "jpg-24bit-icc-adobe-rgb.jpg")
	require.NoError(t, err)

	require.True(t, image.HasIPTC())
	require.True(t, image.HasICCProfile())

	err = image.TransformICCProfile(SRGBIEC6196621ICCProfilePath)
	require.NoError(t, err)

	assert.True(t, image.HasIPTC())
	assert.True(t, image.HasICCProfile())
}

func TestImageRef_TransformICCProfileWithFallback(t *testing.T) {
	require.NoError(t, Startup(nil))

	t.Run("source with ICC", func(t *testing.T) {
		image, err := NewImageFromFile(resources + "jpg-24bit-icc-adobe-rgb.jpg")
		require.NoError(t, err)

		require.True(t, image.HasIPTC())
		require.True(t, image.HasICCProfile())

		err = image.TransformICCProfileWithFallback(SRGBIEC6196621ICCProfilePath, SRGBV2MicroICCProfilePath)
		require.NoError(t, err)

		assert.True(t, image.HasIPTC())
		assert.True(t, image.HasICCProfile())
	})

	t.Run("source without ICC", func(t *testing.T) {
		image, err := NewImageFromFile(resources + "jpg-24bit.jpg")
		require.NoError(t, err)

		require.False(t, image.HasICCProfile())

		err = image.TransformICCProfileWithFallback(SRGBIEC6196621ICCProfilePath, SRGBV2MicroICCProfilePath)
		require.NoError(t, err)

		assert.True(t, image.HasICCProfile())
	})
}

func TestImageRef_Close(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	assert.NoError(t, err)

	image.Close()
	assert.Nil(t, image.image)

	PrintObjectReport("Final")
}

func TestImageRef_Close__AlreadyClosed(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	assert.NoError(t, err)

	go image.Close()
	go image.Close()
	go image.Close()
	go image.Close()
	defer image.Close()
	image.Close()

	assert.Nil(t, image.image)
	runtime.GC()
}

func TestImageRef_SetKill__SetBeforeExportStopsEvaluation(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer image.Close()

	image.SetKill(true)

	_, _, err = image.ExportWebp(nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "killed")
}

func TestImageRef_SetKill__ClearsFlag(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer image.Close()

	image.SetKill(true)
	image.SetKill(false)

	_, _, err = image.ExportWebp(nil)
	require.NoError(t, err)
}

func TestImageRef_SetKill__ClosedImageIsNoOp(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	image.Close()

	require.NotPanics(t, func() {
		image.SetKill(true)
	})
}

func TestImageRef_NotImage(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "txt.txt")
	require.Error(t, err)
	require.Nil(t, image)
}

func TestImageRef_Label(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)

	lp := &LabelParams{Text: "Text label"}

	err = image.Label(lp)
	require.NoError(t, err)
}

// hasPoint reports whether any pixel of the image has the wanted value.
func hasPoint(t *testing.T, img *ImageRef, want []float64) bool {
	for y := 0; y < img.Height(); y++ {
		for x := 0; x < img.Width(); x++ {
			point, err := img.GetPoint(x, y)
			require.NoError(t, err)
			if assert.ObjectsAreEqual(want, point) {
				return true
			}
		}
	}
	return false
}

// A half transparent label on a transparent image keeps its color, and the
// pixels around it stay as they were.
func TestImageRef_Label_Transparent(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := Black(64, 64)
	require.NoError(t, err)
	defer img.Close()
	require.NoError(t, img.ToColorSpace(InterpretationSRGB))
	require.NoError(t, img.AddAlpha())
	require.NoError(t, img.Linear([]float64{1, 1, 1, 0}, []float64{10, 20, 30, 0}))
	require.NoError(t, img.Cast(BandFormatUchar))

	require.NoError(t, img.Label(&LabelParams{
		Text:    "H",
		Font:    DefaultFont,
		Width:   ValueOf(48),
		Height:  ValueOf(48),
		Opacity: 0.6,
		Color:   Color{R: 255, G: 128, B: 0},
	}))
	assert.True(t, hasPoint(t, img, []float64{255, 128, 0, 153}), "no pixel has the label color")

	point, err := img.GetPoint(63, 63)
	require.NoError(t, err)
	assert.Equal(t, []float64{10, 20, 30, 0}, point)
}

func TestImageRef_Composite(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	imageOverlay, err := NewImageFromFile(resources + "png-8bit+alpha.png")
	require.NoError(t, err)

	err = image.Composite(imageOverlay, BlendModeXOR, 10, 20)
	require.NoError(t, err)
}

func TestImageRef_Insert(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	imageOverlay, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.Insert(imageOverlay, 100, 200, false, nil)
	require.NoError(t, err)
}

func TestImageRef_Join(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	joinImage, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)
	width := image.Width() + joinImage.Width()
	height := joinImage.Height() // join appears to use the second image's height

	err = image.Join(joinImage, DirectionHorizontal)
	require.NoError(t, err)

	assert.True(t, width == image.Width(), "Join image width is incorrect: %d != %d", width, image.Width())
	assert.True(t, height == image.Height(), "Join image height is incorrect: %d != %d", height, image.Height())
}

// TestImageRef_Join_InputsRetained guards the ownership contract for
// Join: the input images are borrowed, not consumed. Join must not
// unref them, so each input ImageRef must remain fully usable and
// independently closable afterwards. Previously vipsJoin unref'd both
// inputs, dropping references it never owned and leaving the inputs one
// ref short — an intermittent use-after-free once the input ImageRefs
// were later closed or finalized.
func TestImageRef_Join_InputsRetained(t *testing.T) {
	require.NoError(t, Startup(nil))

	before := OpenImageRefs()

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	joinImage, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)

	require.NoError(t, image.Join(joinImage, DirectionHorizontal))

	// The borrowed input must still be a live, usable image.
	pt, err := joinImage.GetPoint(0, 0)
	require.NoError(t, err)
	assert.NotEmpty(t, pt)
	_, _, err = joinImage.ExportNative()
	require.NoError(t, err)

	// And it must be independently closable without a double free.
	joinImage.Close()
	image.Close()

	assert.Equal(t, before, OpenImageRefs(), "Join must not leak or over-release ImageRefs")
}

// https://github.com/davidbyttow/govips/issues/534
func TestImageRef_EmbedBackgroundRGBA_GreyAlpha(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer image.Close()

	require.NoError(t, image.ToColorSpace(InterpretationBW))
	require.NoError(t, image.BandJoinConst([]float64{255}))
	require.Equal(t, 2, image.Bands())

	err = image.EmbedBackgroundRGBA(50, 50, 200, 200, &ColorRGBA{R: 165, A: 255})
	require.NoError(t, err)

	point, err := image.GetPoint(0, 0)
	require.NoError(t, err)
	assert.Equal(t, []float64{165, 255}, point)
}

func TestImageRef_EmbedBackground_Grey(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer image.Close()

	require.NoError(t, image.ToColorSpace(InterpretationBW))
	require.Equal(t, 1, image.Bands())

	err = image.EmbedBackground(50, 50, 200, 200, &Color{R: 165})
	require.NoError(t, err)

	point, err := image.GetPoint(0, 0)
	require.NoError(t, err)
	assert.Equal(t, []float64{165}, point)
}

func TestImageRef_DrawRect_GreyAlpha(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer image.Close()

	require.NoError(t, image.ToColorSpace(InterpretationBW))
	require.NoError(t, image.BandJoinConst([]float64{255}))

	err = image.DrawRect(ColorRGBA{R: 128, A: 255}, 10, 10, 20, 20, true)
	require.NoError(t, err)

	point, err := image.GetPoint(15, 15)
	require.NoError(t, err)
	assert.Equal(t, []float64{128, 255}, point)
}

// The 8-bit background colour has to match the band count and the bit depth of
// the image, whatever kind of image was loaded.
func TestImageRef_BackgroundColor(t *testing.T) {
	require.NoError(t, Startup(nil))

	for _, tt := range []struct {
		name  string
		space Interpretation
		alpha bool
		want  []float64 // R: 255, G: 128, B: 0, A: 255
	}{
		{"grey", InterpretationBW, false, []float64{255}},
		{"grey alpha", InterpretationBW, true, []float64{255, 255}},
		{"rgb", InterpretationSRGB, false, []float64{255, 128, 0}},
		{"rgb alpha", InterpretationSRGB, true, []float64{255, 128, 0, 255}},
		{"grey 16 bit", InterpretationGrey16, false, []float64{65535}},
		{"grey alpha 16 bit", InterpretationGrey16, true, []float64{65535, 65535}},
		{"rgb 16 bit", InterpretationRGB16, false, []float64{65535, 32896, 0}},
		{"rgb alpha 16 bit", InterpretationRGB16, true, []float64{65535, 32896, 0, 65535}},
	} {
		// newImage returns a black 4x4 image.
		newImage := func(t *testing.T) *ImageRef {
			img, err := Black(4, 4)
			require.NoError(t, err)
			t.Cleanup(img.Close)
			require.NoError(t, img.ToColorSpace(InterpretationSRGB))
			require.NoError(t, img.ToColorSpace(tt.space))
			if tt.alpha {
				require.NoError(t, img.AddAlpha())
			}
			require.Equal(t, len(tt.want), img.Bands())
			return img
		}
		color := &ColorRGBA{R: 255, G: 128, B: 0, A: 255}

		t.Run("EmbedBackgroundRGBA "+tt.name, func(t *testing.T) {
			img := newImage(t)
			require.NoError(t, img.EmbedBackgroundRGBA(2, 2, 8, 8, color))
			point, err := img.GetPoint(0, 0)
			require.NoError(t, err)
			assert.Equal(t, tt.want, point)
		})

		t.Run("Insert "+tt.name, func(t *testing.T) {
			img := newImage(t)
			require.NoError(t, img.Insert(newImage(t), 6, 6, true, color))
			point, err := img.GetPoint(9, 0)
			require.NoError(t, err)
			assert.Equal(t, tt.want, point)
		})

		t.Run("Label "+tt.name, func(t *testing.T) {
			img := newImage(t)
			require.NoError(t, img.Embed(0, 0, 64, 64, ExtendBlack))
			require.NoError(t, img.Label(&LabelParams{
				Text:    "H",
				Font:    DefaultFont,
				Width:   ValueOf(48),
				Height:  ValueOf(48),
				Opacity: 1,
				Color:   Color{R: 255, G: 128, B: 0},
			}))
			assert.Equal(t, len(tt.want), img.Bands())
			assert.True(t, hasPoint(t, img, tt.want), "no pixel has the label color")
		})

		if !tt.alpha {
			continue
		}

		t.Run("Flatten "+tt.name, func(t *testing.T) {
			img := newImage(t)
			require.NoError(t, img.Embed(2, 2, 8, 8, ExtendBlack))
			require.NoError(t, img.Flatten(&Color{R: 255, G: 128, B: 0}))
			point, err := img.GetPoint(0, 0)
			require.NoError(t, err)
			assert.Equal(t, tt.want[:len(tt.want)-1], point)
		})
	}
}

// Insert takes the band count and the bit depth of the canvas from both images.
func TestImageRef_Insert_BackgroundColor_MixedDepth(t *testing.T) {
	require.NoError(t, Startup(nil))

	// newImage returns a black 1x1 image.
	newImage := func(t *testing.T, space Interpretation, alpha bool) *ImageRef {
		img, err := Black(1, 1)
		require.NoError(t, err)
		t.Cleanup(img.Close)
		require.NoError(t, img.ToColorSpace(InterpretationSRGB))
		require.NoError(t, img.ToColorSpace(space))
		if alpha {
			require.NoError(t, img.AddAlpha())
		}
		return img
	}
	grey := func(t *testing.T) *ImageRef { return newImage(t, InterpretationBW, false) }
	rgba16 := func(t *testing.T) *ImageRef { return newImage(t, InterpretationRGB16, true) }

	for _, tt := range []struct {
		name      string
		base, sub func(t *testing.T) *ImageRef
	}{
		{"rgb alpha 16 bit into grey", grey, rgba16},
		{"grey into rgb alpha 16 bit", rgba16, grey},
	} {
		t.Run(tt.name, func(t *testing.T) {
			img := tt.base(t)
			require.NoError(t, img.Insert(tt.sub(t), 2, 0, true, &ColorRGBA{R: 128, G: 64, B: 32, A: 255}))
			point, err := img.GetPoint(1, 0)
			require.NoError(t, err)
			assert.Equal(t, []float64{32896, 16448, 8224, 65535}, point)
		})
	}
}

// A failed DrawRect must leave the ImageRef owning its image. The error path
// used to unref the input, so the later Close was a double-unref (#547).
func TestImageRef_DrawRect_ErrorKeepsImage(t *testing.T) {
	require.NoError(t, Startup(nil))

	// Noise compresses badly, so cutting the file short leaves most scanlines
	// missing. Loading is lazy: the failure only surfaces when draw_rect
	// decodes the whole image to draw in place.
	const w, h = 1024, 768
	rng := rand.New(rand.NewSource(1))
	src := image.NewRGBA(image.Rect(0, 0, w, h))
	rng.Read(src.Pix)
	var buf bytes.Buffer
	require.NoError(t, stdjpeg.Encode(&buf, src, &stdjpeg.Options{Quality: 95}))
	truncated := buf.Bytes()[:buf.Len()/8]

	params := NewImportParams()
	params.FailOnError.Set(true)
	img, err := LoadImageFromBuffer(truncated, params)
	require.NoError(t, err)
	defer img.Close()

	// A lazy copy holds its own ref on img's VipsImage, so a stray unref drops
	// the count without freeing anything and the read below stays safe.
	holder, err := img.Copy()
	require.NoError(t, err)
	defer holder.Close()

	before := vipsRefCount(img.image)
	err = img.DrawRect(ColorRGBA{R: 0, G: 194, B: 241, A: 255}, 0, 0, w, 40, true)
	require.Error(t, err)
	assert.Equal(t, before, vipsRefCount(img.image))
}

func TestImageRef_SetBlob_RoundTrip(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer img.Close()

	payload := bytes.Repeat([]byte{0xAA, 0x55}, 2048)
	img.SetBlob("govips-test-blob", payload)
	assert.Equal(t, payload, img.GetBlob("govips-test-blob"))

	// Empty input is a no-op, not a panic.
	img.SetBlob("govips-test-empty", nil)
	assert.Empty(t, img.GetBlob("govips-test-empty"))
}

func TestImageRef_ArrayJoin(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	joinImage1, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)

	joinImage2, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)

	joinImage3, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)

	joinImage4, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)

	images := []*ImageRef{image, joinImage1, joinImage2, joinImage3, joinImage4}
	width := image.Width() * 2 // arrayjoin appears to size based on the image's width and height
	height := image.Height() * 3

	err = image.ArrayJoin(images, 2)
	require.NoError(t, err)

	assert.True(t, width == image.Width(), "ArrayJoin image width is incorrect: %d != %d", width, image.Width())
	assert.True(t, height == image.Height(), "ArrayJoin image height is incorrect: %d != %d", height, image.Height())
}

func TestImageRef_Mapim(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	index, err := NewImageFromFile(resources + "png-8bit+alpha.png")
	require.NoError(t, err)

	_ = index.ExtractBand(0, 2)
	require.NoError(t, err)

	err = image.Mapim(index)
	require.NoError(t, err)
}

func TestImageRef_Mapim__Error(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	index, err := NewImageFromFile(resources + "png-8bit+alpha.png")
	require.NoError(t, err)

	err = image.Mapim(index)
	assert.Error(t, err)
}

func TestImageRef_Maplut(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	lut, err := XYZ(1, 1)
	require.NoError(t, err)

	_ = image.ExtractBand(0, 2)
	require.NoError(t, err)

	err = image.Maplut(lut)
	require.NoError(t, err)
}

func TestImageRef_Maplut_Error(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	lut, err := XYZ(1, 1)
	require.NoError(t, err)

	err = image.Maplut(lut)
	assert.Error(t, err)
}

func TestImageRef_CompositeMulti(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	sources := []string{"png-8bit+alpha.png", "png-24bit+alpha.png"}
	images := make([]*ImageComposite, len(sources))
	for i, uri := range sources {
		image, err := NewImageFromFile(resources + uri)
		require.NoError(t, err)

		// add offset test
		images[i] = &ImageComposite{image, BlendModeOver, (i + 1) * 20, (i + 2) * 20}
	}

	err = image.CompositeMulti(images)
	require.NoError(t, err)

	_, _, err = image.ExportNative()
	require.NoError(t, err)
}

func TestImageRef_Recomb(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	matrix := [][]float64{
		{0.3588, 0.7044, 0.1368},
		{0.2990, 0.5870, 0.1140},
		{0.2392, 0.4696, 0.0912},
	}

	err = image.Recomb(matrix)
	require.NoError(t, err)
}

func TestImageRef_Recomb_Error(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	matrix := [][]float64{
		{0.3588, 0.7044, 0.1368, 0},
		{0.2990, 0.5870, 0.1140, 0},
		{0.2392, 0.4696, 0.0912, 0},
	}

	err = image.Recomb(matrix)
	require.Error(t, err)
}

func TestCopy(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	imageCopy, err := image.Copy()
	require.NoError(t, err)

	assert.Equal(t, image.buf, imageCopy.buf)
}

func BenchmarkExportImage(b *testing.B) {
	require.NoError(b, Startup(nil))

	fileBuf, err := os.ReadFile(resources + "heic-24bit.heic")
	require.NoError(b, err)

	img, err := NewImageFromBuffer(fileBuf)
	require.NoError(b, err)

	b.SetParallelism(100)
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		_, _, err = img.ExportJpeg(nil)
		require.NoError(b, err)
	}
	b.ReportAllocs()
}

func BenchmarkOpenBMPImage(b *testing.B) {
	require.NoError(b, Startup(nil))

	fileBuf, err := os.ReadFile(resources + "large.bmp")
	require.NoError(b, err)

	b.SetParallelism(100)
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		_, err := NewImageFromBuffer(fileBuf)
		require.NoError(b, err)
	}
	b.ReportAllocs()
}

func TestMemstats(t *testing.T) {
	var stats MemoryStats
	ReadVipsMemStats(&stats)
	assert.NotNil(t, stats)
	assert.NotNil(t, stats.Allocs)
	assert.NotNil(t, stats.Files)
	assert.NotNil(t, stats.Mem)
	assert.NotNil(t, stats.MemHigh)
	govipsLog("govips", LogLevelInfo, fmt.Sprintf("MemoryStats: allocs: %d, files: %d, mem: %d, memhigh: %d", stats.Allocs, stats.Files, stats.Mem, stats.MemHigh))
}

func TestBands(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	bands := image.Bands()
	assert.Equal(t, bands, 3)
}

func TestCoding(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	coding := image.Coding()
	assert.Equal(t, coding, CodingNone)
}

func TestGetRotation(t *testing.T) {
	require.NoError(t, Startup(nil))

	rotation, flipped := GetRotationAngleFromExif(6)
	assert.Equal(t, rotation, Angle270)
	assert.Equal(t, flipped, false)

	rotation, flipped = GetRotationAngleFromExif(2)
	assert.Equal(t, rotation, Angle0)
	assert.Equal(t, flipped, true)

	rotation, flipped = GetRotationAngleFromExif(9)
	assert.Equal(t, rotation, Angle0)
	assert.Equal(t, flipped, false)

	rotation, flipped = GetRotationAngleFromExif(4)
	assert.Equal(t, rotation, Angle180)
	assert.Equal(t, flipped, true)

	rotation, flipped = GetRotationAngleFromExif(8)
	assert.Equal(t, rotation, Angle90)
	assert.Equal(t, flipped, false)
}

func TestResOffset(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	x := image.ResX()
	y := image.ResY()
	offsetX := image.OffsetX()
	offsetY := image.OffsetY()

	assert.Equal(t, x, float64(2.835))
	assert.Equal(t, y, float64(2.835))
	assert.Equal(t, offsetX, 0)
	assert.Equal(t, offsetY, 0)
}

func TestToBytes(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	buf1, err := image.ToBytes()
	assert.NoError(t, err)
	assert.Equal(t, 6220800, len(buf1))
}

func TestBandJoin(t *testing.T) {
	require.NoError(t, Startup(nil))

	image1, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	image2, err := NewImageFromFile(resources + "png-8bit.png")
	require.NoError(t, err)

	err = image1.BandJoin(image2)
	require.NoError(t, err)
}

func TestExtractBandToImage(t *testing.T) {
	require.NoError(t, Startup(nil))
	image1, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	v, err := image1.ExtractBandToImage(0, 2)
	require.NoError(t, err)
	require.Equal(t, v.Bands(), 2)

	_, err = v.ExtractBandToImage(0, 3)
	require.Error(t, err)
}

func TestBandSplit(t *testing.T) {
	require.NoError(t, Startup(nil))

	image1, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	bands, err := image1.BandSplit()
	require.NoError(t, err)

	require.Len(t, bands, 3)

	image2, err := NewImageFromFile(resources + "with_alpha.png")
	require.NoError(t, err)

	bands2, err := image2.BandSplit()
	require.NoError(t, err)

	require.Len(t, bands2, 4)
}

func TestIsColorSpaceSupport(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	supported := image.IsColorSpaceSupported()
	assert.True(t, supported)

	err = image.ToColorSpace(InterpretationError)
	assert.Error(t, err)
}

func TestPages_webp(t *testing.T) {
	require.NoError(t, Startup(nil))
	image, err := NewImageFromFile(resources + "webp-animated.webp")
	require.NoError(t, err)

	pages := image.Pages()
	assert.Equal(t, 8, pages)
}

func TestImageRef_Divide__Error(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.ExtractBand(0, 2)
	require.NoError(t, err)

	denominator, err := NewImageFromFile(resources + "heic-24bit.heic")
	require.NoError(t, err)

	err = image.Divide(denominator)
	assert.Error(t, err)
}

func TestXYZ(t *testing.T) {
	require.NoError(t, Startup(nil))

	_, err := XYZ(100, 100)
	require.NoError(t, err)
}

func TestIdentity(t *testing.T) {
	require.NoError(t, Startup(nil))

	_, err := Identity(false)
	require.NoError(t, err)
	_, err = Identity(true)
	require.NoError(t, err)
}

func TestDeprecatedExportParams(t *testing.T) {
	require.NoError(t, Startup(nil))

	defaultExportParams := NewDefaultExportParams()
	assert.Equal(t, ImageTypeUnknown, defaultExportParams.Format)

	pngExportParams := NewPngExportParams()
	assert.Equal(t, 6, pngExportParams.Compression)
}

func TestNewImageFromReaderFail(t *testing.T) {
	r := strings.NewReader("")
	buf, err := NewImageFromReader(r)

	assert.Nil(t, buf)
	assert.Error(t, err)
}

func TestNewImageFromFileFail(t *testing.T) {
	buf, err := NewImageFromFile("/tmp/nonexistent-fasljdfalkjfadlafjladsfkjadfsljafdslk")

	assert.Nil(t, buf)
	assert.Error(t, err)
}

func TestImageRef_Cast(t *testing.T) {
	image, err := NewImageFromFile(resources + "png-24bit.png")
	assert.NoError(t, err)
	err = image.Cast(BandFormatUchar)
	assert.NoError(t, err)
	err = image.Cast(math.MaxInt8)
	assert.Error(t, err)
}

func TestImageRef_Average(t *testing.T) {
	image, err := NewImageFromFile(resources + "png-24bit.png")
	assert.NoError(t, err)
	average, err := image.Average()
	assert.NoError(t, err)
	assert.NotEqual(t, 0, average)
}

func TestImageRef_FindTrim_White(t *testing.T) {
	image, err := NewImageFromFile(resources + "find_trim.png")
	assert.NoError(t, err)
	defer image.Close()
	left, top, width, height, err := image.FindTrim(0, &Color{R: 255, G: 255, B: 255})
	assert.NoError(t, err)

	assert.Equal(t, 0, left)
	assert.Equal(t, 0, top)
	assert.Equal(t, 432, width)
	assert.Equal(t, 320, height)
}

func TestImageRef_FindTrim_Gray(t *testing.T) {
	image, err := NewImageFromFile(resources + "find_trim.png")
	assert.NoError(t, err)
	defer image.Close()
	left, top, width, height, err := image.FindTrim(0, &Color{R: 238, G: 238, B: 238})
	assert.NoError(t, err)

	assert.Equal(t, 32, left)
	assert.Equal(t, 0, top)
	assert.Equal(t, 480, width)
	assert.Equal(t, 320, height)
}

func TestImageRef_FindTrim_Threshold(t *testing.T) {
	image, err := NewImageFromFile(resources + "find_trim.png")
	assert.NoError(t, err)
	defer image.Close()
	left, top, width, height, err := image.FindTrim(17, &Color{R: 255, G: 255, B: 255})
	assert.NoError(t, err)

	assert.Equal(t, 80, left)
	assert.Equal(t, 32, top)
	assert.Equal(t, 352, width)
	assert.Equal(t, 256, height)
}

func TestImageRef_Height(t *testing.T) {
	image, err := NewImageFromFile(resources + "gif-animated-2.gif")
	assert.NoError(t, err)
	width := image.Height()
	assert.Equal(t, 90, width)
}

func TestImageRef_Linear_Fails(t *testing.T) {
	image, err := NewImageFromFile(resources + "png-24bit.png")
	assert.NoError(t, err)
	err = image.Linear([]float64{1, 2}, []float64{1, 2, 3})
	assert.Error(t, err)
}

func TestImageRef_AVIF(t *testing.T) {
	skipIfHeifSaveUnsupported(t)

	raw, err := os.ReadFile(resources + "avif-8bit.avif")
	require.NoError(t, err)

	img, err := NewImageFromBuffer(raw)
	require.NoError(t, err)
	require.NotNil(t, img)

	_, metadata, err := img.ExportNative()
	assert.NoError(t, err)
	assert.Equal(t, ImageTypeAVIF, metadata.Format)
}

func TestImageRef_JP2K(t *testing.T) {
	if MajorVersion == 8 && MinorVersion < 11 {
		t.Skip("JPEG2000 is only supported in vips 8.11+")
	}
	require.NoError(t, Startup(nil))

	raw, err := os.ReadFile(resources + "jp2k-orientation-6.jp2")
	require.NoError(t, err)

	img, err := NewImageFromBuffer(raw)
	require.NoError(t, err)
	require.NotNil(t, img)

	_, metadata, err := img.ExportJp2k(nil)
	assert.NoError(t, err)
	assert.Equal(t, ImageTypeJP2K, metadata.Format)
	assert.Equal(t, 1, metadata.Pages)
}

func TestImageRef_CorruptedJPEG(t *testing.T) {
	// TODO: revisit - libvips 8.15.1 tolerates this corruption and exports
	// successfully, so the expected error is not returned on all versions.
	t.Skip("corruption detection behavior differs across libvips versions")
	require.NoError(t, Startup(nil))

	raw, err := os.ReadFile(resources + "jpg-corruption.jpg")
	require.NoError(t, err)

	img, err := NewImageFromBuffer(raw)
	require.NoError(t, err)
	require.NotNil(t, img)

	_, _, err = img.ExportJpeg(nil)
	assert.Error(t, err, "VipsJpeg: Corrupt JPEG data: bad Huffman code")
}

func TestImageRef_Stats(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	bands := image.Bands()

	err = image.Stats()
	require.NoError(t, err)

	// May need updating if `vips_stats` adds more columns
	require.Equal(t, 10, image.Width())
	require.Equal(t, bands+1, image.Height())
}

func TestImageRef_HistogramFind(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.HistogramFind()
	require.NoError(t, err)
	require.Equal(t, 256, image.Width())
	require.Equal(t, 1, image.Height())
}

func TestImageRef_HistogramNormalize(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.HistogramFind()
	require.NoError(t, err)

	err = image.HistogramNormalise()
	require.NoError(t, err)
}

func TestImageRef_HistogramCumulative(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.HistogramFind()
	require.NoError(t, err)

	err = image.HistogramCumulative()
	require.NoError(t, err)
}

func TestImageRef_HistogramEntropy(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.HistogramFind()
	require.NoError(t, err)

	e, err := image.HistogramEntropy()
	require.NoError(t, err)
	require.True(t, e > 0)
}

func TestImageRef_SetPages(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "gif-animated.gif")
	require.NoError(t, err)
	require.Equal(t, 8, image.Pages())

	err = image.SetPages(3)
	require.NoError(t, err)
	require.Equal(t, 3, image.Pages())
}

func TestImageRef_SetGamma(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.Gamma(1.0 / 2.4)
	require.NoError(t, err)
}

func Test_NewImageFromFile(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "PDF-2.0-with-offset-start.pdf")
	require.NoError(t, err)

	assert.Equal(t, ImageTypePDF, image.originalFormat)
	assert.Equal(t, ImageTypePDF, image.format)
	assert.Equal(t, 1, image.Pages())
}

func TestImageRef_ArithmeticOperation(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	image2, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	orgWidth := image.Width()
	orgHeight := image.Height()

	_, _, _, err = image.Min()
	require.NoError(t, err)

	err = image2.Abs()
	require.NoError(t, err)

	err = image.Subtract(image2)
	require.NoError(t, err)

	colImage, rowImage, err := image.Project()
	require.NoError(t, err)

	require.Equal(t, orgWidth, colImage.Width())
	require.Equal(t, 1, colImage.Height())
	require.Equal(t, 1, rowImage.Width())
	require.Equal(t, orgHeight, rowImage.Height())
}

func TestImageRef_Background(t *testing.T) {
	require.NoError(t, Startup(nil))
	image, err := NewImageFromFile(resources + "gif-animated.gif")
	require.NoError(t, err)

	background, err := image.Background()
	require.NoError(t, err)

	require.Equal(t, 3, len(background))
}

func Test_MakeTextImage(t *testing.T) {
	require.NoError(t, Startup(nil))

	textImage, err := Text(&TextParams{
		Text:      "Test",
		Font:      "Helvetica",
		Width:     10,
		Height:    10,
		Alignment: AlignLow,
		DPI:       72,
		Wrap:      TextWrapWord,
	})
	require.NoError(t, err)
	require.NotNil(t, textImage)

	// pango Image
	pangoText := "<span font_desc='Helvetica' font_size='13pt' foreground='black'>Test</span>"
	pangoTextImage, err := Text(&TextParams{
		Text:      pangoText,
		Width:     10,
		Height:    0,
		Alignment: AlignLow,
		DPI:       72,
		RGBA:      true,
		Justify:   false,
		Spacing:   0,
		Wrap:      TextWrapWord,
	})
	require.NoError(t, err)
	require.NotNil(t, pangoTextImage)
}

func Test_LoadImageWithAccessMode(t *testing.T) {
	require.NoError(t, Startup(nil))

	param := NewImportParams()
	param.Access.Set(AccessSequential)
	jpegImg, err := LoadImageFromFile(resources+"jpg-24bit.jpg", param)
	require.NoError(t, err)
	assert.NotNil(t, jpegImg)

	pngImg, err := LoadImageFromFile(resources+"png-24bit.png", param)
	require.NoError(t, err)
	assert.NotNil(t, pngImg)

	webpImg, err := LoadImageFromFile(resources+"webp+alpha.webp", param)
	require.NoError(t, err)
	assert.NotNil(t, webpImg)

	gifImg, err := LoadImageFromFile(resources+"gif-animated.gif", param)
	require.NoError(t, err)
	assert.NotNil(t, gifImg)
}

func Test_SaveImageWithMagick(t *testing.T) {
	require.NoError(t, Startup(nil))

	// GIF Save With Magick
	param := NewImportParams()
	gifImage, err := LoadImageFromFile(resources+"gif-animated.gif", param)
	require.NoError(t, err)
	require.NotNil(t, gifImage)

	exportParam := NewMagickExportParams()
	exportParam.Format = "GIF"
	exportParam.BitDepth = 8

	gifBuf, _, err := gifImage.ExportMagick(exportParam)
	require.NoError(t, err)
	require.NotNil(t, gifBuf)
	require.True(t, isGIF(gifBuf))

	// BMP Save With Magick
	param = NewImportParams()
	bmpImage, err := LoadImageFromFile(resources+"koala.bmp", param)
	require.NoError(t, err)
	require.NotNil(t, bmpImage)

	exportParam = NewMagickExportParams()
	exportParam.Format = "BMP"

	bmpBuf, _, err := bmpImage.ExportMagick(exportParam)
	require.NoError(t, err)
	require.NotNil(t, bmpBuf)
	require.True(t, isBMP(bmpBuf))
}

func TestBandJoinConst_EmptyConstants(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.BandJoinConst([]float64{})
	assert.Error(t, err)
}

func TestCompositeMulti_EmptyInputs(t *testing.T) {
	require.NoError(t, Startup(nil))

	image, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)

	err = image.CompositeMulti([]*ImageComposite{})
	assert.Error(t, err)
}

// TODO unit tests to cover:
// NewImageFromReader failing test
// NewImageFromFile failing test
// Copy failing test
// SetOrientation failing test
// RemoveOrientation failing test
// ExportBuffer failing test
// Exporting a TIFF image
// Providing Linear() with different length a and b slices
// RemoveICCProfile failing test
// RemoveMetadata failing test

func TestImageRef_ToGoImage(t *testing.T) {
	require.NoError(t, Startup(nil))

	ref, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)
	defer ref.Close()

	goImg, err := ref.ToGoImage()
	require.NoError(t, err)

	nrgba, ok := goImg.(*image.NRGBA)
	require.True(t, ok, "expected *image.NRGBA")

	assert.Equal(t, ref.Width(), nrgba.Bounds().Dx())
	assert.Equal(t, ref.Height(), nrgba.Bounds().Dy())
}

func TestImageRef_ToGoImage_Grayscale(t *testing.T) {
	require.NoError(t, Startup(nil))

	ref, err := NewImageFromFile(resources + "jpg-8bit-grey-icc-dot-gain.jpg")
	require.NoError(t, err)
	defer ref.Close()

	goImg, err := ref.ToGoImage()
	require.NoError(t, err)

	gray, ok := goImg.(*image.Gray)
	require.True(t, ok, "expected *image.Gray")

	assert.Equal(t, ref.Width(), gray.Bounds().Dx())
	assert.Equal(t, ref.Height(), gray.Bounds().Dy())
}

func TestImageRef_ToGoImage_Alpha(t *testing.T) {
	require.NoError(t, Startup(nil))

	ref, err := NewImageFromFile(resources + "png-8bit+alpha.png")
	require.NoError(t, err)
	defer ref.Close()

	goImg, err := ref.ToGoImage()
	require.NoError(t, err)

	nrgba, ok := goImg.(*image.NRGBA)
	require.True(t, ok, "expected *image.NRGBA")

	assert.Equal(t, ref.Width(), nrgba.Bounds().Dx())
	assert.Equal(t, ref.Height(), nrgba.Bounds().Dy())
}

func TestNewImageFromGoImage(t *testing.T) {
	require.NoError(t, Startup(nil))

	// Create a 100x50 red image in Go
	goImg := image.NewNRGBA(image.Rect(0, 0, 100, 50))
	for y := 0; y < 50; y++ {
		for x := 0; x < 100; x++ {
			goImg.SetNRGBA(x, y, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}

	ref, err := NewImageFromGoImage(goImg)
	require.NoError(t, err)
	defer ref.Close()

	assert.Equal(t, 100, ref.Width())
	assert.Equal(t, 50, ref.Height())
	assert.Equal(t, 4, ref.Bands())
	assert.Equal(t, InterpretationSRGB, ref.Interpretation())

	pixel, err := ref.GetPoint(0, 0)
	require.NoError(t, err)
	assert.Equal(t, []float64{255, 0, 0, 255}, pixel)
}

// TestGetPoint_RepeatedCalls verifies that GetPoint returns a Go-owned slice
// whose data remains valid across multiple calls. Previously, vipsGetPoint
// returned a slice backed by C memory and deferred a g_free on a nil pointer
// (captured before the C call), leaking the allocation.
func TestGetPoint_RepeatedCalls(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer img.Close()

	// Call GetPoint multiple times and retain results.
	// If the returned slice were backed by C memory, earlier results could
	// be corrupted by later calls.
	var results [][]float64
	for i := 0; i < 10; i++ {
		p, err := img.GetPoint(10, 10)
		require.NoError(t, err)
		results = append(results, p)
	}

	// All results should be identical and independently owned.
	for i, p := range results {
		assert.Equal(t, 3, len(p), "iteration %d", i)
		assert.Equal(t, 255.0, p[0], "iteration %d", i)
		assert.Equal(t, 255.0, p[1], "iteration %d", i)
		assert.Equal(t, 255.0, p[2], "iteration %d", i)
	}
}

// TestGetAsString_RoundTrip verifies that GetAsString correctly returns
// string metadata. Previously, vipsImageGetAsString deferred freeCString
// on a nil pointer (captured before the C call), leaking the allocated string.
func TestGetAsString_RoundTrip(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)
	defer img.Close()

	img.SetString("test-field", "hello-world")

	// GetAsString returns a formatted version of the field value.
	result := img.GetAsString("test-field")
	assert.Contains(t, result, "hello-world")
}

func TestNewImageFromGoImage_RoundTrip(t *testing.T) {
	require.NoError(t, Startup(nil))

	// Load an image via govips
	original, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)
	defer original.Close()

	origWidth := original.Width()
	origHeight := original.Height()

	// Convert to Go image
	goImg, err := original.ToGoImage()
	require.NoError(t, err)

	// Convert back to govips
	roundTrip, err := NewImageFromGoImage(goImg)
	require.NoError(t, err)
	defer roundTrip.Close()

	assert.Equal(t, origWidth, roundTrip.Width())
	assert.Equal(t, origHeight, roundTrip.Height())
	assert.Equal(t, 4, roundTrip.Bands())
}

func TestNewImageFromGoImage_RGBA(t *testing.T) {
	require.NoError(t, Startup(nil))

	// Create an image.RGBA (premultiplied alpha)
	goImg := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			goImg.SetRGBA(x, y, color.RGBA{R: 128, G: 0, B: 0, A: 128})
		}
	}

	ref, err := NewImageFromGoImage(goImg)
	require.NoError(t, err)
	defer ref.Close()

	assert.Equal(t, 10, ref.Width())
	assert.Equal(t, 10, ref.Height())
	assert.Equal(t, 4, ref.Bands())
}

func TestNewImageFromMemory_RGB(t *testing.T) {
	require.NoError(t, Startup(nil))

	// 2x2 RGB: red, green, blue, white.
	pixels := []byte{
		255, 0, 0, 0, 255, 0,
		0, 0, 255, 255, 255, 255,
	}

	ref, err := NewImageFromMemory(pixels, 2, 2, 3, BandFormatUchar, InterpretationSRGB)
	require.NoError(t, err)
	defer ref.Close()

	assert.Equal(t, 2, ref.Width())
	assert.Equal(t, 2, ref.Height())
	assert.Equal(t, 3, ref.Bands())
	assert.Equal(t, BandFormatUchar, ref.BandFormat())
	assert.Equal(t, InterpretationSRGB, ref.Interpretation())

	tl, err := ref.GetPoint(0, 0)
	require.NoError(t, err)
	assert.Equal(t, []float64{255, 0, 0}, tl)

	br, err := ref.GetPoint(1, 1)
	require.NoError(t, err)
	assert.Equal(t, []float64{255, 255, 255}, br)
}

func TestNewImageFromMemory_Float(t *testing.T) {
	require.NoError(t, Startup(nil))

	// 1x1 single-band float image holding the value 0.5.
	pixels := make([]byte, 4)
	bits := math.Float32bits(0.5)
	pixels[0] = byte(bits)
	pixels[1] = byte(bits >> 8)
	pixels[2] = byte(bits >> 16)
	pixels[3] = byte(bits >> 24)

	ref, err := NewImageFromMemory(pixels, 1, 1, 1, BandFormatFloat, InterpretationBW)
	require.NoError(t, err)
	defer ref.Close()

	assert.Equal(t, 1, ref.Width())
	assert.Equal(t, 1, ref.Height())
	assert.Equal(t, 1, ref.Bands())
	assert.Equal(t, BandFormatFloat, ref.BandFormat())

	// GetPoint hardcodes its sample count to 3/4 based on alpha presence, so
	// only the first slot is meaningful for this 1-band image.
	p, err := ref.GetPoint(0, 0)
	require.NoError(t, err)
	require.NotEmpty(t, p)
	assert.InDelta(t, 0.5, p[0], 1e-6)
}

func TestNewImageFromMemory_BufferIsCopied(t *testing.T) {
	require.NoError(t, Startup(nil))

	pixels := []byte{255, 0, 0, 0, 255, 0, 0, 0, 255, 128, 128, 128}

	ref, err := NewImageFromMemory(pixels, 2, 2, 3, BandFormatUchar, InterpretationSRGB)
	require.NoError(t, err)
	defer ref.Close()

	// Mutating the caller-side buffer must not affect the vips image.
	for i := range pixels {
		pixels[i] = 0
	}

	tl, err := ref.GetPoint(0, 0)
	require.NoError(t, err)
	assert.Equal(t, []float64{255, 0, 0}, tl)
}

func TestNewImageFromMemory_InvalidArgs(t *testing.T) {
	require.NoError(t, Startup(nil))

	cases := []struct {
		name   string
		pixels []byte
		w, h, b int
		format BandFormat
	}{
		{"zero width", []byte{0}, 0, 1, 1, BandFormatUchar},
		{"zero height", []byte{0}, 1, 0, 1, BandFormatUchar},
		{"zero bands", []byte{0}, 1, 1, 0, BandFormatUchar},
		{"size mismatch", []byte{0, 0, 0}, 2, 2, 3, BandFormatUchar},
		{"unsupported format", make([]byte, 16), 1, 1, 1, BandFormatComplex},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ref, err := NewImageFromMemory(tc.pixels, tc.w, tc.h, tc.b, tc.format, InterpretationSRGB)
			require.Error(t, err)
			assert.Nil(t, ref)
		})
	}
}

func TestAutoRotate(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "jpg-orientation-6.jpg")
	require.NoError(t, err)
	defer img.Close()

	// Orientation 6 = 90° CW, stored as 4032x3024
	assert.Equal(t, 4032, img.Width())
	assert.Equal(t, 3024, img.Height())
	assert.Equal(t, 6, img.Orientation())

	err = img.AutoRotate()
	require.NoError(t, err)

	// After auto-rotate, dimensions should swap
	assert.Equal(t, 3024, img.Width())
	assert.Equal(t, 4032, img.Height())
}

func TestCopyChangingResolution(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)
	defer img.Close()

	origWidth := img.Width()
	origHeight := img.Height()
	origXres := img.GetDouble("xres")
	origYres := img.GetDouble("yres")

	newImg, err := img.CopyChangingResolution(300.0, 300.0)
	require.NoError(t, err)
	defer newImg.Close()

	// New image should have same pixel dimensions
	assert.Equal(t, origWidth, newImg.Width())
	assert.Equal(t, origHeight, newImg.Height())

	// Resolution should be updated
	assert.Equal(t, 300.0, newImg.GetDouble("xres"))
	assert.Equal(t, 300.0, newImg.GetDouble("yres"))

	// Original should be unchanged
	assert.Equal(t, origXres, img.GetDouble("xres"))
	assert.Equal(t, origYres, img.GetDouble("yres"))
}

func TestCopyChangingInterpretation(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)
	defer img.Close()

	assert.Equal(t, InterpretationSRGB, img.Interpretation())

	newImg, err := img.CopyChangingInterpretation(InterpretationBW)
	require.NoError(t, err)
	defer newImg.Close()

	assert.Equal(t, InterpretationBW, newImg.Interpretation())

	// Original should be unchanged
	assert.Equal(t, InterpretationSRGB, img.Interpretation())
}

func TestExport_AllFormats(t *testing.T) {
	require.NoError(t, Startup(nil))

	tests := []struct {
		name   string
		format ImageType
	}{
		{"JPEG", ImageTypeJPEG},
		{"PNG", ImageTypePNG},
		{"WEBP", ImageTypeWEBP},
		{"GIF", ImageTypeGIF},
		{"TIFF", ImageTypeTIFF},
		{"HEIF", ImageTypeHEIF},
		{"AVIF", ImageTypeAVIF},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !IsTypeSupported(tc.format) {
				t.Skipf("%s not supported", tc.name)
			}

			img, err := NewImageFromFile(resources + "png-24bit.png")
			require.NoError(t, err)
			defer img.Close()

			buf, meta, err := img.Export(&ExportParams{Format: tc.format})
			if err != nil && strings.Contains(err.Error(), "Unsupported compression") {
				t.Skipf("%s encode not supported in this libvips build", tc.name)
			}
			require.NoError(t, err)
			assert.NotEmpty(t, buf)
			assert.Equal(t, tc.format, meta.Format)
		})
	}

	// nil params delegates to ExportNative
	t.Run("nil_params", func(t *testing.T) {
		img, err := NewImageFromFile(resources + "png-24bit.png")
		require.NoError(t, err)
		defer img.Close()

		buf, meta, err := img.Export(nil)
		require.NoError(t, err)
		assert.NotEmpty(t, buf)
		assert.Equal(t, ImageTypePNG, meta.Format)
	})

	// Unsupported format returns error
	t.Run("unsupported_format", func(t *testing.T) {
		img, err := NewImageFromFile(resources + "png-24bit.png")
		require.NoError(t, err)
		defer img.Close()

		_, _, err = img.Export(&ExportParams{Format: ImageType(99)})
		assert.Error(t, err)
	})
}

func TestExportNative_FormatDispatch(t *testing.T) {
	require.NoError(t, Startup(nil))

	tests := []struct {
		name     string
		file     string
		expected ImageType
	}{
		{"JPEG", "jpg-24bit.jpg", ImageTypeJPEG},
		{"PNG", "png-24bit.png", ImageTypePNG},
		{"GIF", "gif-animated.gif", ImageTypeGIF},
		{"TIFF", "tif.tif", ImageTypeTIFF},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			img, err := NewImageFromFile(resources + tc.file)
			require.NoError(t, err)
			defer img.Close()

			buf, meta, err := img.ExportNative()
			require.NoError(t, err)
			assert.NotEmpty(t, buf)
			assert.Equal(t, tc.expected, meta.Format)
		})
	}
}

func TestToGoImage_GrayscaleAlpha(t *testing.T) {
	require.NoError(t, Startup(nil))

	// Create a grayscale+alpha image (2 bands) to hit the 2-band path
	img, err := NewImageFromFile(resources + "png-8bit+alpha.png")
	require.NoError(t, err)
	defer img.Close()

	err = img.ToColorSpace(InterpretationBW)
	require.NoError(t, err)

	// Should be 2 bands (gray + alpha)
	assert.Equal(t, 2, img.Bands())

	goImg, err := img.ToGoImage()
	require.NoError(t, err)

	nrgba, ok := goImg.(*image.NRGBA)
	require.True(t, ok, "expected *image.NRGBA for 2-band image")
	assert.Equal(t, img.Width(), nrgba.Bounds().Dx())
	assert.Equal(t, img.Height(), nrgba.Bounds().Dy())
}

func TestExportMagick_NilParams(t *testing.T) {
	require.NoError(t, Startup(nil))

	if !IsTypeSupported(ImageTypeMagick) {
		t.Skip("magick not supported")
	}

	img, err := NewImageFromFile(resources + "jpg-24bit.jpg")
	require.NoError(t, err)
	defer img.Close()

	// nil params defaults to JPG format
	buf, meta, err := img.ExportMagick(nil)
	require.NoError(t, err)
	assert.NotEmpty(t, buf)
	assert.Equal(t, ImageTypeMagick, meta.Format)
}

func TestExportMagick_ExplicitFormat(t *testing.T) {
	require.NoError(t, Startup(nil))

	if !IsTypeSupported(ImageTypeMagick) {
		t.Skip("magick not supported")
	}

	img, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer img.Close()

	buf, meta, err := img.ExportMagick(&MagickExportParams{
		Format: "PNG",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, buf)
	assert.Equal(t, ImageTypeMagick, meta.Format)
}

func TestRecomb_RGBA(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit+alpha.png")
	require.NoError(t, err)
	defer img.Close()

	// Should be 4 bands (RGBA)
	require.Equal(t, 4, img.Bands())

	// Sepia matrix (3x3) -- Recomb should expand to 4x4 for RGBA
	matrix := [][]float64{
		{0.3588, 0.7044, 0.1368},
		{0.2990, 0.5870, 0.1140},
		{0.2392, 0.4696, 0.0912},
	}

	err = img.Recomb(matrix)
	require.NoError(t, err)
	assert.True(t, img.HasAlpha())
}

func TestRotate_AllAngles(t *testing.T) {
	require.NoError(t, Startup(nil))

	tests := []struct {
		angle    Angle
		swapDims bool
	}{
		{Angle0, false},
		{Angle90, true},
		{Angle180, false},
		{Angle270, true},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("Angle%d", int(tc.angle)*90), func(t *testing.T) {
			img, err := NewImageFromFile(resources + "png-24bit.png")
			require.NoError(t, err)
			defer img.Close()

			origW := img.Width()
			origH := img.Height()

			err = img.Rotate(tc.angle)
			require.NoError(t, err)

			if tc.swapDims {
				assert.Equal(t, origH, img.Width())
				assert.Equal(t, origW, img.Height())
			} else {
				assert.Equal(t, origW, img.Width())
				assert.Equal(t, origH, img.Height())
			}
		})
	}
}

func TestRotate_Animated(t *testing.T) {
	require.NoError(t, Startup(nil))

	// Load all pages
	params := NewImportParams()
	params.NumPages.Set(-1)
	img, err := LoadImageFromFile(resources+"gif-animated.gif", params)
	require.NoError(t, err)
	defer img.Close()

	require.Greater(t, img.Pages(), 1)
	origW := img.Width()
	origPageH := img.PageHeight()

	err = img.Rotate(Angle90)
	require.NoError(t, err)

	// Width/height should swap per page
	assert.Equal(t, origPageH, img.Width())
	assert.Equal(t, origW, img.PageHeight())
}

// Transforms on a fully loaded animation must act on each frame and keep the
// frame order (#554). Each case maps an input pixel (page, x, y) to where the
// transform should put it; nil means only the geometry is checked.
func TestAnimated_TransformsKeepFrames(t *testing.T) {
	require.NoError(t, Startup(nil))

	const scale = 0.3
	cases := []struct {
		name   string
		apply  func(img *ImageRef) error
		pageW  func(w, h int) int
		pageH  func(w, h int) int
		mapPix func(w, h, x, y int) (int, int)
	}{
		{
			name:  "rotate 180",
			apply: func(img *ImageRef) error { return img.Rotate(Angle180) },
			pageW: func(w, h int) int { return w },
			pageH: func(w, h int) int { return h },
			mapPix: func(w, h, x, y int) (int, int) {
				return w - 1 - x, h - 1 - y
			},
		},
		{
			name:  "flip vertical",
			apply: func(img *ImageRef) error { return img.Flip(DirectionVertical) },
			pageW: func(w, h int) int { return w },
			pageH: func(w, h int) int { return h },
			mapPix: func(w, h, x, y int) (int, int) {
				return x, h - 1 - y
			},
		},
		{
			name:  "zoom",
			apply: func(img *ImageRef) error { return img.Zoom(2, 3) },
			pageW: func(w, h int) int { return 2 * w },
			pageH: func(w, h int) int { return 3 * h },
			mapPix: func(w, h, x, y int) (int, int) {
				return 2 * x, 3 * y
			},
		},
		{
			// 128 * 0.3 = 38.4 rows per frame: the strip must be resized so
			// every frame gets exactly 38 rows rather than one 307-row frame.
			name:  "resize",
			apply: func(img *ImageRef) error { return img.Resize(scale, KernelLanczos3) },
			pageW: func(w, h int) int { return int(math.Round(float64(w) * scale)) },
			pageH: func(w, h int) int { return int(math.Round(float64(h) * scale)) },
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			params := NewImportParams()
			params.NumPages.Set(-1)
			img, err := LoadImageFromFile(resources+"gif-animated.gif", params)
			require.NoError(t, err)
			defer img.Close()

			w, pageH := img.Width(), img.PageHeight()
			frames := img.Height() / pageH
			require.Greater(t, frames, 1)
			require.NotEqual(t, 0, (pageH*3)%10, "fixture must not scale to a whole number of rows")

			type key struct{ page, x, y int }
			want := map[key][]float64{}
			if c.mapPix != nil {
				for page := 0; page < frames; page++ {
					for _, p := range [][2]int{{0, 0}, {w - 1, 0}, {0, pageH - 1}, {w / 3, pageH / 2}} {
						v, err := img.GetPoint(p[0], page*pageH+p[1])
						require.NoError(t, err)
						want[key{page, p[0], p[1]}] = v
					}
				}
			}

			require.NoError(t, c.apply(img))

			newPageH := c.pageH(w, pageH)
			assert.Equal(t, c.pageW(w, pageH), img.Width())
			assert.Equal(t, newPageH, img.PageHeight())
			assert.Equal(t, frames*newPageH, img.Height(), "every frame must keep %d rows", newPageH)

			for k, v := range want {
				nx, ny := c.mapPix(w, pageH, k.x, k.y)
				got, err := img.GetPoint(nx, k.page*newPageH+ny)
				require.NoError(t, err)
				assert.Equal(t, v, got, "page %d, pixel %d,%d", k.page, k.x, k.y)
			}
		})
	}
}

// Pages() counts the pages in the file, so Rotate must not assume they are all loaded.
func TestRotate_LoadedPages(t *testing.T) {
	require.NoError(t, Startup(nil))

	for _, numPages := range []int{1, 2, -1} {
		for _, angle := range []Angle{Angle90, Angle270} {
			t.Run(fmt.Sprintf("NumPages%d_Angle%d", numPages, int(angle)*90), func(t *testing.T) {
				params := NewImportParams()
				params.NumPages.Set(numPages)
				img, err := LoadImageFromFile(resources+"gif-animated.gif", params)
				require.NoError(t, err)
				defer img.Close()
				filePages := img.Pages()
				require.Greater(t, filePages, 1)

				w, pageH := img.Width(), img.PageHeight()
				loaded := img.Height() / pageH
				want := map[[3]int][]float64{}
				for page := 0; page < loaded; page++ {
					for _, p := range [][2]int{{0, 0}, {w - 1, 0}, {0, pageH - 1}, {w / 3, pageH / 2}} {
						v, err := img.GetPoint(p[0], page*pageH+p[1])
						require.NoError(t, err)
						want[[3]int{page, p[0], p[1]}] = v
					}
				}

				require.NoError(t, img.Rotate(angle))

				assert.Equal(t, pageH, img.Width())
				assert.Equal(t, loaded*w, img.Height())
				assert.Equal(t, w, img.PageHeight())
				assert.Equal(t, filePages, img.Pages())
				for k, v := range want {
					page, x, y := k[0], k[1], k[2]
					nx, ny := pageH-1-y, x
					if angle == Angle270 {
						nx, ny = y, w-1-x
					}
					got, err := img.GetPoint(nx, page*w+ny)
					require.NoError(t, err)
					assert.Equal(t, v, got, "page %d, pixel %d,%d", page, x, y)
				}
			})
		}
	}
}

func TestPixelate(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer img.Close()

	origW := img.Width()
	origH := img.Height()

	err = Pixelate(img, 4.0)
	require.NoError(t, err)
	assert.Equal(t, origW, img.Width())
	assert.Equal(t, origH, img.Height())
}

func TestPixelate_InvalidFactor(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-24bit.png")
	require.NoError(t, err)
	defer img.Close()

	err = Pixelate(img, 0.5)
	assert.Error(t, err)
}

func TestTransformICCProfile_16bit(t *testing.T) {
	require.NoError(t, Startup(nil))

	img, err := NewImageFromFile(resources + "png-alpha-64bit.png")
	require.NoError(t, err)
	defer img.Close()

	// Should be 16-bit (ushort), hitting the depth=16 branch
	require.NotEqual(t, BandFormatUchar, img.BandFormat())

	err = img.TransformICCProfileWithFallback(SRGBIEC6196621ICCProfilePath, SRGBV2MicroICCProfilePath)
	require.NoError(t, err)
	assert.True(t, img.HasICCProfile())
}

func TestOptionString(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		p := &ImportParams{}
		assert.Equal(t, "", p.OptionString())
	})

	t.Run("single_param", func(t *testing.T) {
		p := &ImportParams{}
		p.NumPages.Set(2)
		assert.Equal(t, "n=2", p.OptionString())
	})

	t.Run("multiple_params", func(t *testing.T) {
		p := &ImportParams{}
		p.NumPages.Set(3)
		p.Page.Set(1)
		p.Density.Set(150)
		result := p.OptionString()
		assert.Contains(t, result, "n=3")
		assert.Contains(t, result, "page=1")
		assert.Contains(t, result, "dpi=150")
	})
}

func TestWebpScaleFactor(t *testing.T) {
	require.NoError(t, Startup(nil))

	params := NewImportParams()
	params.WebpScaleFactor.Set(0.5)
	img, err := LoadImageFromFile(resources+"webp+alpha.webp", params)
	require.NoError(t, err)
	defer img.Close()

	assert.Equal(t, 400, img.Width())
	assert.Equal(t, 300, img.Height())
}

func TestOptionString_WebpScale(t *testing.T) {
	p := &ImportParams{}
	p.WebpScaleFactor.Set(0.25)
	assert.Contains(t, p.OptionString(), "scale=0.25")
}

func TestExportNative_MoreFormats(t *testing.T) {
	require.NoError(t, Startup(nil))

	t.Run("AVIF", func(t *testing.T) {
		if !IsTypeSupported(ImageTypeAVIF) {
			t.Skip("AVIF not supported")
		}
		img, err := NewImageFromFile(resources + "avif-8bit.avif")
		if err != nil {
			t.Skipf("AVIF load not supported: %v", err)
		}
		defer img.Close()

		buf, meta, err := img.ExportNative()
		if err != nil && strings.Contains(err.Error(), "Unsupported compression") {
			t.Skip("AVIF encode not supported in this libvips build")
		}
		require.NoError(t, err)
		assert.NotEmpty(t, buf)
		assert.Equal(t, ImageTypeAVIF, meta.Format)
	})

	t.Run("HEIF", func(t *testing.T) {
		if !IsTypeSupported(ImageTypeHEIF) {
			t.Skip("HEIF not supported")
		}
		img, err := NewImageFromFile(resources + "heic-24bit.heic")
		require.NoError(t, err)
		defer img.Close()

		buf, meta, err := img.ExportNative()
		if err != nil && strings.Contains(err.Error(), "Unsupported compression") {
			t.Skip("HEIF encode not supported in this libvips build")
		}
		require.NoError(t, err)
		assert.NotEmpty(t, buf)
		assert.Equal(t, ImageTypeHEIF, meta.Format)
	})
}
