export const parityCapture = {
  names: ['parity'],
  run: async () => {
    const { runParity } = await import('../parityHooks')
    await runParity()
    return
  },
}
