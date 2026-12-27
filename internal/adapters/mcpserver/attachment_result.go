package mcpserver

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type attachmentResultData struct {
	Name     string `json:"name"`
	MIMEType string `json:"mimeType"`
	Size     int    `json:"size"`
	Kind     string `json:"kind"`
	Data     []byte `json:"data"`
}

func attachmentResult(result any) (*mcp.CallToolResult, error) {
	raw, err := json.Marshal(result)
	if err != nil {
		return toolError(errInvalid), nil
	}
	var attachment attachmentResultData
	if json.Unmarshal(raw, &attachment) != nil || attachment.Name == "" || attachment.MIMEType == "" || attachment.Size < 1 || attachment.Size > 5<<20 {
		return toolError(errInvalid), nil
	}
	metadata, err := json.Marshal(struct {
		Name     string `json:"name"`
		MIMEType string `json:"mimeType"`
		Size     int    `json:"size"`
	}{Name: attachment.Name, MIMEType: attachment.MIMEType, Size: attachment.Size})
	if err != nil {
		return toolError(errInvalid), nil
	}
	info := &mcp.TextContent{Text: string(metadata)}
	switch attachment.Kind {
	case "image":
		if len(attachment.Data) != attachment.Size || !isAttachmentImageType(attachment.MIMEType) {
			return toolError(errInvalid), nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.ImageContent{MIMEType: attachment.MIMEType, Data: attachment.Data}, info}}, nil
	case "text":
		if len(attachment.Data) != attachment.Size || !utf8.Valid(attachment.Data) || !strings.HasPrefix(attachment.MIMEType, "text/") {
			return toolError(errInvalid), nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(attachment.Data)}, info}}, nil
	case "metadata":
		if len(attachment.Data) != 0 {
			return toolError(errInvalid), nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{info}}, nil
	default:
		return toolError(errInvalid), nil
	}
}

func isAttachmentImageType(mime string) bool {
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return true
	}
	return false
}
