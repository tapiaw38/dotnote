import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { AccountService } from '../services/account/accountService'
import type {
  AccountSession,
  CloudAccount,
  SignInChallenge,
} from '../types/account'

const emptyAccount = (): CloudAccount => ({
  signedIn: false,
  user: { id: '', email: '', name: '' },
  plan: null,
  entitlements: [],
  subscription: null,
  trialEndsAt: '',
  storage: { quotaBytes: 0, usedBytes: 0, availableBytes: 0 },
  ai: {
    allowanceMicroUsd: 0,
    topUpMicroUsd: 0,
    totalMicroUsd: 0,
    usedMicroUsd: 0,
    remainingMicroUsd: 0,
    usedPercent: 0,
    nearLimit: false,
    warningPercent: 0,
  },
})

export const useAccountStore = (service: AccountService) =>
  defineStore('account', () => {
    const session = ref<AccountSession>({
      signedIn: false,
      user: { id: '', email: '', name: '' },
      coreUrl: '',
    })
    const account = ref<CloudAccount>(emptyAccount())
    const busy = ref(false)
    const waiting = ref(false)
    const challenge = ref<SignInChallenge | null>(null)
    const waitId = ref(0)

    async function load() {
      session.value = await service.session()
      if (!session.value.signedIn) {
        account.value = emptyAccount()
        return
      }
      try {
        account.value = await service.account()
      } catch (error) {
        session.value = await service.session()
        account.value = emptyAccount()
        throw error
      }
    }

    async function saveEndpoints(coreUrl: string) {
      const saved = await service.setEndpoints(coreUrl)
      session.value = await service.session()
      session.value = { ...session.value, coreUrl: saved.coreUrl }
      if (!session.value.signedIn) account.value = emptyAccount()
    }

    async function startSignIn() {
      busy.value = true
      try {
        const started = await service.startSignIn()
        waitId.value += 1
        challenge.value = started
        waiting.value = true
        return { challenge: started, token: waitId.value }
      } finally {
        busy.value = false
      }
    }

    function stillWaiting(token: number) {
      return waiting.value && waitId.value === token
    }

    async function pollSignIn(token: number) {
      if (!stillWaiting(token)) return false
      const poll = await service.pollSignIn()
      if (!stillWaiting(token)) return false
      if (poll.pending) return false
      session.value = {
        signedIn: poll.signedIn,
        user: poll.user,
        coreUrl: poll.coreUrl,
      }
      waiting.value = false
      challenge.value = null
      account.value = await service.account()
      return true
    }

    async function cancelSignIn() {
      waitId.value += 1
      waiting.value = false
      challenge.value = null
      session.value = await service.cancelSignIn()
    }

    async function signOut() {
      busy.value = true
      try {
        waitId.value += 1
        waiting.value = false
        challenge.value = null
        session.value = await service.signOut()
        account.value = emptyAccount()
      } finally {
        busy.value = false
      }
    }

    return {
      session,
      account,
      busy,
      waiting,
      challenge,
      load,
      saveEndpoints,
      startSignIn,
      stillWaiting,
      pollSignIn,
      cancelSignIn,
      signOut,
      checkStorage: () => service.checkStorage(),
    }
  })
