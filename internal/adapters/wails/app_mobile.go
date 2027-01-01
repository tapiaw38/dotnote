//go:build android || ios

package wailsadapter

type App struct {
	profile string
}

func New(profile string) *App {
	return &App{profile: profile}
}

func (a *App) ProfilePath() string {
	return a.profile
}
