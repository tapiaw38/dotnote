package chime

import (
	"bytes"
	"context"
	"encoding/binary"
	"math"
	"os"
	"sync"
	"time"
)

const rate = 44100

const connectionHold = 1500 * time.Millisecond

type sound int

const (
	silence sound = iota
	connection
	proposal
)

type Player struct {
	run  func(ctx context.Context, player, file string) error
	hold time.Duration

	mu      sync.Mutex
	held    *time.Timer
	waiting sound
	playing bool
}

func New() *Player {
	return &Player{hold: connectionHold, run: playFile}
}

func (p *Player) Connected() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.held != nil {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(p.hold, func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.held == timer {
			p.held = nil
			p.enqueueLocked(connection)
		}
	})
	p.held = timer
}

func (p *Player) Proposed() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.held != nil {
		p.held.Stop()
		p.held = nil
	}
	p.enqueueLocked(proposal)
}

func (p *Player) Preview(isProposal bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if isProposal {
		p.enqueueLocked(proposal)
	} else {
		p.enqueueLocked(connection)
	}
}

func (p *Player) enqueueLocked(next sound) {
	p.waiting = max(p.waiting, next)
	if !p.playing {
		p.playing = true
		go p.drain()
	}
}

func (p *Player) drain() {
	for {
		p.mu.Lock()
		next := p.waiting
		p.waiting = silence
		p.playing = next != silence
		p.mu.Unlock()
		if next == silence {
			return
		}
		p.play(next)
	}
}

func (p *Player) play(which sound) {
	file, err := os.CreateTemp("", "dotnote-chime-*.wav")
	if err != nil {
		return
	}
	defer os.Remove(file.Name())
	_, err = file.Write(wave(which))
	if closeErr := file.Close(); err != nil || closeErr != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, player := range players {
		if p.run(ctx, player, file.Name()) == nil || ctx.Err() != nil {
			return
		}
	}
}

type note struct{ hz, seconds float64 }

var tunes = map[sound][]note{
	connection: {{659.25, 0.11}, {880, 0.24}},
	proposal:   {{987.77, 0.08}, {0, 0.07}, {987.77, 0.08}, {0, 0.07}, {1318.51, 0.3}},
}

func wave(which sound) []byte {
	var samples []int16
	for _, note := range tunes[which] {
		n := int(note.seconds * rate)
		for i := range n {
			t := float64(i) / rate
			level := math.Min(1, t/0.008) * math.Pow(1-float64(i)/float64(n), 2)
			samples = append(samples, int16(7000*level*math.Sin(2*math.Pi*note.hz*t)))
		}
	}
	var out bytes.Buffer
	size := uint32(len(samples) * 2)
	write := func(values ...any) {
		for _, value := range values {
			_ = binary.Write(&out, binary.LittleEndian, value)
		}
	}
	write([]byte("RIFF"), 36+size, []byte("WAVEfmt "), uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate*2), uint16(2), uint16(16), []byte("data"), size, samples)
	return out.Bytes()
}
