import { offByDefaultNoActivityPanelNo } from './offByDefaultNoActivityPanelNo'
import { enableWithOneNotebookAndProposals } from './enableWithOneNotebookAndProposals'
import { enabledWithoutClientsShowsAnIdlePanel } from './enabledWithoutClientsShowsAnIdlePanel'
import { connectedClientShownWithIconAndRead } from './connectedClientShownWithIconAndRead'
import { pendingProposalQueueVisibleWhileCollapsed } from './pendingProposalQueueVisibleWhileCollapsed'
import { listAndReviewShowBeforeAfter } from './listAndReviewShowBeforeAfter'
import { staleProposalRefusedAfterALocalEdit } from './staleProposalRefusedAfterALocalEdit'
import { rejectingReturnsToTheQueue } from './rejectingReturnsToTheQueue'
import { acceptAppliesThePatchToTheOpen } from './acceptAppliesThePatchToTheOpen'
import { acceptTaskCheckAndNewNote } from './acceptTaskCheckAndNewNote'
import { acceptStatusChange } from './acceptStatusChange'
import { panelResizesWithTheKeyboardAndPersists } from './panelResizesWithTheKeyboardAndPersists'
import { pointerDragResizesThePanel } from './pointerDragResizesThePanel'
import { restoredSameAccessNoConnectionsOrProposals } from './restoredSameAccessNoConnectionsOrProposals'
import { reconnectedClientKeepsThePersistedPanelHeight } from './reconnectedClientKeepsThePersistedPanelHeight'
import { disableRemovesThePanelAndTheSocket } from './disableRemovesThePanelAndTheSocket'
export const firstLaunch = [
  offByDefaultNoActivityPanelNo,
  enableWithOneNotebookAndProposals,
  enabledWithoutClientsShowsAnIdlePanel,
  connectedClientShownWithIconAndRead,
  pendingProposalQueueVisibleWhileCollapsed,
  listAndReviewShowBeforeAfter,
  staleProposalRefusedAfterALocalEdit,
  rejectingReturnsToTheQueue,
  acceptAppliesThePatchToTheOpen,
  acceptTaskCheckAndNewNote,
  acceptStatusChange,
  panelResizesWithTheKeyboardAndPersists,
  pointerDragResizesThePanel,
]

export const restored = [
  restoredSameAccessNoConnectionsOrProposals,
  reconnectedClientKeepsThePersistedPanelHeight,
  disableRemovesThePanelAndTheSocket,
]
