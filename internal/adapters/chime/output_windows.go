package chime

import (
	"context"
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	soundSynchronous = 0x0000
	soundNoDefault   = 0x0002
	soundFromFile    = 0x00020000
)

var (
	players   = []string{"winmm"}
	playSound = windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")
)

func playFile(ctx context.Context, _, file string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	if played, _, _ := playSound.Call(uintptr(unsafe.Pointer(name)), 0, soundSynchronous|soundNoDefault|soundFromFile); played == 0 {
		return errors.New("Windows could not play the sound")
	}
	return nil
}
