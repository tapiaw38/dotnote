export type AccountIdentity = {
  id: string
  email: string
  name: string
}

export type AccountSession = {
  signedIn: boolean
  user: AccountIdentity
  coreUrl: string
}

export type SignInChallenge = {
  userCode: string
  linkUrl: string
  interval: number
}

export type SignInPoll = {
  pending: boolean
  signedIn: boolean
  user: AccountIdentity
  coreUrl: string
}

export type AccountPlan = {
  code: string
  name: string
}

export type AccountSubscription = {
  state: string
  status: string
  gateway: string
  accessUntil: string
}

export type AccountStorage = {
  quotaBytes: number
  usedBytes: number
  availableBytes: number
}

export type AccountAiUsage = {
  allowanceMicroUsd: number
  topUpMicroUsd: number
  totalMicroUsd: number
  usedMicroUsd: number
  remainingMicroUsd: number
  usedPercent: number
  nearLimit: boolean
  warningPercent: number
}

export type CloudAccount = {
  signedIn: boolean
  user: AccountIdentity
  plan: AccountPlan | null
  entitlements: string[]
  subscription: AccountSubscription | null
  trialEndsAt: string
  storage: AccountStorage
  ai: AccountAiUsage
}
