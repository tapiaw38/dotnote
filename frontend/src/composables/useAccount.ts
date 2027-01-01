import { storeToRefs } from 'pinia'
import { accountService } from '../services/account/accountService'
import { desktopService } from '../services/desktop/desktopService'
import { useAccountStore } from '../stores/accountStore'
import { useModalStore } from '../stores/modalStore'
import { useUiStore } from '../stores/uiStore'
import { errorCode, errorMessage } from '../utils/errors'

const pause = (seconds: number) =>
  new Promise((resolve) => {
    setTimeout(resolve, seconds * 1000)
  })

export function useAccount() {
  const ui = useUiStore()
  const modal = useModalStore()
  const store = useAccountStore(accountService)()
  const { session, account, busy, waiting, challenge } = storeToRefs(store)

  async function run(task: () => Promise<void>) {
    try {
      await task()
      if (ui.prefsMessage) ui.dismissWarning(ui.prefsMessage)
      ui.prefsMessage = ''
    } catch (error) {
      ui.prefsMessage = errorMessage(error)
      if (!ui.profileSurface) ui.warn(ui.prefsMessage)
      throw error
    }
  }

  async function signIn() {
    ui.prefsMessage = ''
    await run(async () => {
      const started = await store.startSignIn()
      desktopService.openExternal(started.challenge.linkUrl)
      try {
        while (store.stillWaiting(started.token)) {
          await pause(started.challenge.interval)
          if (!store.stillWaiting(started.token)) return
          const signedIn = await store
            .pollSignIn(started.token)
            .catch((error) => {
              if (errorCode(error).startsWith('account:connect')) return false
              throw error
            })
          if (signedIn) return
        }
      } catch (error) {
        await store.cancelSignIn()
        throw error
      }
    })
  }

  return {
    session,
    account,
    busy,
    waiting,
    challenge,
    load: () => run(store.load),
    saveEndpoints: (coreUrl: string) => run(() => store.saveEndpoints(coreUrl)),
    signIn,
    cancelSignIn: () => run(store.cancelSignIn),
    signOut: () => run(store.signOut),
    checkStorage: () =>
      run(async () => {
        await store.checkStorage()
      }),
    openProfile: () => modal.open({ kind: 'preferences', tab: 'profile' }),
  }
}
