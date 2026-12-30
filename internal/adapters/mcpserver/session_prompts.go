package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerSessionPrompts(server *mcp.Server) {
	prompts := []struct {
		name        string
		description string
		text        string
	}{
		{
			name:        "close_session",
			description: "Save a concise session handoff in Dotnote.",
			text:        "Close this session in Dotnote only if there is work worth preserving. Ask which shared sessions notebook to use if unknown. Create or update one note for this session, using the Agent session template and the session tag. Record the repository and branch explicitly, the current state, completed work, decisions, verification and results, unverified work, remaining tasks and concrete steps to resume. Do not include secrets or personal data. Respect proposal approval and do not claim a pending proposal was saved.",
		},
		{
			name:        "resume_session",
			description: "Find and resume the latest session for a project.",
			text:        "Before changing anything, search shared Dotnote notes for the latest session note for this project, read it and summarize where the work stands. Distinguish verified facts from unverified work. If the project or sessions notebook is unclear, ask instead of guessing. When closing, keep one note per session, update an existing note instead of duplicating it, use the session tag, exclude secrets and personal data, and do not create a note if nothing is worth preserving.",
		},
	}
	for _, prompt := range prompts {
		server.AddPrompt(&mcp.Prompt{Name: prompt.name, Description: prompt.description}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			return &mcp.GetPromptResult{Description: prompt.description, Messages: []*mcp.PromptMessage{{Role: "user", Content: &mcp.TextContent{Text: prompt.text}}}}, nil
		})
	}
}
