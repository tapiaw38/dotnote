package wailsadapter

import (
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/platform/appcontext"
	markdownusecases "dotnote/internal/usecases/markdown"
	"errors"
	"strings"
	"testing"

	"dotnote/internal/adapters/markdown"
	"dotnote/internal/usecases/foldersync/engine"
)

type oneImage struct {
	engine.Engine
	looked *[]string
}

func (o oneImage) NoteImages(note string) func(string, bool) (engine.Image, error) {
	if o.looked != nil {
		*o.looked = append(*o.looked, note)
	}
	return func(dest string, probe bool) (engine.Image, error) { return o.NoteImage(note, dest, probe) }
}

func (oneImage) NoteImage(note, dest string, _ bool) (engine.Image, error) {
	if note != "n" || dest != "./img/x.png" && dest != "a%20b.png" {
		return engine.Image{}, errors.New("no")
	}
	return engine.Image{Type: "image/png", Version: "7"}, nil
}

func TestRenderNoteShowsOnlyResolvedImagesAndRenderStaysTheSame(t *testing.T) {
	api := markdownAPI(oneImage{})
	source := "![alt w:120](./img/x.png \"t\")\n\n![gone](./img/y.png)\n\n![f](file:///etc/x.png)\n\n![space](<a%20b.png>)"
	html := renderNote(api, "n", source)
	for _, want := range []string{
		`<img src="/linked-media?note=n&amp;src=.%2Fimg%2Fx.png&amp;v=7" alt="alt" loading="lazy" width="120" title="t" data-md-start="0" data-md-end="29">`,
		`<p>gone</p>`, `alt="space"`, `![f](file:///etc/x.png)`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in %s", want, html)
		}
	}
	for _, got := range []string{renderNote(api, "other", source), render(api, source)} {
		if strings.Contains(got, "<img") || got != markdown.New().Render(source) {
			t.Errorf("changed: %s", got)
		}
	}
}

func TestRenderNoteLooksForTheNoteFileOnce(t *testing.T) {
	looked := []string{}
	api := markdownAPI(oneImage{looked: &looked})
	html := renderNote(api, "n", "![a](./img/x.png) ![b](a%20b.png) ![c](./img/x.png)")
	if len(looked) != 1 || strings.Count(html, "<img") != 3 {
		t.Fatalf("looked %d times: %s", len(looked), html)
	}
}

func TestRenderNoteOnlyMarksHTTPSImages(t *testing.T) {
	api := markdownAPI(nil)
	html := renderNote(api, "n", "![<b>\"x\" w:40](https://github.com@evil.com/x.png?a=1&amp;b=\"<i>)")
	want := `<p><span class="md-remote-image" data-src="https://github.com@evil.com/x.png?a=1&amp;b=&quot;&lt;i&gt;" data-width="40" data-height="" data-md-start="0" data-md-end="64">&lt;b&gt;“x”</span></p>`
	if strings.TrimSpace(html) != want {
		t.Fatalf("got %s", html)
	}
	source := "![a](https://example.com/a.png)\n\n![b](http://example.com/a.png)\n\n![c](//example.com/a.png)\n\n![d](data:image/png;base64,AAAA)\n\n[![e](HTTPS://example.com/e.png)](https://example.com)"
	note := renderNote(api, "n", source)
	if strings.Count(note, "md-remote-image") != 2 || strings.Contains(note, "<img") {
		t.Fatalf("%s", note)
	}
	exported := render(api, source)
	if strings.Contains(exported, "md-remote") || strings.Contains(exported, "<img") || !strings.Contains(exported, "<p>a</p>\n<p>b</p>\n<p>c</p>\n<p>d</p>") {
		t.Fatalf("export changed: %s", exported)
	}
}

func markdownAPI(images engine.Engine) *MarkdownAPI {
	options := []appcontext.Option{}
	if images != nil {
		options = append(options, appcontext.WithFolderSync(images))
	}
	factory := appcontext.NewFactory(nil, &integrations.Integrations{Renderer: markdown.New()}, appcontext.Config{}, options...)
	return NewMarkdownAPI(markdownusecases.NewUsecases(factory))
}

func render(api *MarkdownAPI, source string) string {
	output, err := api.Render(RenderMarkdownRequest{Source: source})
	if err != nil {
		panic(err)
	}
	return output.Data
}

func renderNote(api *MarkdownAPI, noteID, source string) string {
	output, err := api.RenderNote(RenderNoteRequest{NoteID: noteID, Source: source})
	if err != nil {
		panic(err)
	}
	return output.Data
}
