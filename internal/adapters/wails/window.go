//go:build !android && !ios

package wailsadapter

import (
	"os"
	"os/exec"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) spawnCapture() {
	if a.profile == "" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(exe, "--capture", "--user-data-dir", a.profile)
	if err := cmd.Start(); err != nil {
		return
	}
	go func() { _ = cmd.Wait() }()
}

func (a *App) toggleWindow() {
	if a.ctx == nil {
		return
	}
	if a.windowHidden {
		a.windowHidden = false
		runtime.WindowUnminimise(a.ctx)
		runtime.WindowShow(a.ctx)
	} else {
		a.windowHidden = true
		runtime.WindowHide(a.ctx)
	}
}

func (a *App) focus(data options.SecondInstanceData) {
	a.receiveOpenArguments(data.Args)
	if a.ctx == nil {
		return
	}
	quick := false
	toggle := false
	for _, arg := range data.Args {
		if arg == "--quick-note" {
			quick = true
		}
		if arg == "--toggle-window" {
			toggle = true
		}
	}
	if toggle {
		a.toggleWindow()
	}
	if quick {
		a.spawnCapture()
	}
	if !quick && !toggle {
		a.windowHidden = false
		runtime.WindowUnminimise(a.ctx)
		runtime.WindowShow(a.ctx)
	}
}
