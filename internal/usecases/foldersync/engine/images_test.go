package engine_test

import (
	"dotnote/internal/platform/fsutil/fsutiltest"
	"dotnote/internal/usecases/library/librarytest"
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"
)

var pngData = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")

type gallery struct {
	s       *engine.Service
	lib     *librarytest.Service
	folder  string
	outside string
	note    string
}

func newGallery(t *testing.T) *gallery {
	t.Helper()
	s, lib, folder, root := setup(t)
	folder, err := filepath.EvalSymlinks(folder)
	if err != nil {
		t.Fatal(err)
	}
	g := &gallery{s: s, lib: lib, folder: folder, outside: filepath.Join(filepath.Dir(folder), "private")}
	write(t, filepath.Join(folder, "docs", "note.md"), "body")
	for _, name := range []string{"docs/img/x.png", "docs/a b.png", "top.png"} {
		write(t, filepath.Join(folder, name), string(pngData))
	}
	write(t, filepath.Join(g.outside, "secret.png"), string(pngData))
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	data, err := lib.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	g.note = data.Notes[0].ID
	return g
}

func (g *gallery) shown(t *testing.T, dest string) bool {
	t.Helper()
	image, err := g.s.NoteImage(g.note, dest, false)
	probe, probeErr := g.s.NoteImage(g.note, dest, true)
	if (err == nil) != (probeErr == nil) || probe.Data != nil {
		t.Fatalf("%q: probe and read disagree: %v / %v", dest, probeErr, err)
	}
	if err == nil && (image.Type != "image/png" || string(image.Data) != string(pngData) || image.Version == "") {
		t.Fatalf("%q: %+v", dest, image)
	}
	return err == nil
}

func (g *gallery) refused(t *testing.T, dests ...string) {
	t.Helper()
	for _, dest := range dests {
		if g.shown(t, dest) {
			t.Errorf("%q was read", dest)
		}
	}
}

func TestImagesResolveFromTheNoteFile(t *testing.T) {
	g := newGallery(t)
	for _, dest := range []string{"./img/x.png", "img/x.png", "a%20b.png", "a b.png", "../top.png", "img/../img/x.png"} {
		if !g.shown(t, dest) {
			t.Errorf("%q not read", dest)
		}
	}
	if err := g.lib.UpdateNote(g.note, "Renamed", "body"); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, g.s, 2)
	if !g.shown(t, "./img/x.png") {
		t.Fatal("retitled note lost its images")
	}
}

func TestImagesCannotLeaveTheFolder(t *testing.T) {
	g := newGallery(t)
	g.refused(t, "../../private/secret.png", "..%2F..%2Fprivate%2Fsecret.png", "%2e%2e/%2e%2e/private/secret.png",
		"img/../../../private/secret.png", `..\..\private\secret.png`)
}

func TestImagesRejectAbsoluteAndSchemes(t *testing.T) {
	g := newGallery(t)
	g.refused(t, filepath.Join(g.outside, "secret.png"), filepath.Join(g.folder, "top.png"), "%2Ftmp%2Fx.png",
		"file://"+filepath.Join(g.outside, "secret.png"), "file:top.png", "file%3Atop.png",
		"https://example.com/x.png", "data:image/png;base64,AAAA", "", "img/x.png\x00")
}

func TestImagesRejectSymlinks(t *testing.T) {
	g := newGallery(t)
	link := func(target, name string) {
		t.Helper()
		path := filepath.Join(g.folder, "docs", name)
		fsutiltest.Symlink(t, target, path)
		t.Cleanup(func() { _ = os.Remove(path) })
	}
	link(filepath.Join(g.outside, "secret.png"), "out.png")
	link(filepath.FromSlash("img/x.png"), "inside.png")
	link(g.outside, "outdir")
	link("img", "indir")
	g.refused(t, "out.png", "inside.png", "outdir/secret.png", "indir/x.png")
}

func TestImagesRejectAFolderTurnedIntoASymlink(t *testing.T) {
	g := newGallery(t)
	if err := os.Rename(g.folder, g.folder+"-real"); err != nil {
		t.Fatal(err)
	}
	fsutiltest.Symlink(t, g.folder+"-real", g.folder)
	g.refused(t, "img/x.png")
}

func TestImagesCheckContentTypeAndSize(t *testing.T) {
	g := newGallery(t)
	docs := filepath.Join(g.folder, "docs")
	write(t, filepath.Join(docs, "text.png"), "not an image")
	write(t, filepath.Join(docs, "vector.svg"), "<svg/>")
	write(t, filepath.Join(docs, "vector.png"), "<svg/>")
	write(t, filepath.Join(docs, "raster.svg"), string(pngData))
	write(t, filepath.Join(docs, "dir.png", "inner"), "x")
	write(t, filepath.Join(docs, "huge.png"), string(pngData))
	if err := os.Truncate(filepath.Join(docs, "huge.png"), 10<<20+1); err != nil {
		t.Fatal(err)
	}
	g.refused(t, "text.png", "vector.svg", "vector.png", "raster.svg", "dir.png", "huge.png", "note.md")
}

func TestImagesStopWithPausedLinkAndMissingFiles(t *testing.T) {
	g := newGallery(t)
	g.refused(t, "img/gone.png", "gone/x.png")
	file := filepath.Join(g.folder, "docs", "note.md")
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	g.refused(t, "img/x.png")
	write(t, file, "body")
	syncTimes(t, g.s, 2)
	if !g.shown(t, "img/x.png") {
		t.Fatal("not back")
	}
	if err := os.Rename(g.folder, g.folder+"-away"); err != nil {
		t.Fatal(err)
	}
	syncIgnoringErrors(g.s, 3)
	g.refused(t, "img/x.png")
}

func TestImagesNeedALinkedNote(t *testing.T) {
	for name, unlink := range map[string]func(t *testing.T, g *gallery){
		"sync off": func(t *testing.T, g *gallery) {
			if _, err := g.s.Disable("root"); err != nil {
				t.Fatal(err)
			}
		},
		"moved out": func(t *testing.T, g *gallery) {
			if err := g.lib.AddNotebook(domain.Notebook{ID: "other", Name: "Other"}); err != nil {
				t.Fatal(err)
			}
			other := "other"
			if err := g.lib.MoveNote(g.note, &other); err != nil {
				t.Fatal(err)
			}
		},
		"trashed": func(t *testing.T, g *gallery) {
			if err := g.lib.TrashNote(g.note); err != nil {
				t.Fatal(err)
			}
		},
		"unknown note": func(t *testing.T, g *gallery) { g.note = "nope" },
	} {
		t.Run(name, func(t *testing.T) {
			g := newGallery(t)
			unlink(t, g)
			g.refused(t, "img/x.png")
		})
	}
}

func TestImagesAreReadOnly(t *testing.T) {
	g := newGallery(t)
	before := binding(t, g.s, "root")
	notes := noteCount(t, g.lib)
	g.shown(t, "img/x.png")
	syncTimes(t, g.s, 2)
	after := binding(t, g.s, "root")
	if noteCount(t, g.lib) != notes || len(after.Files) != len(before.Files) {
		t.Fatal("something changed")
	}
}

func TestNoteImagesResolveOncePerRender(t *testing.T) {
	g := newGallery(t)
	render := g.s.NoteImages(g.note)
	if _, err := render("img/x.png", true); err != nil {
		t.Fatal(err)
	}
	if _, err := g.s.Disable("root"); err != nil {
		t.Fatal(err)
	}
	if _, err := render("top.png", true); err == nil {
		t.Fatal("../ is needed for that one")
	}
	if _, err := render("../top.png", true); err != nil {
		t.Fatal("looked for the file again", err)
	}
	g.refused(t, "img/x.png")
}
