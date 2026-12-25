import type * as VimModule from '@replit/codemirror-vim'

export function parseAppEx(value: string) {
  const match =
    /^\s*(w|write|n|next|prev|p|preview|side|side-by-side|cmd)(?:\s+(.*))?\s*$/.exec(
      value,
    )
  return match ? { command: match[1], args: match[2] ?? '' } : null
}

export function installMappedEx(
  module: typeof VimModule,
  execute?: (command: string, args: string) => void,
) {
  const vim = module.Vim
  const original = vim.handleKey
  let pending: { cm: Parameters<typeof original>[0]; text: string } | undefined
  const wrapped: typeof original = function (cm, key, origin) {
    if (origin === 'mapping') {
      if (
        !pending &&
        key === ':' &&
        !cm.state.vim?.insertMode &&
        !cm.state.vim?.inputState.operator &&
        !cm.state.vim?.inputState.keyBuffer.length
      ) {
        pending = { cm, text: '' }
        const request = pending
        queueMicrotask(() => {
          if (pending !== request) return
          pending = undefined
          original.call(vim, cm, ':', 'mapping')
          const input = cm
            .getWrapperElement()
            .querySelector<HTMLInputElement>('.cm-vim-panel input')
          if (input && request.text) {
            input.value = request.text
            input.dispatchEvent(new Event('input', { bubbles: true }))
          }
        })
        return true
      }
      if (pending && pending.cm === cm) {
        if (key.toLowerCase() === '<cr>') {
          const input = pending.text
          pending = undefined
          const app = parseAppEx(input)
          if (app) execute?.(app.command, app.args)
          else if (cm.state.vim)
            vim.handleEx(cm as Parameters<typeof vim.handleEx>[0], input)
        } else if (key.toLowerCase() === '<space>') pending.text += ' '
        else if (key.toLowerCase() === '<esc>') pending = undefined
        else pending.text += key
        return true
      }
    }
    if (pending) pending = undefined
    return original.call(vim, cm, key, origin)
  }
  vim.handleKey = wrapped
  return () => {
    pending = undefined
    if (vim.handleKey === wrapped) vim.handleKey = original
  }
}
