package agentunix

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/unixsocket"
	"dotnote/internal/usecases/agent"
)

const (
	maxRequest = 512 << 10
	readBuffer = 4096
)

var errRequestTooLarge = errors.New("request too large")

type Server struct {
	path     string
	usecases agent.Usecases
	mu       sync.Mutex
	listener *net.UnixListener
	clients  map[*net.UnixConn]bool
}

func New(profile string) *Server {
	return &Server{path: SocketPath(profile), clients: map[*net.UnixConn]bool{}}
}
func SocketPath(profile string) string {
	return unixsocket.ProfilePath(profile, "agent-bridge", "mcp.sock")
}
func (s *Server) SetUsecases(usecases agent.Usecases) { s.usecases = usecases }
func (s *Server) Path() string                        { return s.path }
func (s *Server) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener != nil {
		return nil
	}
	if len(s.path) >= unixsocket.MaxPathLength {
		return apperrors.NewApplicationError(mappings.AgentSocketPathInvalidError, nil)
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return apperrors.NewApplicationError(mappings.AgentSocketPrivateForbiddenError, nil)
	}
	if !unixsocket.OwnedByUser(info) {
		return apperrors.NewApplicationError(mappings.AgentSocketPrivateForbiddenError, nil)
	}
	if err = os.Chmod(dir, 0700); err != nil {
		return err
	}
	if err = unixsocket.RemoveStale(s.path); err != nil {
		return err
	}
	addr := &net.UnixAddr{Name: s.path, Net: "unix"}
	listener, err := net.ListenUnix("unix", addr)
	if err != nil {
		return err
	}
	if err = os.Chmod(s.path, 0600); err != nil {
		listener.Close()
		_ = os.Remove(s.path)
		return err
	}
	s.listener = listener
	go s.accept(listener)
	return nil
}
func (s *Server) accept(l *net.UnixListener) {
	for {
		conn, err := l.AcceptUnix()
		if err != nil {
			return
		}
		s.mu.Lock()
		if s.listener != l || len(s.clients) >= 12 {
			s.mu.Unlock()
			_ = conn.Close()
			continue
		}
		s.clients[conn] = true
		s.mu.Unlock()
		go s.handle(conn)
	}
}
func (s *Server) handle(conn *net.UnixConn) {
	ctx := context.Background()
	opened, openErr := s.usecases.OpenSession.Execute(ctx, agent.OpenSessionInput{})
	if openErr != nil {
		_ = conn.Close()
		return
	}
	id := opened.Data
	defer func() {
		_ = conn.Close()
		s.mu.Lock()
		delete(s.clients, conn)
		s.mu.Unlock()
		if _, err := s.usecases.CloseSession.Execute(ctx, agent.CloseSessionInput{SessionID: id}); err != nil {
			err.Log(ctx)
		}
	}()
	reader := bufio.NewReaderSize(conn, readBuffer)
	encoder := json.NewEncoder(conn)
	for {
		line, readErr := readRequest(reader)
		if errors.Is(readErr, errRequestTooLarge) {
			if encoder.Encode(map[string]any{"id": nil, "error": mappings.AgentRequestSizeInvalidError.Message}) != nil {
				return
			}
			continue
		}
		if readErr != nil {
			return
		}
		var req struct {
			ID    any            `json:"id"`
			Tool  string         `json:"tool"`
			Input map[string]any `json:"input"`
		}
		if err := json.Unmarshal(line, &req); err != nil {
			_ = encoder.Encode(map[string]any{"id": nil, "error": mappings.AgentRequestShapeInvalidError.Message})
			continue
		}
		if req.Input == nil {
			req.Input = map[string]any{}
		}
		output, err := s.usecases.CallTool.Execute(ctx, agent.CallToolInput{SessionID: id, Tool: req.Tool, Arguments: req.Input})
		response := map[string]any{"id": req.ID}
		if err != nil {
			err.AddExtraFields(map[string]any{"tool": req.Tool}).Log(ctx)
			response["error"] = err.Message()
		} else {
			response["result"] = output.Data
		}
		if encoder.Encode(response) != nil {
			return
		}
	}
}

func readRequest(reader *bufio.Reader) ([]byte, error) {
	var line []byte
	tooLarge := false
	for {
		part, err := reader.ReadSlice('\n')
		if tooLarge = tooLarge || len(line)+len(part) > maxRequest; tooLarge {
			line = nil
		} else {
			line = append(line, part...)
		}
		switch {
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case err != nil:
			return nil, err
		case tooLarge:
			return nil, errRequestTooLarge
		}
		return line, nil
	}
}

func (s *Server) Stop() {
	s.mu.Lock()
	l := s.listener
	s.listener = nil
	clients := make([]*net.UnixConn, 0, len(s.clients))
	for c := range s.clients {
		clients = append(clients, c)
	}
	s.mu.Unlock()
	if l != nil {
		_ = l.Close()
	}
	for _, c := range clients {
		_ = c.Close()
	}
	_ = os.Remove(s.path)
}
func (s *Server) Run(ctx context.Context) error {
	if err := s.Start(); err != nil {
		return err
	}
	<-ctx.Done()
	s.Stop()
	return nil
}
