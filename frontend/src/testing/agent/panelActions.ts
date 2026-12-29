import type { useModalStore } from '../../stores/modalStore'
import { buttonByText, click, q, qa, text, until } from './dom'

export function panelActions(modal: ReturnType<typeof useModalStore>) {
  const rowFor = (title: string) =>
    qa('#noteList .note-item').find((item) =>
      item.querySelector('.note-item-title')?.textContent?.includes(title),
    )
  const openPrefs = async () => {
    modal.open({ kind: 'preferences', tab: 'integrations' })
    await until(() => Boolean(q('#enableAgent')))
  }
  const closePrefs = async () => {
    click('#closeSettings')
    await until(() => !q('#settingsDialog'))
  }
  const openQueue = async () => {
    click('#agentReview')
    return until(() => text('#workspaceTitle') === 'Agent proposals')
  }
  const reviewFirst = async () => {
    click(buttonByText('Review'))
    return until(() => text('#workspaceTitle') === 'Review agent proposal')
  }
  const acceptFirst = async () => {
    if (!(await openQueue())) return 'queue did not open'
    if (!(await reviewFirst())) return 'review did not open'
    click(buttonByText('Accept change'))
    const closed = await until(() => !q('#workspaceDialog'))
    return closed || `still open: ${text('#workspaceContent')}`
  }
  return { rowFor, openPrefs, closePrefs, openQueue, reviewFirst, acceptFirst }
}
