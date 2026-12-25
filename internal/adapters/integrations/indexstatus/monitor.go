package indexstatus

import "sync"

//go:generate mockgen -source=monitor.go -destination=mocks/monitor_mock.go -package=mocks

type (
	Monitor interface {
		Report(string)
		Message() string
		SetListener(func(string))
	}

	monitor struct {
		mu       sync.Mutex
		message  string
		listener func(string)
	}
)

func NewMonitor() Monitor {
	return &monitor{}
}

func (m *monitor) Report(message string) {
	m.mu.Lock()
	listener, changed := m.listener, m.message != message
	m.message = message
	m.mu.Unlock()
	if changed && listener != nil {
		listener(message)
	}
}

func (m *monitor) Message() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.message
}

func (m *monitor) SetListener(listener func(string)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listener = listener
}
