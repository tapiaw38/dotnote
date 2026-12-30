# Agent session notes

The built-in Agent session template separates its agent instructions from the note body and adds the `session` tag. The Dotnote agent skill describes closing and resuming sessions. The MCP server also exposes `close_session` and `resume_session` prompts, without requiring the skill to be installed. Prompts are guidance; normal shared-notebook permissions and proposal approval still apply.

## Manual client compatibility

Connect each client to Dotnote MCP, list the available prompts and request both. Record the client version, how the prompts are presented and whether each can be invoked. Use a temporary profile (`--user-data-dir <tempdir>`) for the check.

| Client | Version | Prompt discovery and presentation | close_session | resume_session | Notes |
| --- | --- | --- | --- | --- | --- |
| Claude Code | Pending | Pending | Pending | Pending | |
| Codex | Pending | Pending | Pending | Pending | |
| Pi | Pending | Pending | Pending | Pending | |
