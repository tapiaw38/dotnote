package imageshrink

import (
	"image"
	"image/color"
	"math"
)

type channelSum struct {
	r, g, b, a, w float64
}

func fit(img image.Image) image.Image {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	long := width
	if height > long {
		long = height
	}
	if long <= maxSide {
		return img
	}
	scale := float64(maxSide) / float64(long)
	nextW := int(math.Round(float64(width) * scale))
	nextH := int(math.Round(float64(height) * scale))
	if nextW < 1 {
		nextW = 1
	}
	if nextH < 1 {
		nextH = 1
	}
	return scaleArea(img, nextW, nextH)
}

func scaleArea(src image.Image, dstW, dstH int) *image.RGBA {
	bounds := src.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	acc := make([]channelSum, dstW)
	xScale := float64(srcW) / float64(dstW)
	yScale := float64(srcH) / float64(dstH)
	for dy := 0; dy < dstH; dy++ {
		clear(acc)
		y0 := float64(dy) * yScale
		y1 := float64(dy+1) * yScale
		sy0 := int(math.Floor(y0))
		sy1 := int(math.Ceil(y1))
		if sy1 > srcH {
			sy1 = srcH
		}
		for sy := sy0; sy < sy1; sy++ {
			yw := overlap(float64(sy), float64(sy+1), y0, y1)
			if yw <= 0 {
				continue
			}
			for sx := 0; sx < srcW; sx++ {
				r, g, b, a := samplePremul(src, bounds.Min.X+sx, bounds.Min.Y+sy)
				addSpan(acc, float64(sx), float64(sx+1), xScale, dstW, yw, r, g, b, a)
			}
		}
		writeRow(dst, dy, acc)
	}
	return dst
}

func addSpan(acc []channelSum, x0, x1, xScale float64, dstW int, yw, r, g, b, a float64) {
	dx0 := int(math.Floor(x0 / xScale))
	dx1 := int(math.Ceil(x1 / xScale))
	if dx0 < 0 {
		dx0 = 0
	}
	if dx1 > dstW {
		dx1 = dstW
	}
	for dx := dx0; dx < dx1; dx++ {
		xw := overlap(x0, x1, float64(dx)*xScale, float64(dx+1)*xScale)
		if xw <= 0 {
			continue
		}
		w := xw * yw
		acc[dx].r += r * w
		acc[dx].g += g * w
		acc[dx].b += b * w
		acc[dx].a += a * w
		acc[dx].w += w
	}
}

func writeRow(dst *image.RGBA, y int, acc []channelSum) {
	for x, sum := range acc {
		if sum.w == 0 {
			continue
		}
		i := dst.PixOffset(x, y)
		dst.Pix[i] = clampByte(sum.r / sum.w)
		dst.Pix[i+1] = clampByte(sum.g / sum.w)
		dst.Pix[i+2] = clampByte(sum.b / sum.w)
		dst.Pix[i+3] = clampByte(sum.a / sum.w)
	}
}

func overlap(a0, a1, b0, b1 float64) float64 {
	start := math.Max(a0, b0)
	end := math.Min(a1, b1)
	if end <= start {
		return 0
	}
	return end - start
}

func clampByte(value float64) uint8 {
	if value <= 0 {
		return 0
	}
	if value >= 255 {
		return 255
	}
	return uint8(value + 0.5)
}

func samplePremul(img image.Image, x, y int) (float64, float64, float64, float64) {
	switch src := img.(type) {
	case *image.RGBA:
		i := src.PixOffset(x, y)
		return float64(src.Pix[i]), float64(src.Pix[i+1]), float64(src.Pix[i+2]), float64(src.Pix[i+3])
	case *image.NRGBA:
		i := src.PixOffset(x, y)
		a := float64(src.Pix[i+3])
		return float64(src.Pix[i]) * a / 255, float64(src.Pix[i+1]) * a / 255, float64(src.Pix[i+2]) * a / 255, a
	case *image.YCbCr:
		r, g, b := color.YCbCrToRGB(src.Y[src.YOffset(x, y)], src.Cb[src.COffset(x, y)], src.Cr[src.COffset(x, y)])
		return float64(r), float64(g), float64(b), 255
	case *image.Gray:
		v := float64(src.Pix[src.PixOffset(x, y)])
		return v, v, v, 255
	case *image.CMYK:
		i := src.PixOffset(x, y)
		r, g, b := color.CMYKToRGB(src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3])
		return float64(r), float64(g), float64(b), 255
	default:
		r, g, b, a := img.At(x, y).RGBA()
		return float64(r) / 257, float64(g) / 257, float64(b) / 257, float64(a) / 257
	}
}
