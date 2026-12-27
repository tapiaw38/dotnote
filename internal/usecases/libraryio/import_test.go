package libraryio

import (
	"context"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/platform/appcontext"
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"
	"dotnote/internal/usecases/library/librarytest"
)

type fakeScanner struct {
	file   markdownio.ImportScan
	folder markdownio.ImportScan
	err    error
}

func (f fakeScanner) ScanFile(string) (markdownio.ImportScan, error)   { return f.file, f.err }
func (f fakeScanner) ScanFolder(string) (markdownio.ImportScan, error) { return f.folder, f.err }

type importer struct{ usecases Usecases }

func (i importer) ImportFile(path string, notebookID *string) (string, error) {
	output, err := i.usecases.ImportMarkdownFile.Execute(context.Background(), ImportMarkdownFileInput{Path: path, NotebookID: notebookID})
	if err != nil {
		return "", err
	}
	return output.Data, nil
}

func (i importer) ImportFolder(path string, notebookID *string, createNotebook bool) (int, error) {
	output, err := i.usecases.ImportMarkdownFolder.Execute(context.Background(), ImportMarkdownFolderInput{Path: path, NotebookID: notebookID, CreateNotebook: createNotebook})
	if err != nil {
		return 0, err
	}
	return output.Data, nil
}

func setup(t *testing.T, scanner fakeScanner) (importer, *librarytest.Service) {
	t.Helper()
	store := librarytest.OpenStore(t, t.TempDir())
	sample, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "library", "sample.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Seed(sample); err != nil {
		t.Fatal(err)
	}
	factory := appcontext.NewFactory(&repositories.Repositories{Library: store, Scanner: scanner}, nil, appcontext.Config{})
	return importer{NewUsecases(factory)}, librarytest.New(store)
}

func TestImportFileIntoExistingNotebook(t *testing.T) {
	sc := fakeScanner{file: markdownio.ImportScan{Files: []markdownio.ImportFile{{Title: "Product spec", Body: "# Body", UpdatedAt: 100}}}}
	imports, lib := setup(t, sc)
	loaded, err := lib.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	target := loaded.Notebooks[0].ID
	id, err := imports.ImportFile("source.md", &target)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err = lib.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	note := loaded.Notes[len(loaded.Notes)-1]
	if note.ID != id || note.Title != "Product spec" || note.NotebookID == nil || *note.NotebookID != target {
		t.Fatalf("note=%+v", note)
	}
}
func TestImportFolderBuildsUniqueRootAndNestedBooks(t *testing.T) {
	sc := fakeScanner{folder: markdownio.ImportScan{Name: "Projects", Files: []markdownio.ImportFile{{Sections: []string{"Design"}, Title: "Overview", Body: "body", UpdatedAt: 7}, {Sections: []string{"Design"}, Title: "API", Body: "body", UpdatedAt: 8}}}}
	cases := map[string]struct {
		nested   bool
		rootName string
	}{
		"top level renames a taken root":  {rootName: "Projects (2)"},
		"inside the destination notebook": {nested: true, rootName: "Projects"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			imports, lib := setup(t, sc)
			target, err := lib.LoadLibrary()
			if err != nil {
				t.Fatal(err)
			}
			var destination *string
			if tc.nested {
				destination = &target.Notebooks[0].ID
			}
			count, err := imports.ImportFolder("folder", destination, true)
			if err != nil || count != 2 {
				t.Fatalf("count=%d err=%v", count, err)
			}
			target, err = lib.LoadLibrary()
			if err != nil {
				t.Fatal(err)
			}
			var root, child *domain.Notebook
			for i := range target.Notebooks {
				if target.Notebooks[i].Name == tc.rootName {
					root = &target.Notebooks[i]
				}
				if target.Notebooks[i].Name == "Design" {
					child = &target.Notebooks[i]
				}
			}
			if root == nil || child == nil || child.ParentID == nil || *child.ParentID != root.ID || !utils.SameValue(root.ParentID, destination) {
				t.Fatalf("notebook tree %+v", target.Notebooks)
			}
			if len(target.Notes) < 5 {
				t.Fatalf("notes=%d", len(target.Notes))
			}
		})
	}
}

func TestImportRejectsMissingDestinationAndEmptyFile(t *testing.T) {
	imports, _ := setup(t, fakeScanner{file: markdownio.ImportScan{Files: []markdownio.ImportFile{}}})
	bad := "missing"
	if _, err := imports.ImportFile("x.md", &bad); err == nil {
		t.Fatal("missing notebook accepted")
	}
	if _, err := imports.ImportFile("x.md", nil); err == nil {
		t.Fatal("empty file accepted")
	}
}
