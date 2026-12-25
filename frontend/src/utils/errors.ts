export const unexpectedErrorMessage = 'An unexpected error occurred.'

export class UserError extends Error {}

function payloadOf(error: unknown): { code: string; message: string } | null {
  const text = error instanceof Error ? error.message : error
  if (typeof text !== 'string') return null
  try {
    const payload: unknown = JSON.parse(text)
    if (!payload || typeof payload !== 'object') return null
    const { code, message } = payload as Record<string, unknown>
    return typeof code === 'string' && typeof message === 'string'
      ? { code, message }
      : null
  } catch {
    return null
  }
}

export function errorCode(error: unknown) {
  return payloadOf(error)?.code ?? ''
}

export function errorMessage(error: unknown) {
  if (error instanceof UserError) return error.message
  return payloadOf(error)?.message ?? unexpectedErrorMessage
}

export function diagnosticText(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}
