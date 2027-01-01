import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { CalculatorError, createCalculatorClient } from '../api'
import type { CalculatorClient } from '../api'
import { MESSAGES } from '../api/messages'
import type { CalculateRequest, CalculateSuccess } from '../types/calculator'
import type { BinaryOperation, CalculatorDigit } from '../types/calculatorState'
import { useCalculator } from './useCalculator'
import type { CalculatorActions } from './useCalculator'

type CalculateFn = CalculatorClient['calculate']

function mockClient(impl: CalculateFn) {
  const calculate = vi.fn<CalculateFn>(impl)
  return { client: { calculate } satisfies CalculatorClient, calculate }
}

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

const ok = (result: number) => () => Promise.resolve<CalculateSuccess>({ result })
const fail = (error: unknown) => () => Promise.reject(error)

function typeNumber(actions: CalculatorActions, text: string) {
  for (const char of text) {
    if (char === '.') actions.decimal()
    else actions.digit(char as CalculatorDigit)
  }
}

function binary(actions: CalculatorActions, a: string, op: BinaryOperation, b: string) {
  typeNumber(actions, a)
  actions.selectOperation(op)
  typeNumber(actions, b)
  actions.evaluate()
}

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('useCalculator', () => {
  it('7 × 6 = sends the request and shows 42', async () => {
    const { client, calculate } = mockClient(ok(42))
    const { result } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '7', 'multiply', '6'))

    await waitFor(() => expect(result.current.state.phase).toBe('result'))
    expect(calculate).toHaveBeenCalledTimes(1)
    expect(calculate.mock.calls[0][0]).toEqual({ operation: 'multiply', a: 7, b: 6 })
    expect(result.current.state).toMatchObject({
      display: '42',
      result: '42',
      expression: '7 × 6 =',
      pendingRequest: null,
    })
  })

  it('shows loading while the request is in flight', async () => {
    const pending = deferred<CalculateSuccess>()
    const { client } = mockClient(() => pending.promise)
    const { result } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '2', 'add', '2'))
    expect(result.current.state.phase).toBe('loading')

    await act(async () => pending.resolve({ result: 4 }))
    expect(result.current.state).toMatchObject({ phase: 'result', display: '4' })
  })

  it('1 ÷ 0 shows the error message returned by the backend', async () => {
    const { client, calculate } = mockClient(
      fail(new CalculatorError('request', 'division by zero', 400)),
    )
    const { result } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '1', 'divide', '0'))

    await waitFor(() => expect(result.current.state.phase).toBe('error'))
    expect(calculate.mock.calls[0][0]).toEqual({ operation: 'divide', a: 1, b: 0 })
    expect(result.current.state.error).toBe('division by zero')
  })

  it('sqrt(-1) is sent to the backend and its error is shown', async () => {
    const { client, calculate } = mockClient(
      fail(new CalculatorError('request', 'square root of a negative number', 400)),
    )
    const { result } = renderHook(() => useCalculator(client))

    act(() => {
      result.current.actions.digit('1')
      result.current.actions.toggleSign()
      result.current.actions.unaryOperation('sqrt')
    })

    await waitFor(() => expect(result.current.state.phase).toBe('error'))
    expect(calculate.mock.calls[0][0]).toEqual({ operation: 'sqrt', a: -1 })
    expect(result.current.state.error).toBe('square root of a negative number')
  })

  it('50 % 200 sends the percentage operation', async () => {
    const { client, calculate } = mockClient(ok(100))
    const { result } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '50', 'percentage', '200'))

    await waitFor(() => expect(result.current.state.display).toBe('100'))
    expect(calculate.mock.calls[0][0]).toEqual<CalculateRequest>({
      operation: 'percentage',
      a: 50,
      b: 200,
    })
  })

  it('chains 7 + 2 × 3 using the backend result as first operand', async () => {
    const { client, calculate } = mockClient((request) =>
      Promise.resolve({ result: request.operation === 'add' ? 9 : 27 }),
    )
    const { result } = renderHook(() => useCalculator(client))

    act(() => {
      typeNumber(result.current.actions, '7')
      result.current.actions.selectOperation('add')
      typeNumber(result.current.actions, '2')
      result.current.actions.selectOperation('multiply')
    })
    await waitFor(() => expect(result.current.state.phase).toBe('operator-selected'))
    expect(result.current.state.expression).toBe('9 ×')

    act(() => {
      typeNumber(result.current.actions, '3')
      result.current.actions.evaluate()
    })
    await waitFor(() => expect(result.current.state.phase).toBe('result'))

    expect(calculate.mock.calls.map(([request]) => request)).toEqual([
      { operation: 'add', a: 7, b: 2 },
      { operation: 'multiply', a: 9, b: 3 },
    ])
    expect(result.current.state.display).toBe('27')
  })

  it('a double click on = during loading makes a single call', async () => {
    const pending = deferred<CalculateSuccess>()
    const { client, calculate } = mockClient(() => pending.promise)
    const { result } = renderHook(() => useCalculator(client))

    act(() => {
      binary(result.current.actions, '7', 'multiply', '6')
      result.current.actions.evaluate()
    })
    act(() => result.current.actions.evaluate())
    expect(result.current.state.phase).toBe('loading')

    await act(async () => pending.resolve({ result: 42 }))
    expect(calculate).toHaveBeenCalledTimes(1)
    expect(result.current.state.display).toBe('42')
  })

  it('success replaces the previous result and expression', async () => {
    const { client } = mockClient((request) => Promise.resolve({ result: request.a + (request.b ?? 0) }))
    const { result } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '1', 'add', '1'))
    await waitFor(() => expect(result.current.state.result).toBe('2'))
    expect(result.current.state.expression).toBe('1 + 1 =')

    act(() => result.current.actions.selectOperation('add'))
    act(() => {
      typeNumber(result.current.actions, '5')
      result.current.actions.evaluate()
    })
    await waitFor(() => expect(result.current.state.result).toBe('7'))
    expect(result.current.state.expression).toBe('2 + 5 =')
  })

  it.each([
    { name: 'network error', error: new CalculatorError('network', MESSAGES.network) },
    { name: 'timeout', error: new CalculatorError('timeout', MESSAGES.timeout) },
    { name: 'server error', error: new CalculatorError('server', MESSAGES.server, 500) },
  ])('$name leaves loading and allows new input', async ({ error }) => {
    const { client } = mockClient(fail(error))
    const { result } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '1', 'add', '1'))
    await waitFor(() => expect(result.current.state.phase).toBe('error'))
    expect(result.current.state.error).toBe(error.message)

    act(() => result.current.actions.digit('9'))
    expect(result.current.state).toMatchObject({ phase: 'entering-first', display: '9', error: null })
  })

  it('an unexpected exception also leaves loading with a generic message', async () => {
    const { client } = mockClient(fail(new TypeError('boom')))
    const { result } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '1', 'add', '1'))

    await waitFor(() => expect(result.current.state.phase).toBe('error'))
    expect(result.current.state.error).toBe(MESSAGES.network)
  })

  it('a client that throws synchronously does not leave loading stuck', async () => {
    const { client } = mockClient(() => {
      throw new Error('sync')
    })
    const { result } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '1', 'add', '1'))

    await waitFor(() => expect(result.current.state.phase).toBe('error'))
  })

  it('a real client timeout leaves loading', async () => {
    vi.useFakeTimers()
    const client = createCalculatorClient({
      baseUrl: '/api',
      timeoutMs: 1000,
      fetchImpl: (_url, init) =>
        new Promise((_resolve, reject) => {
          init.signal?.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')))
        }),
    })
    const { result } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '1', 'add', '1'))
    expect(result.current.state.phase).toBe('loading')

    await act(async () => {
      await vi.advanceTimersByTimeAsync(1000)
    })
    expect(result.current.state).toMatchObject({ phase: 'error', error: MESSAGES.timeout })
  })

  it('unmounting during the request aborts it and does not update state', async () => {
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    const pending = deferred<CalculateSuccess>()
    const { client, calculate } = mockClient(() => pending.promise)
    const { result, unmount } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '7', 'multiply', '6'))
    const signal = calculate.mock.calls[0][1]?.signal
    expect(signal?.aborted).toBe(false)

    unmount()
    expect(signal?.aborted).toBe(true)

    await act(async () => pending.resolve({ result: 42 }))
    expect(result.current.state.phase).toBe('loading')
    expect(error).not.toHaveBeenCalled()
  })

  it('unmounting during a failing request does not update state either', async () => {
    const pending = deferred<CalculateSuccess>()
    const { client } = mockClient(() => pending.promise)
    const { result, unmount } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '7', 'multiply', '6'))
    unmount()

    await act(async () => pending.reject(new CalculatorError('aborted', MESSAGES.aborted)))
    expect(result.current.state.phase).toBe('loading')
  })

  it('exposes stable actions', () => {
    const { client } = mockClient(ok(1))
    const { result, rerender } = renderHook(() => useCalculator(client))
    const first = result.current.actions
    rerender()
    expect(result.current.actions).toBe(first)
  })

  it('clear resets after a result', async () => {
    const { client } = mockClient(ok(3))
    const { result } = renderHook(() => useCalculator(client))

    act(() => binary(result.current.actions, '1', 'add', '2'))
    await waitFor(() => expect(result.current.state.phase).toBe('result'))
    act(() => {
      result.current.actions.clear()
    })
    expect(result.current.state).toMatchObject({ phase: 'entering-first', display: '0', expression: '' })
  })

  it('uses the default client (fetch) when none is injected', async () => {
    const fetchMock = vi.fn(() =>
      Promise.resolve(
        new Response(JSON.stringify({ result: 3 }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      ),
    )
    vi.stubGlobal('fetch', fetchMock)
    const { result } = renderHook(() => useCalculator())

    act(() => binary(result.current.actions, '1', 'add', '2'))

    await waitFor(() => expect(result.current.state.display).toBe('3'))
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })
})
