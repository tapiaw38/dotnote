import type { EditorView, KeyBinding } from '@codemirror/view'

export function createLeaveToVim(commands: (view: EditorView) => boolean) {
  return (bindings: readonly KeyBinding[]) =>
    bindings.map((binding) => {
      const { run } = binding
      return run && /^(Enter|Backspace)$/.test(binding.key ?? '')
        ? {
            ...binding,
            run: (view: EditorView) => !commands(view) && run(view),
          }
        : binding
    })
}
