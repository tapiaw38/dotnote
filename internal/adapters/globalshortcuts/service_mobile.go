//go:build android || ios

package globalshortcuts

import (
	"context"
	"strings"
)

func quoteArgument(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

type Service struct {
	profile string
	status  Status
}

func New(profile string) *Service {
	return &Service{profile: profile, status: fallbackStatus(profile, "System-wide shortcuts are unavailable.")}
}

func (s *Service) Status() Status { return s.status }

func (s *Service) Register(context.Context, string, string) (Status, error) {
	return s.status, nil
}

func (s *Service) SetHandlers(func(), func()) {}

func (s *Service) Close() {}
