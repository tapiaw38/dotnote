package capturesocket

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"

	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/unixsocket"
	"dotnote/internal/usecases/capture"
)

type Host struct {
	usecases capture.Usecases
	socket   string
	notebook func() *string
	onSaved  func(capture.SaveQuickNoteOutput)
	mu       sync.Mutex
	listener *net.UnixListener
	clients  map[*net.UnixConn]bool
	closed   bool
}

func NewHost(profile string, usecases capture.Usecases, notebook func() *string, onSaved func(capture.SaveQuickNoteOutput)) *Host {
	return &Host{usecases: usecases, socket: socketPath(profile), notebook: notebook, onSaved: onSaved, clients: map[*net.UnixConn]bool{}}
}

func (h *Host) Path() string { return h.socket }

func privateDirectory(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || !unixsocket.OwnedByUser(info) {
		return errors.New("capture directory is not private")
	}
	return os.Chmod(dir, 0o700)
}

func (h *Host) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.listener != nil {
		return nil
	}
	if err := privateDirectory(filepath.Dir(h.socket)); err != nil {
		return err
	}
	if err := unixsocket.RemoveStale(h.socket); err != nil {
		return err
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: h.socket, Net: "unix"})
	if err != nil {
		return err
	}
	if err := os.Chmod(h.socket, 0o600); err != nil {
		_ = listener.Close()
		_ = os.Remove(h.socket)
		return err
	}
	h.listener = listener
	go h.accept(listener)
	return nil
}

func (h *Host) accept(listener *net.UnixListener) {
	for {
		connection, err := listener.AcceptUnix()
		if err != nil {
			return
		}
		h.mu.Lock()
		if h.listener != listener || h.closed {
			h.mu.Unlock()
			_ = connection.Close()
			continue
		}
		h.clients[connection] = true
		h.mu.Unlock()
		go h.handle(connection)
	}
}

func (h *Host) handle(connection *net.UnixConn) {
	defer func() {
		_ = connection.Close()
		h.mu.Lock()
		delete(h.clients, connection)
		h.mu.Unlock()
	}()
	scanner := bufio.NewScanner(connection)
	scanner.Buffer(make([]byte, 4096), maxRequest)
	encoder := json.NewEncoder(connection)
	for scanner.Scan() {
		if encoder.Encode(h.reply(context.Background(), scanner.Bytes())) != nil {
			return
		}
	}
}

func (h *Host) selectedNotebook() *string {
	if h.notebook == nil {
		return nil
	}
	return h.notebook()
}

func (h *Host) reply(ctx context.Context, raw []byte) response[any] {
	var message request
	if err := json.Unmarshal(raw, &message); err != nil {
		return response[any]{Error: mappings.RequestInvalidError.Message}
	}
	switch message.Action {
	case actionContext:
		return response[any]{Result: contextResult{NotebookID: h.selectedNotebook()}}
	case actionSave:
		output, err := h.usecases.SaveQuickNote.Execute(ctx, capture.SaveQuickNoteInput{Title: message.Title, Body: message.Body, NotebookID: h.selectedNotebook()})
		if err != nil {
			err.Log(ctx)
			return response[any]{Error: err.Message()}
		}
		if output.Data.Created && h.onSaved != nil {
			h.onSaved(*output)
		}
		return response[any]{Result: output.Data}
	}
	return response[any]{Error: mappings.CaptureActionInvalidError.Message}
}

func (h *Host) Stop() {
	h.mu.Lock()
	h.closed = true
	listener := h.listener
	h.listener = nil
	clients := h.clients
	h.clients = map[*net.UnixConn]bool{}
	h.mu.Unlock()
	if listener != nil {
		_ = listener.Close()
	}
	for connection := range clients {
		_ = connection.Close()
	}
	_ = os.Remove(h.socket)
}
