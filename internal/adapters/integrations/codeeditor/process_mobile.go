//go:build android || ios

package codeeditor

func startProcess(string, []string) error {
	return ErrEditorConfiguration
}
