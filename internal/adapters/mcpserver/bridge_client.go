package mcpserver

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"time"
)

const (
	dialTimeout  = 2 * time.Second
	callTimeout  = 8 * time.Second
	probeTimeout = time.Millisecond
	readBuffer   = 512 << 10
)

var (
	errUnavailable = errors.New("Dotnote is unavailable. Open Dotnote and enable the agent bridge in Preferences → Integrations.")
	errSlow        = errors.New("Dotnote did not respond. Try again.")
	errInvalid     = errors.New("Dotnote returned an invalid response. Try again.")
	errUnknown     = errors.New("Dotnote did not confirm the result, so the change may or may not have been applied. Do not repeat it yet: check with list_notebooks, search_notes or read_note first, and ask the user whether a proposal is already waiting in Dotnote.")
)

var readOnlyTools = map[string]bool{
	"hello": true, "capabilities": true, "list_notebooks": true, "search_notes": true,
	"read_note": true, "read_backlinks": true, "read_attachment": true, "list_templates": true, "proposal_status": true,
}

type (
	bridgeClient struct {
		mu      sync.Mutex
		path    string
		timeout time.Duration
		greet   func(map[string]any)
		conn    net.Conn
		reader  *bufio.Reader
		next    int64
	}

	bridgeResponse struct {
		ID     *int64 `json:"id"`
		Result any    `json:"result"`
		Error  string `json:"error"`
	}
)

func (c *bridgeClient) open() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.dial()
}

func (c *bridgeClient) close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.drop()
}

func (c *bridgeClient) ready(ctx context.Context, hello map[string]any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prepare(ctx, hello)
}

func (c *bridgeClient) call(ctx context.Context, hello map[string]any, tool string, input map[string]any) (any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.prepare(ctx, hello); err != nil {
		return nil, err
	}
	return c.exchange(ctx, tool, input)
}

func (c *bridgeClient) prepare(ctx context.Context, hello map[string]any) error {
	if c.conn != nil && !c.alive() {
		c.drop()
	}
	if c.conn == nil {
		if err := c.dial(); err != nil {
			return err
		}
	}
	if c.next > 0 {
		return nil
	}
	result, err := c.exchange(ctx, "hello", hello)
	if err != nil {
		c.drop()
		return err
	}
	if welcome, ok := result.(map[string]any); ok && c.greet != nil {
		c.greet(welcome)
	}
	return nil
}

func (c *bridgeClient) dial() error {
	conn, err := net.DialTimeout("unix", c.path, dialTimeout)
	if err != nil {
		return errUnavailable
	}
	c.conn, c.reader, c.next = conn, bufio.NewReaderSize(conn, readBuffer), 0
	return nil
}

func (c *bridgeClient) drop() {
	if c.conn != nil {
		_ = c.conn.Close()
	}
	c.conn, c.reader, c.next = nil, nil, 0
}

func (c *bridgeClient) alive() bool {
	_ = c.conn.SetReadDeadline(time.Now().Add(probeTimeout))
	_, err := c.reader.Peek(1)
	return timedOut(err)
}

func (c *bridgeClient) exchange(ctx context.Context, tool string, input map[string]any) (any, error) {
	id := c.next + 1
	data, err := json.Marshal(map[string]any{"id": id, "tool": tool, "input": input})
	if err != nil {
		return nil, err
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(c.timeout)
	}
	_ = c.conn.SetDeadline(deadline)
	c.next = id
	if sent, err := c.conn.Write(append(data, '\n')); err != nil {
		c.drop()
		if sent == 0 {
			return nil, readError(err)
		}
		return nil, outcomeError(tool, readError(err))
	}
	line, err := c.reader.ReadBytes('\n')
	if err != nil {
		c.drop()
		return nil, outcomeError(tool, readError(err))
	}
	var response bridgeResponse
	if json.Unmarshal(line, &response) != nil || !response.answers(id) {
		c.drop()
		return nil, outcomeError(tool, errInvalid)
	}
	if response.Error != "" {
		return nil, errors.New(response.Error)
	}
	return response.Result, nil
}

func (r bridgeResponse) answers(id int64) bool {
	if r.ID == nil {
		return r.Error != ""
	}
	return *r.ID == id
}

func outcomeError(tool string, err error) error {
	if readOnlyTools[tool] {
		return err
	}
	return errUnknown
}

func readError(err error) error {
	if timedOut(err) {
		return errSlow
	}
	return errUnavailable
}

func timedOut(err error) bool {
	var network net.Error
	return errors.As(err, &network) && network.Timeout()
}
