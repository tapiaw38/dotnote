import { text, click, until } from './dom'

export const notesCreatingANoteMovesOnboardingTo = {
  name: 'notes: creating a note moves onboarding to 25%',
  run: async () => {
    click('#newNote')
    return until(() => text('#guideProgress') === '25%')
  },
}
