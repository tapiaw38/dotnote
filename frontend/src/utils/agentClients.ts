const clients: [RegExp, string, string?][] = [
  [/claude/i, 'Claude Code', '#cc7c5e'],
  [/codex/i, 'Codex'],
  [/gemini/i, 'Gemini CLI', '#6f9cf7'],
  [/cursor/i, 'Cursor'],
  [/opencode/i, 'OpenCode'],
  [/antigravity/i, 'Antigravity', '#6f9cf7'],
]

export const agentClientName = (name: string) =>
  clients.find(([pattern]) => pattern.test(name))?.[1] ?? name

export const agentClientColor = (name: string) =>
  clients.find(([pattern]) => pattern.test(name))?.[2]

export function agentAgo(at: number, now: number) {
  const seconds = Math.max(0, (now - at) / 1000)
  if (seconds < 60) return 'now'
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m`
  if (seconds < 86400) return `${Math.floor(seconds / 3600)}h`
  return `${Math.floor(seconds / 86400)}d`
}
