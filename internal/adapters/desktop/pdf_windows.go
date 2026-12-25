package desktop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"dotnote/internal/platform/fsutil"

	"golang.org/x/sys/windows/registry"
)

const (
	printTimeout     = 30 * time.Second
	edgeRegistryPath = `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\msedge.exe`
	edgeInstallPath  = `Microsoft\Edge\Application\msedge.exe`
)

var edgeCandidates = installedEdgeCandidates

func installedEdgeCandidates() []string {
	candidates := []string{}
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		key, err := registry.OpenKey(root, edgeRegistryPath, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		if value, _, err := key.GetStringValue(""); err == nil {
			candidates = append(candidates, strings.Trim(value, `"`))
		}
		key.Close()
	}
	for _, variable := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
		if base := os.Getenv(variable); base != "" {
			candidates = append(candidates, filepath.Join(base, edgeInstallPath))
		}
	}
	return candidates
}

func findEdge() (string, error) {
	for _, candidate := range edgeCandidates() {
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate, nil
		}
	}
	return "", ErrPDFBrowserMissing
}

func withPageSize(html, pageSize string) string {
	rule := "<style>@page { size: " + pageSize + " portrait; }</style>"
	if head := strings.Index(html, "</head>"); head >= 0 {
		return html[:head] + rule + html[head:]
	}
	return rule + html
}

func fileURL(path string) string {
	return (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(path)}).String()
}

func PrintHTMLToPDF(html, path, pageSize string) error {
	if html == "" || path == "" {
		return errors.New("html and path are required")
	}
	if pageSize != "Letter" {
		pageSize = "A4"
	}
	edge, err := findEdge()
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "dotnote-pdf-*")
	if err != nil {
		return fmt.Errorf("create print directory: %w", err)
	}
	defer os.RemoveAll(work)
	source, target := filepath.Join(work, "note.html"), filepath.Join(work, "note.pdf")
	if err := os.WriteFile(source, []byte(withPageSize(html, pageSize)), 0o600); err != nil {
		return fmt.Errorf("write page: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), printTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, edge,
		"--headless", "--disable-gpu", "--no-first-run", "--no-default-browser-check",
		"--user-data-dir="+filepath.Join(work, "profile"),
		"--no-pdf-header-footer", "--print-to-pdf="+target, fileURL(source))
	if err := command.Run(); err != nil {
		return fmt.Errorf("print with Microsoft Edge: %w", err)
	}
	data, err := readPDF(ctx, target)
	if err != nil {
		return err
	}
	return fsutil.WriteFile(path, data)
}

func readPDF(ctx context.Context, path string) ([]byte, error) {
	for {
		data, err := os.ReadFile(path)
		if err == nil && bytes.HasPrefix(data, []byte("%PDF-")) && bytes.Contains(data[max(0, len(data)-1024):], []byte("%%EOF")) {
			return data, nil
		}
		select {
		case <-ctx.Done():
			return nil, errors.New("PDF was not written")
		case <-time.After(100 * time.Millisecond):
		}
	}
}
