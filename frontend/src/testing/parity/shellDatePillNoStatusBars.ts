import { q, text } from './dom'

export const shellDatePillNoStatusBars = {
  name: 'shell: date pill, no status bars',
  run: async () =>
    text('#sortNote').trim() === 'Date Updated ↓' &&
    (q('.editor-foot')?.offsetHeight ?? 0) === 0,
}
