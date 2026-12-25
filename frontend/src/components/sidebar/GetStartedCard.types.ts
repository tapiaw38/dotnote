export type GuideGoal = {
  id: string
  title: string
}

export type GetStartedCardProps = {
  goals: GuideGoal[]
  completed: string[]
}

export type GetStartedCardEmits = {
  hide: []
  open: []
  goal: [id: string]
}
