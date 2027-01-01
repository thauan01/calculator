import type { CalculateRequest, CalculateSuccess } from '../types/calculator'
import { CalculatorError } from './calculatorError'
import { getApiBaseUrl } from './config'
import { MESSAGES } from './messages'
import { parseCalculateResponse } from './parseResponse'

export const DEFAULT_TIMEOUT_MS = 10_000

export type FetchLike = (input: string, init: RequestInit) => Promise<Response>

export interface CalculatorClientOptions {
  baseUrl?: string
  timeoutMs?: number
  fetchImpl?: FetchLike
}

export interface CalculateOptions {
  signal?: AbortSignal
}

export interface CalculatorClient {
  calculate(request: CalculateRequest, options?: CalculateOptions): Promise<CalculateSuccess>
}

export function createCalculatorClient(options: CalculatorClientOptions = {}): CalculatorClient {
  const fetchImpl: FetchLike = options.fetchImpl ?? ((input, init) => fetch(input, init))
  const timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS
  const baseUrl = options.baseUrl ?? getApiBaseUrl()

  return {
    async calculate(request, { signal } = {}) {
      if (signal?.aborted) throw new CalculatorError('aborted', MESSAGES.aborted)

      const controller = new AbortController()
      let timedOut = false
      const timer = setTimeout(() => {
        timedOut = true
        controller.abort()
      }, timeoutMs)
      const onCallerAbort = () => controller.abort()
      signal?.addEventListener('abort', onCallerAbort, { once: true })

      try {
        const response = await fetchImpl(`${baseUrl}/v1/calculate`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
          body: JSON.stringify(request),
          signal: controller.signal,
        })
        return await parseCalculateResponse(response)
      } catch (error) {
        if (error instanceof CalculatorError) throw error
        if (timedOut) throw new CalculatorError('timeout', MESSAGES.timeout)
        if (signal?.aborted) throw new CalculatorError('aborted', MESSAGES.aborted)
        throw new CalculatorError('network', MESSAGES.network)
      } finally {
        clearTimeout(timer)
        signal?.removeEventListener('abort', onCallerAbort)
      }
    },
  }
}
