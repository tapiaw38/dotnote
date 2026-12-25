type MathRenderer = (root: HTMLElement) => void
let loader: Promise<MathRenderer> | undefined
function load() {
  loader ??= import('./mathRenderer').then((module) => module.renderMath)
  return loader
}
export const mathService = {
  async render(root: HTMLElement) {
    if (!root.querySelector('.math[data-tex]')) return
    try {
      const render = await load()
      render(root)
    } catch {
      loader = undefined
    }
  },
}
