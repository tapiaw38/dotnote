package main

import (
	"flag"
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	directive = regexp.MustCompile(`^//(go:generate |go:build |go:embed |nolint\b)`)
	legal     = regexp.MustCompile(`(?i)(copyright|SPDX-License-Identifier)`)
	generated = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`)
	cgoImport = regexp.MustCompile(`^\r?\nimport "C"`)
	cComment  = regexp.MustCompile(`^\s*//|/\*[^*]|;\s*//`)
)

type finding struct {
	path string
	line int
	text string
}

func main() {
	strict := flag.Bool("strict", false, "exit with status 1 when comments are found")
	flag.Parse()
	roots := flag.Args()
	if len(roots) == 0 {
		roots = defaultRoots()
	}
	findings, err := scanRoots(roots)
	if err != nil {
		fmt.Fprintln(os.Stderr, "commentscan:", err)
		os.Exit(2)
	}
	report(os.Stdout, findings)
	if *strict && len(findings) > 0 {
		os.Exit(1)
	}
}

func defaultRoots() []string {
	mains, _ := filepath.Glob("main*.go")
	return append([]string{"internal", "scripts"}, mains...)
}

func report(output io.Writer, findings []finding) {
	for _, item := range findings {
		fmt.Fprintf(output, "%s:%d: %s\n", item.path, item.line, item.text)
	}
	fmt.Fprintf(output, "go comment lines: %d\n", len(findings))
}

func scanRoots(roots []string) ([]finding, error) {
	var findings []finding
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			findings = append(findings, scanSource(path, source)...)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return findings, nil
}

func scanSource(path string, source []byte) []finding {
	if generated.Match(source) {
		return nil
	}
	files := token.NewFileSet()
	file := files.AddFile(path, files.Base(), len(source))
	var lexer scanner.Scanner
	lexer.Init(file, source, nil, scanner.ScanComments)
	var findings []finding
	for {
		position, kind, literal := lexer.Scan()
		if kind == token.EOF {
			return findings
		}
		if kind != token.COMMENT || directive.MatchString(literal) || legal.MatchString(literal) {
			continue
		}
		preamble := cgoImport.Match(source[file.Offset(position)+len(literal):])
		first := files.Position(position).Line
		for offset, line := range strings.Split(literal, "\n") {
			if preamble && !cComment.MatchString(line) {
				continue
			}
			findings = append(findings, finding{path: path, line: first + offset, text: strings.TrimSpace(line)})
		}
	}
}
