package markdown

import (
	"strings"
	"testing"
)

func previewBenchSource() string {
	var b strings.Builder
	b.Grow(1 << 20)
	filler := strings.Repeat("texto de la nota.\n", 40)
	for i := 0; i < 1000; i++ {
		b.WriteString(filler)
		b.WriteString("![img](pic.png)\n")
	}
	for b.Len() < 1<<20 {
		b.WriteString("texto de la nota.\n")
	}
	return b.String()
}

func BenchmarkPreviewManyImages(b *testing.B) {
	source := previewBenchSource()
	adapter := New()
	resolve := func(string) (string, bool) { return "/img", true }
	html := adapter.RenderPreview(source, resolve)
	if strings.Count(html, `data-md-start="`) != 1000 {
		b.Fatalf("marked %d images in %d bytes", strings.Count(html, `data-md-start="`), len(source))
	}
	b.SetBytes(int64(len(source)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		adapter.RenderPreview(source, resolve)
	}
}
