package chime

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"go/build"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestPlayFallsBackAndStaysQuietWithoutAudio(t *testing.T) {
	var tried []string
	var file string
	p := &Player{run: func(_ context.Context, player, path string) error {
		tried, file = append(tried, player), path
		if data, err := os.ReadFile(path); err != nil || string(data[:4]) != "RIFF" {
			t.Errorf("not a wave file: %v", err)
		}
		return errors.New("unavailable")
	}}
	p.play(connection)
	if !reflect.DeepEqual(tried, players) {
		t.Fatalf("tried %v", tried)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("temporary file left behind")
	}
	tried = nil
	p.run = func(_ context.Context, player, _ string) error {
		tried = append(tried, player)
		return nil
	}
	p.play(proposal)
	if len(tried) != 1 {
		t.Fatalf("played more than once: %v", tried)
	}
}

func recorder(t *testing.T, hold time.Duration) (*Player, chan sound, chan struct{}) {
	played, release := make(chan sound, 10), make(chan struct{}, 10)
	return &Player{hold: hold, run: func(_ context.Context, _, path string) error {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Error(err)
		}
		for which := range tunes {
			if bytes.Equal(data, wave(which)) {
				played <- which
			}
		}
		<-release
		return nil
	}}, played, release
}

func expect(t *testing.T, played chan sound, want ...sound) {
	t.Helper()
	got := []sound{}
	for {
		select {
		case which := <-played:
			got = append(got, which)
		case <-time.After(250 * time.Millisecond):
			if !reflect.DeepEqual(got, append([]sound{}, want...)) {
				t.Fatalf("played %v, want %v", got, want)
			}
			return
		}
	}
}

func TestConnectionWaitsAndAProposalTakesItsPlace(t *testing.T) {
	p, played, release := recorder(t, 100*time.Millisecond)
	close(release)
	start := time.Now()
	p.Connected()
	p.Connected()
	if time.Since(start) > 50*time.Millisecond {
		t.Fatal("waited")
	}
	expect(t, played, connection)
	p.Connected()
	p.Proposed()
	expect(t, played, proposal)
}

func TestNoticesNeverOverlapAndTheProposalIsNotLost(t *testing.T) {
	p, played, release := recorder(t, time.Millisecond)
	p.Connected()
	expect(t, played, connection)
	p.Proposed()
	p.Preview(false)
	expect(t, played)
	release <- struct{}{}
	expect(t, played, proposal)
	release <- struct{}{}
	expect(t, played)
}

func TestTunesAreShortSoftAndDifferent(t *testing.T) {
	for which := range tunes {
		data := wave(which)
		seconds := float64(len(data)-44) / 2 / rate
		peak := 0
		for i := 44; i < len(data); i += 2 {
			peak = max(peak, int(int16(binary.LittleEndian.Uint16(data[i:]))))
		}
		if seconds > 0.8 || peak < 3000 || peak > 8000 {
			t.Fatalf("tune %d: %.2fs peak %d", which, seconds, peak)
		}
	}
	if len(wave(proposal)) <= len(wave(connection)) || len(tunes[proposal]) == len(tunes[connection]) {
		t.Fatal("the two notices sound alike")
	}
}

func TestWindowsPlaysSoundsWithoutStartingPrograms(t *testing.T) {
	windows := build.Default
	windows.GOOS, windows.CgoEnabled = "windows", false
	pkg, err := windows.ImportDir(".", 0)
	if err != nil {
		t.Skipf("sources are not available: %v", err)
	}
	if slices.Contains(pkg.Imports, "os/exec") {
		t.Fatal("the Windows player starts a program, which can open a console window")
	}
}
