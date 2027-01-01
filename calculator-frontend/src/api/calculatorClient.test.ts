import { afterEach, describe, expect, it, vi } from 'vitest'
import type { CalculateRequest } from '../types/calculator'
import { createCalculatorClient } from './calculatorClient'
import { CalculatorError } from './calculatorError'

const addRequest: CalculateRequest = { operation: 'add', a: 1, b: 2 }

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function textResponse(status: number, body: string, contentType = 'text/html'): Response {
  return new Response(body, { status, headers: { 'Content-Type': contentType } })
}

// Never resolves on its own; rejects the way fetch does once its signal aborts.
function pendingFetch() {
  return vi.fn(
    (_url: string, init: RequestInit) =>
      new Promise<Response>((_resolve, reject) => {
        init.signal?.addEventListener('abort', () =>
          reject(new DOMException('The operation was aborted.', 'AbortError')),
        )
      }),
  )
}

async function failureOf(promise: Promise<unknown>): Promise<CalculatorError> {
  try {
    await promise
  } catch (error) {
    expect(error).toBeInstanceOf(CalculatorError)
    return error as CalculatorError
  }
  throw new Error('expected the promise to reject')
}

afterEach(() => {
  vi.useRealTimers()
})

describe('request', () => {
  it('sends a JSON POST to /api/v1/calculate with the operands', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(200, { result: 3 }))
    const client = createCalculatorClient({ baseUrl: '/api', fetchImpl })

    await client.calculate(addRequest)

    expect(fetchImpl).toHaveBeenCalledTimes(1)
    const [url, init] = fetchImpl.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/api/v1/calculate')
    expect(init.method).toBe('POST')
    expect(init.headers).toMatchObject({ 'Content-Type': 'application/json' })
    expect(JSON.parse(init.body as string)).toEqual({ operation: 'add', a: 1, b: 2 })
  })

  it('omits b for unary operations', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(200, { result: 3 }))
    const client = createCalculatorClient({ baseUrl: '/api', fetchImpl })

    await client.calculate({ operation: 'sqrt', a: 9 })

    const init = fetchImpl.mock.calls[0]![1] as RequestInit
    expect(JSON.parse(init.body as string)).toEqual({ operation: 'sqrt', a: 9 })
  })

  it('builds the URL from the configured base URL', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(200, { result: 3 }))
    const client = createCalculatorClient({ baseUrl: 'http://localhost:8080/api', fetchImpl })

    await client.calculate(addRequest)

    expect(fetchImpl.mock.calls[0]![0]).toBe('http://localhost:8080/api/v1/calculate')
  })

  it('defaults the base URL to /api', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(200, { result: 3 }))
    const client = createCalculatorClient({ fetchImpl })

    await client.calculate(addRequest)

    expect(fetchImpl.mock.calls[0]![0]).toBe('/api/v1/calculate')
  })

  it('uses the global fetch when none is injected', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(200, { result: 3 }))
    vi.stubGlobal('fetch', fetchMock)
    try {
      await expect(createCalculatorClient().calculate(addRequest)).resolves.toEqual({ result: 3 })
      expect(fetchMock).toHaveBeenCalledTimes(1)
    } finally {
      vi.unstubAllGlobals()
    }
  })
})

describe('successful response', () => {
  it('converts 200 {"result":3} into CalculateSuccess', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(200, { result: 3 }))
    const client = createCalculatorClient({ fetchImpl })

    await expect(client.calculate(addRequest)).resolves.toEqual({ result: 3 })
  })

  it('accepts zero and negative results', async () => {
    const fetchImpl = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse(200, { result: 0 }))
      .mockResolvedValueOnce(jsonResponse(200, { result: -1.5 }))
    const client = createCalculatorClient({ fetchImpl })

    await expect(client.calculate(addRequest)).resolves.toEqual({ result: 0 })
    await expect(client.calculate(addRequest)).resolves.toEqual({ result: -1.5 })
  })
})

describe('backend errors (4xx)', () => {
  it('converts {"error":"division by zero"} into a readable error', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(400, { error: 'division by zero' }))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate({ operation: 'divide', a: 1, b: 0 }))

    expect(error.kind).toBe('request')
    expect(error.status).toBe(400)
    expect(error.message).toBe('division by zero')
  })

  // Messages emitted by calculator-backend (calculator/errors.go, http/decode.go, http/dto.go).
  it.each([
    'square root of a negative number',
    'invalid input',
    'result overflows float64',
    'unknown operation',
    'field a is required',
    'malformed json body',
    'invalid value for field b',
  ])('uses the backend message "%s" as is', async (backendMessage) => {
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(400, { error: backendMessage }))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate(addRequest))

    expect(error.kind).toBe('request')
    expect(error.message).toBe(backendMessage)
  })

  it.each([
    [404, 'not found'],
    [405, 'method not allowed'],
    [413, 'request body too large'],
    [415, 'content type must be application/json'],
  ])('uses the backend message for %i', async (status, backendMessage) => {
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(status, { error: backendMessage }))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate(addRequest))

    expect(error.kind).toBe('request')
    expect(error.status).toBe(status)
    expect(error.message).toBe(backendMessage)
  })

  it.each([
    ['empty', { error: '' }],
    ['non-string', { error: 42 }],
    ['oversized', { error: 'x'.repeat(500) }],
    ['missing', { message: 'nope' }],
  ])('falls back to a generic message when the error payload is %s', async (_name, body) => {
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(400, body))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate(addRequest))

    expect(error.kind).toBe('request')
    expect(error.message).toBe('The request could not be processed. Check the values and try again.')
  })
})

describe('invalid or unexpected responses', () => {
  it('converts a non-JSON server error into a safe generic error', async () => {
    const html = '<html><body>panic: runtime error\n goroutine 1 [running]: main.go:42</body></html>'
    const fetchImpl = vi.fn().mockResolvedValue(textResponse(500, html))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate(addRequest))

    expect(error.kind).toBe('server')
    expect(error.status).toBe(500)
    expect(error.message).not.toMatch(/<html|panic|goroutine|main\.go/)
  })

  it('converts an error without payload into a generic error', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(new Response(null, { status: 502 }))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate(addRequest))

    expect(error.kind).toBe('server')
    expect(error.message).toBe('The server ran into a problem. Please try again shortly.')
  })

  it('uses the backend message of a 500 JSON payload', async () => {
    const fetchImpl = vi
      .fn()
      .mockResolvedValue(jsonResponse(500, { error: 'internal server error' }))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate(addRequest))

    expect(error.kind).toBe('server')
    expect(error.message).toBe('internal server error')
  })

  it('treats a non-JSON 4xx as a generic request error', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(textResponse(404, '<h1>Not Found</h1>'))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate(addRequest))

    expect(error.kind).toBe('request')
    expect(error.message).toBe('The request could not be processed. Check the values and try again.')
  })

  it('rejects a 200 whose body is not JSON', async () => {
    const fetchImpl = vi.fn().mockResolvedValue(textResponse(200, '<html>login</html>'))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate(addRequest))

    expect(error.kind).toBe('invalid_response')
    expect(error.message).toBe('Received an unexpected response from the server. Please try again.')
  })

  it.each([
    ['missing result', {}],
    ['string result', { result: '3' }],
    ['null result', { result: null }],
    ['array payload', [3]],
    ['null payload', null],
  ])('rejects a 200 with %s', async (_name, body) => {
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(200, body))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate(addRequest))

    expect(error.kind).toBe('invalid_response')
  })
})

describe('network failure', () => {
  it('converts a rejected fetch into a clear message without internal details', async () => {
    const internal = 'connect ECONNREFUSED 10.0.0.5:8080'
    const fetchImpl = vi.fn().mockRejectedValue(new TypeError(`Failed to fetch: ${internal}`))
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(client.calculate(addRequest))

    expect(error.kind).toBe('network')
    expect(error.message).toBe(
      'Unable to reach the server. Check your connection and try again.',
    )
    expect(error.message).not.toMatch(/ECONNREFUSED|10\.0\.0\.5|TypeError|fetch/)
  })
})

describe('timeout and cancellation', () => {
  it('reports a timeout when the body stalls after the headers arrive', async () => {
    vi.useFakeTimers()
    let signal: AbortSignal | null | undefined
    const fetchImpl = vi.fn((_url: string, init: RequestInit) => {
      signal = init.signal
      const stalledBody = {
        ok: true,
        status: 200,
        text: () =>
          new Promise<string>((_resolve, reject) => {
            signal?.addEventListener('abort', () =>
              reject(new DOMException('The operation was aborted.', 'AbortError')),
            )
          }),
      }
      return Promise.resolve(stalledBody as unknown as Response)
    })
    const client = createCalculatorClient({ fetchImpl, timeoutMs: 1000 })

    const outcome = failureOf(client.calculate(addRequest))
    await vi.advanceTimersByTimeAsync(1000)

    expect((await outcome).kind).toBe('timeout')
  })

  it('aborts the request and reports a timeout when the server does not answer', async () => {
    vi.useFakeTimers()
    const fetchImpl = pendingFetch()
    const client = createCalculatorClient({ fetchImpl, timeoutMs: 5000 })

    const outcome = failureOf(client.calculate(addRequest))
    await vi.advanceTimersByTimeAsync(5000)
    const error = await outcome

    expect(error.kind).toBe('timeout')
    expect(error.message).toBe('The server took too long to respond. Please try again.')
    const init = fetchImpl.mock.calls[0]![1]
    expect(init.signal?.aborted).toBe(true)
  })

  it('does not time out before the limit', async () => {
    vi.useFakeTimers()
    const fetchImpl = pendingFetch()
    const client = createCalculatorClient({ fetchImpl, timeoutMs: 5000 })

    const outcome = client.calculate(addRequest).then(
      () => 'resolved',
      (error: CalculatorError) => error.kind,
    )
    await vi.advanceTimersByTimeAsync(4999)
    expect(fetchImpl.mock.calls[0]![1].signal?.aborted).toBe(false)

    await vi.advanceTimersByTimeAsync(1)
    await expect(outcome).resolves.toBe('timeout')
  })

  it('clears the timer once the response arrives', async () => {
    vi.useFakeTimers()
    const fetchImpl = vi.fn().mockResolvedValue(jsonResponse(200, { result: 3 }))
    const client = createCalculatorClient({ fetchImpl, timeoutMs: 5000 })

    await client.calculate(addRequest)

    expect(vi.getTimerCount()).toBe(0)
  })

  it('reports cancellation when the caller aborts a pending request', async () => {
    const fetchImpl = pendingFetch()
    const client = createCalculatorClient({ fetchImpl })
    const controller = new AbortController()

    const outcome = failureOf(client.calculate(addRequest, { signal: controller.signal }))
    controller.abort()
    const error = await outcome

    expect(error.kind).toBe('aborted')
    expect(error.message).toBe('The operation was cancelled.')
  })

  it('does not call fetch when the signal is already aborted', async () => {
    const fetchImpl = vi.fn()
    const client = createCalculatorClient({ fetchImpl })

    const error = await failureOf(
      client.calculate(addRequest, { signal: AbortSignal.abort() }),
    )

    expect(error.kind).toBe('aborted')
    expect(fetchImpl).not.toHaveBeenCalled()
  })
})
