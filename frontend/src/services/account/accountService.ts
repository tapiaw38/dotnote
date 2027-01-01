import type {
  AccountSession,
  CloudAccount,
  SignInChallenge,
  SignInPoll,
} from '../../types/account'
import type { account } from '../../../wailsjs/go/models'
import {
  Account,
  CancelSignIn,
  CheckStorage,
  PollSignIn,
  Session,
  SetEndpoints,
  SignOut,
  StartSignIn,
} from '../../../wailsjs/go/wailsadapter/AccountAPI'

const emptyUser = { id: '', email: '', name: '' }

const text = (value: unknown) => (typeof value === 'string' ? value : '')

const toSession = (
  value: account.SessionOutputData | null | undefined,
): AccountSession => ({
  signedIn: value?.signedIn === true,
  user: {
    id: value?.user?.id ?? '',
    email: value?.user?.email ?? '',
    name: value?.user?.name ?? '',
  },
  coreUrl: value?.coreUrl ?? '',
})

const toAccount = (
  value: account.AccountOutputData | null | undefined,
): CloudAccount => ({
  signedIn: value?.signedIn === true,
  user: value?.user ?? emptyUser,
  plan: value?.plan ?? null,
  entitlements: value?.entitlements ?? [],
  subscription: value?.subscription
    ? {
        state: value.subscription.state,
        status: value.subscription.status,
        gateway: value.subscription.gateway,
        accessUntil: text(value.subscription.accessUntil),
      }
    : null,
  trialEndsAt: text(value?.trialEndsAt),
  storage: {
    quotaBytes: value?.storage?.quotaBytes ?? 0,
    usedBytes: value?.storage?.usedBytes ?? 0,
    availableBytes: value?.storage?.availableBytes ?? 0,
  },
  ai: {
    allowanceMicroUsd: value?.ai?.allowanceMicroUsd ?? 0,
    topUpMicroUsd: value?.ai?.topUpMicroUsd ?? 0,
    totalMicroUsd: value?.ai?.totalMicroUsd ?? 0,
    usedMicroUsd: value?.ai?.usedMicroUsd ?? 0,
    remainingMicroUsd: value?.ai?.remainingMicroUsd ?? 0,
    usedPercent: value?.ai?.usedPercent ?? 0,
    nearLimit: value?.ai?.nearLimit === true,
    warningPercent: value?.ai?.warningPercent ?? 0,
  },
})

export const accountService = {
  session: async (): Promise<AccountSession> =>
    toSession((await Session())?.data),
  account: async (): Promise<CloudAccount> =>
    toAccount((await Account())?.data),
  startSignIn: async (): Promise<SignInChallenge> => {
    const data = (await StartSignIn())?.data
    return {
      userCode: data?.userCode ?? '',
      linkUrl: data?.linkUrl ?? '',
      interval: data?.interval && data.interval > 0 ? data.interval : 5,
    }
  },
  pollSignIn: async (): Promise<SignInPoll> => {
    const data = (await PollSignIn())?.data
    return {
      pending: data?.pending === true,
      signedIn: data?.signedIn === true,
      user: data?.user ?? emptyUser,
      coreUrl: data?.coreUrl ?? '',
    }
  },
  cancelSignIn: async (): Promise<AccountSession> =>
    toSession((await CancelSignIn())?.data),
  signOut: async (): Promise<AccountSession> =>
    toSession((await SignOut())?.data),
  setEndpoints: async (coreUrl: string) =>
    (await SetEndpoints({ coreUrl })).data,
  checkStorage: async (): Promise<boolean> =>
    (await CheckStorage())?.data?.ready === true,
}

export type AccountService = typeof accountService
