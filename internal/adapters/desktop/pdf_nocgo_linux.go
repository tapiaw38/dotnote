//go:build linux && !cgo

package desktop

import "errors"

var errPDFNeedsCgo = errors.New("PDF export needs a build with cgo and WebKitGTK")

func PrintHTMLToPDF(html, path, pageSize string) error {
	return errPDFNeedsCgo
}
