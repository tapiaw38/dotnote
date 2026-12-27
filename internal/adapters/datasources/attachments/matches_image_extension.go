package attachments

import (
	"bytes"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/webp"
)

func (s *Store) MatchesImageExtension(name string, data []byte) bool {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
	if ext == "jpeg" {
		ext = "jpg"
	}
	actual := RasterExtension(data)
	if mediaTypes[ext] == "" && actual == "" {
		return true
	}
	if actual == "" || actual != ext {
		return false
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if format == "jpeg" {
		format = "jpg"
	}
	return err == nil && format == actual && config.Width > 0 && config.Height > 0
}
