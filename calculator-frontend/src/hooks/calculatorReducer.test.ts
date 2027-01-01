import { describe, expect, it } from 'vitest'
import type { CalculateRequest } from '../types/calculator'
import type {
  BinaryOperation,
  CalculatorAction,
  CalculatorDigit,
  CalculatorState,
} from '../types/calculatorState'
import {
  calculatorReducer,
  ERROR_MESSAGES,
  formatResult,
  initialCalculatorState,
  MAX_INPUT_DIGITS,
  parseOperand,
} from './calculatorReducer'

const digit = (d: CalculatorDigit): CalculatorAction => ({ type: 'digit', digit: d })
const op = (operation: BinaryOperation): CalculatorAction => ({ type: 'select-operation', operation })
const decimal: CalculatorAction = { type: 'decimal' }
const sign: CalculatorAction = { type: 'toggle-sign' }
const backspace: CalculatorAction = { type: 'backspace' }
const clear: CalculatorAction = { type: 'clear' }
const evaluate: CalculatorAction = { type: 'evaluate' }
const sqrt: CalculatorAction = { type: 'unary-operation', operation: 'sqrt' }
const send: CalculatorAction = { type: 'calculate-request' }
const success = (result: number): CalculatorAction => ({ type: 'calculate-success', result })
const failure = (message: string): CalculatorAction => ({ type: 'calculate-error', message })

function run(...actions: CalculatorAction[]): CalculatorState {
  return actions.reduce(calculatorReducer, initialCalculatorState)
}

function typed(text: string): CalculatorAction[] {
  return [...text].map((c) => (c === '.' ? decimal : digit(c as CalculatorDigit)))
}

describe('calculatorReducer: digit entry', () => {
  const cases: { name: string; actions: CalculatorAction[]; display: string }[] = [
    { name: 'initial display is 0', actions: [], display: '0' },
    { name: 'digits replace the initial 0', actions: typed('123'), display: '123' },
    { name: 'leading zeros are not accumulated', actions: typed('007'), display: '7' },
    { name: 'decimal starts with 0.', actions: [decimal, digit('5')], display: '0.5' },
    { name: 'repeated decimal is ignored', actions: typed('1.2.3'), display: '1.23' },
    { name: 'decimal after integer digits', actions: typed('12.'), display: '12.' },
    { name: 'backspace removes the last character', actions: [...typed('123'), backspace], display: '12' },
    { name: 'backspace on one digit returns to 0', actions: [digit('5'), backspace], display: '0' },
    { name: 'backspace removes the decimal point', actions: [...typed('1.'), backspace], display: '1' },
    { name: 'backspace on 0 stays 0', actions: [backspace], display: '0' },
    { name: 'toggle sign negates', actions: [digit('5'), sign], display: '-5' },
    { name: 'toggle sign twice restores', actions: [digit('5'), sign, sign], display: '5' },
    { name: 'toggle sign on 0 never creates -0', actions: [sign], display: '0' },
    { name: 'toggle sign on 0. never creates -0', actions: [decimal, sign], display: '0.' },
    { name: 'backspace never leaves -0', actions: [...typed('0.5'), sign, backspace, backspace], display: '0' },
    { name: 'backspace on a lone negative digit returns to 0', actions: [digit('5'), sign, backspace], display: '0' },
    { name: 'input is capped at the maximum digits', actions: typed('9'.repeat(MAX_INPUT_DIGITS + 3)), display: '9'.repeat(MAX_INPUT_DIGITS) },
    { name: 'decimal is ignored at the digit cap', actions: [...typed('9'.repeat(MAX_INPUT_DIGITS)), decimal], display: '9'.repeat(MAX_INPUT_DIGITS) },
    { name: 'clear resets everything', actions: [...typed('12'), op('add'), digit('3'), clear], display: '0' },
  ]

  it.each(cases)('$name', ({ actions, display }) => {
    expect(run(...actions).display).toBe(display)
  })

  it('clear restores the initial state', () => {
    expect(run(...typed('12'), op('add'), digit('3'), clear)).toEqual(initialCalculatorState)
  })
})

describe('calculatorReducer: binary requests', () => {
  const cases: {
    name: string
    actions: CalculatorAction[]
    request: CalculateRequest
    expression: string
  }[] = [
    { name: '7 × 6 =', actions: [digit('7'), op('multiply'), digit('6'), evaluate], request: { operation: 'multiply', a: 7, b: 6 }, expression: '7 × 6 =' },
    { name: '1 + 2 =', actions: [digit('1'), op('add'), digit('2'), evaluate], request: { operation: 'add', a: 1, b: 2 }, expression: '1 + 2 =' },
    { name: '9 − 4 =', actions: [digit('9'), op('subtract'), digit('4'), evaluate], request: { operation: 'subtract', a: 9, b: 4 }, expression: '9 − 4 =' },
    { name: '8 ÷ 0 is sent to the backend', actions: [digit('8'), op('divide'), digit('0'), evaluate], request: { operation: 'divide', a: 8, b: 0 }, expression: '8 ÷ 0 =' },
    { name: '2 ^ 10 =', actions: [digit('2'), op('power'), digit('1'), digit('0'), evaluate], request: { operation: 'power', a: 2, b: 10 }, expression: '2 ^ 10 =' },
    { name: '50 % 200 = means 50% of 200', actions: [...typed('50'), op('percentage'), ...typed('200'), evaluate], request: { operation: 'percentage', a: 50, b: 200 }, expression: '50 % 200 =' },
    { name: 'decimal and negative operands', actions: [...typed('1.5'), sign, op('add'), ...typed('2.'), evaluate], request: { operation: 'add', a: -1.5, b: 2 }, expression: '-1.5 + 2 =' },
    { name: 'the operator can be changed before typing the second operand', actions: [digit('4'), op('add'), op('divide'), digit('2'), evaluate], request: { operation: 'divide', a: 4, b: 2 }, expression: '4 ÷ 2 =' },
    { name: 'a negative zero operand is sent as 0', actions: [digit('3'), op('add'), decimal, digit('5'), sign, backspace, backspace, evaluate], request: { operation: 'add', a: 3, b: 0 }, expression: '3 + 0 =' },
  ]

  it.each(cases)('$name', ({ actions, request, expression }) => {
    const state = run(...actions)
    expect(state.pendingRequest).toEqual(request)
    expect(state.expression).toBe(expression)
    expect(state.phase).toBe('entering-second')
  })

  it('7 × 6 = then success stores result and expression', () => {
    const state = run(digit('7'), op('multiply'), digit('6'), evaluate, send, success(42))
    expect(state).toMatchObject({
      phase: 'result',
      display: '42',
      result: '42',
      expression: '7 × 6 =',
      pendingRequest: null,
      error: null,
    })
  })

  it('does not send the request twice', () => {
    const ready = run(digit('7'), op('multiply'), digit('6'), evaluate)
    const loading = calculatorReducer(ready, send)
    expect(loading.phase).toBe('loading')
    expect(loading.pendingRequest).toBeNull()
    expect(calculatorReducer(loading, send)).toBe(loading)
  })

  it('ignores calculate-request when there is nothing to send', () => {
    expect(calculatorReducer(initialCalculatorState, send)).toBe(initialCalculatorState)
  })

  it('evaluate is ignored without a second operand', () => {
    expect(run(digit('7'), evaluate).pendingRequest).toBeNull()
    expect(run(digit('7'), op('add'), evaluate).pendingRequest).toBeNull()
  })
})

describe('calculatorReducer: unary sqrt', () => {
  it.each([
    { name: 'sqrt(16)', actions: [digit('1'), digit('6')], request: { operation: 'sqrt', a: 16 }, expression: '√(16) =' },
    { name: 'sqrt(-1) is never rejected locally', actions: [digit('1'), sign], request: { operation: 'sqrt', a: -1 }, expression: '√(-1) =' },
    { name: 'sqrt(0)', actions: [], request: { operation: 'sqrt', a: 0 }, expression: '√(0) =' },
  ] satisfies { name: string; actions: CalculatorAction[]; request: CalculateRequest; expression: string }[])(
    '$name is marked ready for immediate sending without b',
    ({ actions, request, expression }) => {
      const state = run(...actions, sqrt)
      expect(state.pendingRequest).toEqual(request)
      expect(state.pendingRequest).not.toHaveProperty('b')
      expect(state.expression).toBe(expression)
    },
  )

  it('sqrt applies to the previous result', () => {
    const state = run(digit('8'), op('add'), digit('8'), evaluate, send, success(16), sqrt)
    expect(state.pendingRequest).toEqual({ operation: 'sqrt', a: 16 })
    expect(state.expression).toBe('√(16) =')
  })

  it('sqrt success shows the backend result', () => {
    expect(run(digit('9'), sqrt, send, success(3))).toMatchObject({ phase: 'result', display: '3', expression: '√(9) =' })
  })

  it('sqrt is ignored between operands', () => {
    expect(run(digit('9'), op('add'), sqrt).pendingRequest).toBeNull()
    expect(run(digit('9'), op('add'), digit('4'), sqrt).pendingRequest).toBeNull()
  })

  it('sqrt(-1) backend error is stored verbatim', () => {
    const state = run(digit('1'), sign, sqrt, send, failure('square root of a negative number'))
    expect(state).toMatchObject({ phase: 'error', error: 'square root of a negative number' })
  })
})

describe('calculatorReducer: chained operations', () => {
  it('7 + 2 × 3 = uses the previous result as the first operand', () => {
    let state = run(digit('7'), op('add'), digit('2'), op('multiply'))
    expect(state.pendingRequest).toEqual({ operation: 'add', a: 7, b: 2 })
    expect(state.expression).toBe('7 + 2 ×')

    state = [send, success(9)].reduce(calculatorReducer, state)
    expect(state).toMatchObject({
      phase: 'operator-selected',
      display: '9',
      firstOperand: '9',
      operation: 'multiply',
      expression: '9 ×',
      pendingRequest: null,
    })

    state = [digit('3'), evaluate].reduce(calculatorReducer, state)
    expect(state.pendingRequest).toEqual({ operation: 'multiply', a: 9, b: 3 })
    expect(state.expression).toBe('9 × 3 =')

    state = [send, success(27)].reduce(calculatorReducer, state)
    expect(state).toMatchObject({ phase: 'result', display: '27', result: '27' })
  })

  it('an operator after a result starts from that result', () => {
    const state = run(digit('7'), op('add'), digit('2'), evaluate, send, success(9), op('divide'))
    expect(state).toMatchObject({ phase: 'operator-selected', firstOperand: '9', operation: 'divide', expression: '9 ÷' })
  })

  it('a digit after a result starts a new calculation', () => {
    const state = run(digit('7'), op('add'), digit('2'), evaluate, send, success(9), digit('5'))
    expect(state).toMatchObject({ phase: 'entering-first', display: '5', result: null, expression: '', firstOperand: null })
  })

  it('a decimal after a result starts a new number', () => {
    expect(run(digit('9'), sqrt, send, success(3), decimal)).toMatchObject({ phase: 'entering-first', display: '0.' })
  })

  it('toggle sign on a result starts a new entry with the negated value', () => {
    expect(run(digit('9'), sqrt, send, success(3), sign)).toMatchObject({ phase: 'entering-first', display: '-3', result: null })
  })

  it('backspace and toggle sign are ignored between operands', () => {
    const state = run(digit('7'), op('add'))
    expect(calculatorReducer(state, backspace)).toBe(state)
    expect(calculatorReducer(state, sign)).toBe(state)
  })

  it('backspace is ignored on a result', () => {
    const state = run(digit('9'), sqrt, send, success(3))
    expect(calculatorReducer(state, backspace)).toBe(state)
  })

  it('the second operand accepts a decimal and starts at 0.', () => {
    expect(run(digit('7'), op('add'), decimal, digit('5')).display).toBe('0.5')
  })

  it('a failed chained request ends in error', () => {
    const state = run(digit('7'), op('divide'), digit('0'), op('add'), send, failure('division by zero'))
    expect(state).toMatchObject({ phase: 'error', error: 'division by zero', chainedOperation: null, operation: null })
  })
})

describe('calculatorReducer: backend errors and recovery', () => {
  const failed = () => run(digit('1'), op('divide'), digit('0'), evaluate, send, failure('division by zero'))

  it('calculate-error stores the backend message verbatim', () => {
    expect(failed()).toMatchObject({
      phase: 'error',
      error: 'division by zero',
      pendingRequest: null,
      expression: '1 ÷ 0 =',
    })
  })

  it.each([
    { name: 'digit', action: digit('4'), display: '4' },
    { name: 'decimal', action: decimal, display: '0.' },
  ])('$name recovers from error and starts a new entry', ({ action, display }) => {
    expect(calculatorReducer(failed(), action)).toEqual({ ...initialCalculatorState, display })
  })

  it('clear recovers from error', () => {
    expect(calculatorReducer(failed(), clear)).toEqual(initialCalculatorState)
  })

  it.each([
    { name: 'select-operation', action: op('add') },
    { name: 'evaluate', action: evaluate },
    { name: 'toggle-sign', action: sign },
    { name: 'backspace', action: backspace },
    { name: 'unary-operation', action: sqrt },
  ])('$name is ignored in error', ({ action }) => {
    const state = failed()
    expect(calculatorReducer(state, action)).toBe(state)
  })

  it('a full new calculation works after an error', () => {
    const state = [digit('2'), op('add'), digit('3'), evaluate].reduce(calculatorReducer, failed())
    expect(state.pendingRequest).toEqual({ operation: 'add', a: 2, b: 3 })
  })
})

describe('calculatorReducer: loading', () => {
  const loading = () => run(digit('7'), op('multiply'), digit('6'), evaluate, send)

  it.each([
    { name: 'digit', action: digit('1') },
    { name: 'decimal', action: decimal },
    { name: 'toggle-sign', action: sign },
    { name: 'backspace', action: backspace },
    { name: 'clear', action: clear },
    { name: 'select-operation', action: op('add') },
    { name: 'evaluate', action: evaluate },
    { name: 'unary-operation', action: sqrt },
  ])('$name is ignored while loading', ({ action }) => {
    const state = loading()
    expect(state.phase).toBe('loading')
    expect(calculatorReducer(state, action)).toBe(state)
  })

  it('user actions are also ignored while a request is ready but not yet sent', () => {
    const ready = run(digit('7'), op('multiply'), digit('6'), evaluate)
    expect(calculatorReducer(ready, digit('1'))).toBe(ready)
  })

  it('calculate-error leaves loading', () => {
    expect(calculatorReducer(loading(), failure('Network error'))).toMatchObject({ phase: 'error', error: 'Network error' })
  })

  it('stale success and error are ignored outside loading', () => {
    const state = run(digit('5'))
    expect(calculatorReducer(state, success(1))).toBe(state)
    expect(calculatorReducer(state, failure('late'))).toBe(state)
  })

  it.each([NaN, Infinity, -Infinity])('a %s result is never displayed', (value) => {
    const state = calculatorReducer(loading(), success(value))
    expect(state).toMatchObject({ phase: 'error', error: ERROR_MESSAGES.invalidResult, result: null })
    expect(state.display).toBe('0')
  })

  it('a -0 result is displayed as 0', () => {
    expect(calculatorReducer(loading(), success(-0)).display).toBe('0')
  })
})

describe('local input format validation', () => {
  const stateWithDisplay = (display: string, phase: CalculatorState['phase'] = 'entering-first') => ({
    ...initialCalculatorState,
    phase,
    display,
  })

  it.each([
    { display: '', message: ERROR_MESSAGES.empty },
    { display: '-', message: ERROR_MESSAGES.empty },
    { display: '.', message: ERROR_MESSAGES.isolatedPoint },
    { display: '-.', message: ERROR_MESSAGES.isolatedPoint },
    { display: '1e999', message: ERROR_MESSAGES.exponentTooLarge },
    { display: '1e5e', message: ERROR_MESSAGES.malformed },
    { display: 'abc', message: ERROR_MESSAGES.malformed },
  ])('rejects "$display" before sending', ({ display, message }) => {
    expect(parseOperand(display)).toEqual({ ok: false, message })
    for (const action of [op('add'), sqrt]) {
      expect(calculatorReducer(stateWithDisplay(display), action)).toMatchObject({ phase: 'error', error: message, pendingRequest: null })
    }
  })

  it('rejects an invalid second operand on evaluate', () => {
    const state = { ...stateWithDisplay('.', 'entering-second'), firstOperand: '7', operation: 'add' as const }
    expect(calculatorReducer(state, evaluate)).toMatchObject({ phase: 'error', error: ERROR_MESSAGES.isolatedPoint })
  })

  it('rejects an invalid first operand on evaluate', () => {
    const state = { ...stateWithDisplay('2', 'entering-second'), firstOperand: '', operation: 'add' as const }
    expect(calculatorReducer(state, evaluate)).toMatchObject({ phase: 'error', error: ERROR_MESSAGES.empty })
  })

  it('rejects an invalid operand when chaining', () => {
    const state = { ...stateWithDisplay('', 'entering-second'), firstOperand: '7', operation: 'add' as const }
    expect(calculatorReducer(state, op('multiply'))).toMatchObject({ phase: 'error', error: ERROR_MESSAGES.empty })
  })

  it.each([
    { text: '0', value: 0 },
    { text: '-0', value: 0 },
    { text: '5.', value: 5 },
    { text: '.5', value: 0.5 },
    { text: '-1.25', value: -1.25 },
    { text: '1e+21', value: 1e21 },
    { text: '1.5e-7', value: 1.5e-7 },
  ])('parses "$text"', ({ text, value }) => {
    const parsed = parseOperand(text)
    expect(parsed).toEqual({ ok: true, value })
    if (parsed.ok) expect(Object.is(parsed.value, -0)).toBe(false)
  })

  it('formatResult only accepts finite numbers', () => {
    expect(formatResult(1.5)).toBe('1.5')
    expect(formatResult(-0)).toBe('0')
    expect(formatResult(NaN)).toBeNull()
    expect(formatResult(Infinity)).toBeNull()
  })

  it('an operator ignores an empty state in operator-selected without a first operand', () => {
    const state = { ...initialCalculatorState, phase: 'operator-selected' as const }
    expect(calculatorReducer(state, op('add')).expression).toBe(' +')
  })

  it('evaluate without operator data is ignored', () => {
    const state = stateWithDisplay('3', 'entering-second')
    expect(calculatorReducer(state, evaluate)).toBe(state)
  })
})

describe('calculatorReducer: purity', () => {
  it('does not mutate the previous state', () => {
    const before = run(digit('7'), op('add'), digit('2'))
    const snapshot = structuredClone(before)
    calculatorReducer(before, evaluate)
    expect(before).toEqual(snapshot)
  })
})
