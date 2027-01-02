package imageshrink

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"testing"
)

func TestShrinkOrientedPhotoStaysUnderMemoryBudget(t *testing.T) {
	photo := withExif(photoJPEG(t, 4000, 3000), 6, false)
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	out, changed, err := New().Shrink(photo)
	runtime.ReadMemStats(&after)
	if err != nil || !changed {
		t.Fatalf("shrink %v %v", changed, err)
	}
	used := after.TotalAlloc - before.TotalAlloc
	t.Logf("allocated %d", used)
	if limit := allocationBudget(); limit > 0 && used >= limit {
		t.Fatalf("allocated %d", used)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil || format != "jpeg" || config.Width != 1500 || config.Height != 2000 {
		t.Fatalf("rotated %s %dx%d %v", format, config.Width, config.Height, err)
	}
}

func TestShrinkKeepsTransparentEdgesAndFlatAreas(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 3000, 2400))
	for y := 0; y < 2400; y++ {
		for x := 0; x < 3000; x++ {
			if x < 1500 {
				src.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			} else {
				src.SetNRGBA(x, y, color.NRGBA{A: 0})
			}
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, src); err != nil {
		t.Fatal(err)
	}
	out, changed, err := New().Shrink(encoded.Bytes())
	if err != nil || !changed {
		t.Fatalf("png %v %v", changed, err)
	}
	decoded, _, err := image.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	bounds := decoded.Bounds()
	if bounds.Dx() != 2000 || bounds.Dy() != 1600 {
		t.Fatalf("size %dx%d", bounds.Dx(), bounds.Dy())
	}
	assertFlat(t, decoded, 40, 40, 255, 255)
	assertFlat(t, decoded, bounds.Dx()-40, 40, 0, 0)
	assertFlat(t, decoded, bounds.Dx()/2-1, 40, 255, 255)
	assertFlat(t, decoded, bounds.Dx()/2, 40, 0, 0)
	assertNoBands(t, decoded)
}

func TestShrinkUploadsOriginalWhenJPEGProfileIsNotRGB(t *testing.T) {
	photo := noisyJPEG(t, 2400, 1200, 95)
	for _, space := range []string{"CMYK", "GRAY"} {
		original := withICC(photo, iccHeader(space))
		out, changed, err := New().Shrink(original)
		if err != nil || changed || !bytes.Equal(out, original) {
			t.Fatalf("%s changed %v %v", space, changed, err)
		}
	}
}

func assertFlat(t *testing.T, img image.Image, x, y int, wantAlpha, wantRGB uint8) {
	t.Helper()
	r, g, b, a := straight(img.At(x, y))
	if wantAlpha == 0 {
		if a != 0 {
			t.Fatalf("alpha %d at %d,%d", a, x, y)
		}
		return
	}
	if a < 250 || absDiff(r, wantRGB) > 8 || absDiff(g, wantRGB) > 8 || absDiff(b, wantRGB) > 8 {
		t.Fatalf("pixel %d,%d = %d %d %d %d", x, y, r, g, b, a)
	}
}

func assertNoBands(t *testing.T, img image.Image) {
	t.Helper()
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		r, g, b, a := straight(img.At(bounds.Min.X+8, y))
		if a < 250 || r < 250 || g < 250 || b < 250 {
			t.Fatalf("band at row %d: %d %d %d %d", y, r, g, b, a)
		}
	}
}

func straight(c color.Color) (uint8, uint8, uint8, uint8) {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	return n.R, n.G, n.B, n.A
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}
