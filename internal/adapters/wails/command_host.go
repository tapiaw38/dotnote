//go:build !android && !ios

package wailsadapter

type commandHostStarter interface {
	Start() error
}

func startCommandHost(host commandHostStarter, unavailable func()) bool {
	if err := host.Start(); err != nil {
		unavailable()
		return false
	}
	return true
}
