package commandsocket

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/platform/unixsocket"
)

type Host struct {
	path     string
	handler  commandclient.Client
	mu       sync.Mutex
	listener *net.UnixListener
	clients  map[*net.UnixConn]struct{}
	wg       sync.WaitGroup
}

func NewHost(profile string, handler commandclient.Client) *Host {
	return &Host{path: unixsocket.ProfilePath(profile, "commands.sock"), handler: handler, clients: map[*net.UnixConn]struct{}{}}
}

func (h *Host) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.listener != nil {
		return nil
	}
	dir := filepath.Dir(h.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || !unixsocket.OwnedByUser(info) {
		return errors.New("command socket directory is not private")
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	if err := unixsocket.RemoveStale(h.path); err != nil {
		return err
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: h.path, Net: "unix"})
	if err != nil {
		return err
	}
	if err := os.Chmod(h.path, 0o600); err != nil {
		listener.Close()
		return err
	}
	h.listener = listener
	h.wg.Add(1)
	go h.accept(listener)
	return nil
}

func (h *Host) accept(listener *net.UnixListener) {
	defer h.wg.Done()
	for {
		connection, err := listener.AcceptUnix()
		if err != nil {
			return
		}
		h.mu.Lock()
		if h.listener != listener {
			h.mu.Unlock()
			connection.Close()
			continue
		}
		h.clients[connection] = struct{}{}
		h.wg.Add(1)
		h.mu.Unlock()
		go h.handle(connection)
	}
}

func (h *Host) Stop() {
	h.mu.Lock()
	listener := h.listener
	h.listener = nil
	if listener != nil {
		_ = listener.Close()
	}
	for connection := range h.clients {
		_ = connection.Close()
	}
	h.mu.Unlock()
	h.wg.Wait()
}

func (h *Host) handle(connection *net.UnixConn) {
	defer h.wg.Done()
	defer func() {
		connection.Close()
		h.mu.Lock()
		delete(h.clients, connection)
		h.mu.Unlock()
	}()
	_ = connection.SetDeadline(time.Now().Add(30 * time.Second))
	var request commandclient.Request
	if err := json.NewDecoder(&limitedReader{reader: connection, remaining: 16 << 20}).Decode(&request); err != nil {
		if errors.Is(err, errRequestTooLarge) {
			_ = json.NewEncoder(connection).Encode(commandclient.Response{Error: errRequestTooLarge.Error()})
		}
		return
	}
	response, err := h.handler.Call(connectionContext(), request)
	if err == nil {
		encoder := json.NewEncoder(connection)
		encoder.SetEscapeHTML(false)
		_ = encoder.Encode(response)
	}
}
