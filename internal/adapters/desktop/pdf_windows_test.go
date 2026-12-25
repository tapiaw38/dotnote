package desktop

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintHTMLToPDFWithoutEdge(t *testing.T) {
	previous := edgeCandidates
	edgeCandidates = func() []string { return []string{filepath.Join(t.TempDir(), "msedge.exe")} }
	t.Cleanup(func() { edgeCandidates = previous })
	path := filepath.Join(t.TempDir(), "note.pdf")

	err := PrintHTMLToPDF("<html></html>", path, "A4")

	assert.ErrorIs(t, err, ErrPDFBrowserMissing)
	assert.NoFileExists(t, path)
}

func TestPageSizeIsDeclaredInTheDocument(t *testing.T) {
	tests := map[string]struct{ html, want string }{
		"when the document has a head": {html: "<head></head><body></body>", want: "<head><style>@page { size: A4 portrait; }</style></head><body></body>"},
		"when it is a fragment":        {html: "<p>x</p>", want: "<style>@page { size: A4 portrait; }</style><p>x</p>"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, withPageSize(tc.html, "A4"))
		})
	}
}

func TestPrintHTMLToPDFWithEdge(t *testing.T) {
	if _, err := findEdge(); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skip("Microsoft Edge is not installed")
	}
	tests := map[string]struct{ width, height float64 }{
		"A4":     {width: 595, height: 842},
		"Letter": {width: 612, height: 792},
	}
	mediaBox := regexp.MustCompile(`/MediaBox\s*\[\s*0\s+0\s+([0-9.]+)\s+([0-9.]+)`)
	for size, tc := range tests {
		t.Run(size, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "note with spaces.pdf")

			require.NoError(t, PrintHTMLToPDF("<html><head></head><body><h1>Hello ñ</h1></body></html>", path, size))

			data, err := os.ReadFile(path)
			require.NoError(t, err)
			box := mediaBox.FindSubmatch(data)
			require.NotNil(t, box)
			width, err := strconv.ParseFloat(string(box[1]), 64)
			require.NoError(t, err)
			height, err := strconv.ParseFloat(string(box[2]), 64)
			require.NoError(t, err)
			assert.InDelta(t, tc.width, width, 2)
			assert.InDelta(t, tc.height, height, 2)
		})
	}
}
