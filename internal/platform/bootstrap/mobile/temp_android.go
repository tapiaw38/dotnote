//go:build android

package mobile

func prepareTemp(dir string) error {
	return setupTemp(dir)
}
