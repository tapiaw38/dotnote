package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var toolOrder = map[string]int{
	"list_notebooks":           0,
	"search_notes":             1,
	"read_note":                2,
	"read_backlinks":           3,
	"read_attachment":          4,
	"list_templates":           5,
	"propose_create_note":      6,
	"propose_patch_note":       7,
	"propose_set_note_status":  8,
	"propose_set_task_checked": 9,
	"propose_create_notebook":  10,
	"create_note":              11,
	"update_note":              12,
	"add_attachment":           13,
	"move_note":                14,
	"trash_note":               15,
	"set_note_tags":            16,
	"set_note_status":          17,
	"create_notebook":          18,
	"sync_note":                19,
	"propose_link_folder":      20,
	"proposal_status":          21,
}

var directToolNames = map[string]bool{
	"create_note": true, "update_note": true, "move_note": true,
	"trash_note": true, "set_note_tags": true, "set_note_status": true,
	"add_attachment": true, "create_notebook": true,
}

type orderedToolTransport struct {
	mcp.Transport
	allowDirect func() bool
}

func (t *orderedToolTransport) Connect(ctx context.Context) (mcp.Connection, error) {
	connection, err := t.Transport.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &orderedToolConnection{Connection: connection, requests: make(map[string]string), allowDirect: t.allowDirect}, nil
}

func (t *orderedToolTransport) SupportsProtocolVersion(version string) bool {
	if supporter, ok := t.Transport.(mcp.ProtocolVersionSupporter); ok {
		return supporter.SupportsProtocolVersion(version)
	}
	return true
}

type orderedToolConnection struct {
	mcp.Connection
	mu          sync.Mutex
	requests    map[string]string
	allowDirect func() bool
}

func (c *orderedToolConnection) Read(ctx context.Context) (jsonrpc.Message, error) {
	message, err := c.Connection.Read(ctx)
	if err != nil {
		return nil, err
	}
	if request, ok := message.(*jsonrpc.Request); ok && request.Method == "tools/list" && request.ID.IsValid() {
		c.mu.Lock()
		c.requests[idKey(request.ID)] = request.Method
		c.mu.Unlock()
	}
	return message, nil
}

func (c *orderedToolConnection) Write(ctx context.Context, message jsonrpc.Message) error {
	response, ok := message.(*jsonrpc.Response)
	if ok && response.ID.IsValid() {
		key := idKey(response.ID)
		c.mu.Lock()
		method, found := c.requests[key]
		delete(c.requests, key)
		c.mu.Unlock()
		if found && method == "tools/list" && response.Error == nil {
			allow := true
			if c.allowDirect != nil {
				allow = c.allowDirect()
			}
			if err := orderTools(response, allow); err != nil {
				return err
			}
		}
	}
	return c.Connection.Write(ctx, message)
}

func idKey(id jsonrpc.ID) string { return fmt.Sprintf("%T:%v", id.Raw(), id.Raw()) }

func orderTools(response *jsonrpc.Response, allowDirect bool) error {
	var result map[string]json.RawMessage
	if err := json.Unmarshal(response.Result, &result); err != nil {
		return err
	}
	var tools []*mcp.Tool
	if err := json.Unmarshal(result["tools"], &tools); err != nil {
		return err
	}
	if !allowDirect {
		filtered := tools[:0]
		for _, t := range tools {
			if !directToolNames[t.Name] {
				filtered = append(filtered, t)
			}
		}
		tools = filtered
	}
	sort.SliceStable(tools, func(i, j int) bool {
		left, leftOK := toolOrder[tools[i].Name]
		right, rightOK := toolOrder[tools[j].Name]
		if leftOK != rightOK {
			return leftOK
		}
		if !leftOK {
			return tools[i].Name < tools[j].Name
		}
		return left < right
	})
	encoded, err := json.Marshal(tools)
	if err != nil {
		return err
	}
	result["tools"] = encoded
	response.Result, err = json.Marshal(result)
	return err
}
