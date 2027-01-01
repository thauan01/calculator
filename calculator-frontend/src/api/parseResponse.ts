import type { CalculateSuccess } from '../types/calculator'
import { CalculatorError } from './calculatorError'
import { MESSAGES } from './messages'

// The backend only sends short, fixed, client-safe messages; anything else is discarded.
const MAX_BACKEND_MESSAGE_LENGTH = 200

async function readJson(response: Response): Promise<unknown> {
  try {
    return JSON.parse(await response.text())
  } catch (error) {
    if (error instanceof SyntaxError) return undefined
    throw error
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function isCalculateSuccess(value: unknown): value is CalculateSuccess {
  return isRecord(value) && typeof value.result === 'number' && Number.isFinite(value.result)
}

function backendMessageOf(payload: unknown): string | undefined {
  if (!isRecord(payload) || typeof payload.error !== 'string') return undefined
  const message = payload.error.trim()
  return message && message.length <= MAX_BACKEND_MESSAGE_LENGTH ? message : undefined
}

function toFailure(status: number, payload: unknown): CalculatorError {
  const message = backendMessageOf(payload)
  if (status >= 500) return new CalculatorError('server', message ?? MESSAGES.server, status)
  return new CalculatorError('request', message ?? MESSAGES.request, status)
}

/** Validates status and body shape; only returns data the backend contract allows. */
export async function parseCalculateResponse(response: Response): Promise<CalculateSuccess> {
  const payload = await readJson(response)
  if (!response.ok) throw toFailure(response.status, payload)
  if (!isCalculateSuccess(payload)) {
    throw new CalculatorError('invalid_response', MESSAGES.invalidResponse, response.status)
  }
  return { result: payload.result }
}
