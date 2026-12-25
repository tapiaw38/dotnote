package domain

const (
	DefaultLocalAPIPort = 19840
	minLocalAPIPort     = 1024
	maxLocalAPIPort     = 65535
)

type LocalAPISettings struct {
	Enabled  bool
	Port     int
	ReadOnly bool
}

func (s LocalAPISettings) ValidPort() bool {
	return s.Port >= minLocalAPIPort && s.Port <= maxLocalAPIPort
}

func (s *LocalAPISettings) Normalize() {
	if !s.ValidPort() {
		s.Port = DefaultLocalAPIPort
	}
}
