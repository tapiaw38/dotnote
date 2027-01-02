package imageshrink

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestShrinkResizesAndKeepsTransparency(t *testing.T) {
	photo := photoJPEG(t, 4000, 3000)
	if len(photo) < 3_000_000 {
		t.Fatalf("fixture too small: %d", len(photo))
	}
	out, changed, err := New().Shrink(photo)
	if err != nil || !changed {
		t.Fatalf("shrink %v %v", changed, err)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil || format != "jpeg" || config.Width != 2000 || config.Height != 1500 || len(out) >= 1_000_000 {
		t.Fatalf("got %s %dx%d %d %v", format, config.Width, config.Height, len(out), err)
	}
	clear := image.NewNRGBA(image.Rect(0, 0, 3000, 1800))
	seed := uint32(1)
	for y := 0; y < 1800; y++ {
		for x := 0; x < 3000; x++ {
			seed = seed*1664525 + 1013904223
			clear.SetNRGBA(x, y, color.NRGBA{R: uint8(seed >> 24), G: uint8(seed >> 16), B: uint8(seed >> 8), A: uint8(40 + seed%180)})
		}
	}
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, clear); err != nil {
		t.Fatal(err)
	}
	kept, changed, err := New().Shrink(pngBytes.Bytes())
	if err != nil || !changed {
		t.Fatalf("png %v %v", changed, err)
	}
	decoded, format, err := image.Decode(bytes.NewReader(kept))
	if err != nil || format != "png" || decoded.Bounds().Dx() != 2000 {
		t.Fatalf("png out %s %v", format, err)
	}
	_, _, _, alpha := decoded.At(10, 10).RGBA()
	if alpha == 0xffff {
		t.Fatal("transparency lost")
	}
}

func TestShrinkAppliesOrientationAndDropsGPS(t *testing.T) {
	base := noisyJPEG(t, 120, 60, 90)
	oriented := withExif(base, 6, true)
	out, changed, err := New().Shrink(oriented)
	if err != nil || !changed {
		t.Fatalf("%v %v", changed, err)
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil || config.Width != 60 || config.Height != 120 {
		t.Fatalf("orientation %dx%d %v", config.Width, config.Height, err)
	}
	if bytes.Contains(out, []byte("Exif")) || bytes.Contains(out, []byte("GPS")) {
		t.Fatal("metadata kept")
	}
}

func TestShrinkLeavesGIFSmallSavingsAndHugeImages(t *testing.T) {
	palette := []color.Color{color.Black, color.White}
	frame := image.NewPaletted(image.Rect(0, 0, 2, 2), palette)
	var animated bytes.Buffer
	if err := gif.EncodeAll(&animated, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{1, 1}}); err != nil {
		t.Fatal(err)
	}
	out, changed, err := New().Shrink(animated.Bytes())
	if err != nil || changed || !bytes.Equal(out, animated.Bytes()) {
		t.Fatal("gif changed")
	}
	small := noisyJPEG(t, 800, 600, 80)
	again, changed, err := New().Shrink(small)
	if err != nil || changed || !bytes.Equal(again, small) {
		t.Fatalf("small recompressed %v %v", changed, err)
	}
	huge := pngHeader(9000, 9000)
	kept, changed, err := New().Shrink(huge)
	if err != nil || changed || !bytes.Equal(kept, huge) {
		t.Fatalf("huge %v %v", changed, err)
	}
	if _, err := png.Decode(bytes.NewReader(huge)); err == nil {
		t.Fatal("fixture decoded")
	}
}

func TestShrinkCopiesJPEGProfileAndSkipsMarkedImages(t *testing.T) {
	profile := append(iccHeader("RGB "), []byte("fictional-icc-profile")...)
	photo := withICC(noisyJPEG(t, 2400, 1200, 95), profile)
	out, changed, err := New().Shrink(photo)
	if err != nil || !changed || !bytes.Contains(out, profile) {
		t.Fatalf("icc %v %v", changed, err)
	}
	marked := pngWithChunk(t, "iCCP", []byte("profile"))
	kept, changed, err := New().Shrink(marked)
	if err != nil || changed || !bytes.Equal(kept, marked) {
		t.Fatal("png icc changed")
	}
	animated := pngWithChunk(t, "acTL", []byte{0, 0, 0, 1, 0, 0, 0, 0})
	kept, changed, err = New().Shrink(animated)
	if err != nil || changed || !bytes.Equal(kept, animated) {
		t.Fatal("apng changed")
	}
	webp := append([]byte("RIFF\x10\x00\x00\x00WEBPICCP\x04\x00\x00\x00prof"), 0)
	kept, changed, err = New().Shrink(webp)
	if err != nil || changed || !bytes.Equal(kept, webp) {
		t.Fatal("webp icc changed")
	}
}

func TestShrinkReportsDamagedImage(t *testing.T) {
	if _, _, err := New().Shrink([]byte{0xff, 0xd8, 0xff, 0x00, 0x01}); err == nil {
		t.Fatal("expected damaged image")
	}
}

func iccHeader(space string) []byte {
	profile := make([]byte, 128)
	copy(profile[16:20], space)
	return profile
}

func photoJPEG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			grain := uint8((x*17 + y*31) % 24)
			img.SetRGBA(x, y, color.RGBA{R: uint8(x*255/width) + grain, G: uint8(y*255/height) + grain, B: uint8((x+y)*255/(width+height)) + grain, A: 255})
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func noisyJPEG(t *testing.T, width, height, quality int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x*13 + y*7), G: uint8(x*3 + y*11), B: uint8(x ^ y), A: 255})
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: quality}); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func withExif(jpegBytes []byte, orientation int, gps bool) []byte {
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0}
	entries := 1
	if gps {
		entries = 2
	}
	ifd := make([]byte, 2+entries*12+4)
	binary.LittleEndian.PutUint16(ifd, uint16(entries))
	binary.LittleEndian.PutUint16(ifd[2:], 0x0112)
	binary.LittleEndian.PutUint16(ifd[4:], 3)
	binary.LittleEndian.PutUint32(ifd[6:], 1)
	binary.LittleEndian.PutUint16(ifd[10:], uint16(orientation))
	next := 14
	if gps {
		binary.LittleEndian.PutUint16(ifd[14:], 0x8825)
		binary.LittleEndian.PutUint16(ifd[16:], 4)
		binary.LittleEndian.PutUint32(ifd[18:], 1)
		binary.LittleEndian.PutUint32(ifd[22:], uint32(8+len(ifd)))
		next = 26
	}
	tiff = append(tiff, ifd...)
	if gps {
		gpsIFD := make([]byte, 2+12+4)
		binary.LittleEndian.PutUint16(gpsIFD, 1)
		binary.LittleEndian.PutUint16(gpsIFD[2:], 1)
		copy(gpsIFD[4:], []byte("GPS"))
		tiff = append(tiff, gpsIFD...)
	}
	_ = next
	payload := append([]byte("Exif\x00\x00"), tiff...)
	segment := []byte{0xff, 0xe1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}
	segment = append(segment, payload...)
	return append(append([]byte{0xff, 0xd8}, segment...), jpegBytes[2:]...)
}

func withICC(jpegBytes, profile []byte) []byte {
	payload := append([]byte("ICC_PROFILE\x00\x01\x01"), profile...)
	segment := []byte{0xff, 0xe2, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}
	segment = append(segment, payload...)
	return append(append([]byte{0xff, 0xd8}, segment...), jpegBytes[2:]...)
}

func pngHeader(width, height int) []byte {
	raw := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 'I', 'H', 'D', 'R', 0, 0, 0, 0, 0, 0, 0, 0, 8, 2, 0, 0, 0, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(raw[16:], uint32(width))
	binary.BigEndian.PutUint32(raw[20:], uint32(height))
	binary.BigEndian.PutUint32(raw[29:], crc32.ChecksumIEEE(raw[12:29]))
	return raw
}

func pngWithChunk(t *testing.T, kind string, payload []byte) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	var base bytes.Buffer
	if err := png.Encode(&base, img); err != nil {
		t.Fatal(err)
	}
	raw := base.Bytes()
	chunk := make([]byte, 12+len(payload))
	binary.BigEndian.PutUint32(chunk, uint32(len(payload)))
	copy(chunk[4:], kind)
	copy(chunk[8:], payload)
	return append(append(append([]byte{}, raw[:33]...), chunk...), raw[33:]...)
}
