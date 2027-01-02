package imageshrink

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"

	_ "golang.org/x/image/webp"
	_ "image/jpeg"
	_ "image/png"
)

const maxSide = 2000
const maxPixels = 40_000_000
const jpegQuality = 80

var errDamaged = errors.New("image could not be compressed")

type Shrinker struct{}

func New() Shrinker { return Shrinker{} }

type AlwaysOn struct{}

func (AlwaysOn) Enabled() bool { return true }

func (Shrinker) Shrink(data []byte) ([]byte, bool, error) {
	kind := imageKind(data)
	if kind == "" || kind == "gif" {
		return data, false, nil
	}
	if kind == "png" && pngSkipped(data) {
		return data, false, nil
	}
	if kind == "webp" && webpHasICC(data) {
		return data, false, nil
	}
	if kind == "jpg" {
		profile := jpegProfile(data)
		if len(profile) > 0 && !rgbICC(profile) {
			return data, false, nil
		}
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 {
		return nil, false, errDamaged
	}
	if int64(config.Width)*int64(config.Height) > maxPixels {
		return data, false, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, false, errDamaged
	}
	img = fit(img)
	if kind == "jpg" {
		img = applyOrientation(img, jpegOrientation(data))
	}
	var encoded []byte
	if transparent(img) {
		encoded, err = encodePNG(img)
	} else {
		encoded, err = encodeJPEG(img, jpegICC(data, kind))
	}
	if err != nil || len(encoded) == 0 {
		return nil, false, errDamaged
	}
	if len(encoded)*10 > len(data)*9 {
		return data, false, nil
	}
	return encoded, true, nil
}

func imageKind(data []byte) string {
	if len(data) >= 24 && string(data[:8]) == "\x89PNG\r\n\x1a\n" && string(data[12:16]) == "IHDR" {
		return "png"
	}
	if len(data) > 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
		return "jpg"
	}
	if len(data) >= 12 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a") {
		return "gif"
	}
	if len(data) >= 16 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "webp"
	}
	return ""
}

func transparent(img image.Image) bool {
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := img.At(x, y).RGBA()
			if alpha != 0xffff {
				return true
			}
		}
	}
	return false
}

func encodePNG(img image.Image) ([]byte, error) {
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func encodeJPEG(img image.Image, icc []byte) ([]byte, error) {
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}
	if len(icc) == 0 {
		return out.Bytes(), nil
	}
	return insertICC(out.Bytes(), icc), nil
}

func jpegICC(data []byte, kind string) []byte {
	if kind != "jpg" {
		return nil
	}
	return jpegProfile(data)
}
