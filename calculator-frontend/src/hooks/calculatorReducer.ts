import type { CalculateRequest } from '../types/calculator'
import type {
  BinaryOperation,
  CalculatorAction,
  CalculatorDigit,
  CalculatorInputAction,
  CalculatorRequestAction,
  CalculatorState,
  UnaryOperation,
} from '../types/calculatorState'

/*
 * Pure state machine for the calculator. It never computes anything: arithmetic and
 * every domain rule (division by zero, sqrt of a negative number, overflow, ...) are
 * decided only by the backend. The reducer only
 *   - edits the text being typed,
 *   - validates the *format* of an operand (empty, lone decimal point, exponent too large, -0),
 *   - builds the request to send (`pendingRequest`) and stores what the backend answers.
 * So sqrt(-1) is sent as-is and its error message is stored verbatim.
 *
 * Percentage follows the backend: it is a binary operation where `a % b` means "a percent
 * of b" (50 % 200 sends {operation:"percentage", a:50, b:200}, which the backend answers with 100).
 * Hence it is typed like any other operator and sent with "=", while sqrt is the only
 * unary operation and is sent immediately.
 *
 * Flow used by the consumer (the useCalculator hook): when `state.pendingRequest` is set,
 * dispatch `calculate-request`, call the API, then dispatch `calculate-success` or
 * `calculate-error`. While a request is pending or loading, user actions are ignored.
 */

export const MAX_INPUT_DIGITS = 15

export const OPERATION_SYMBOLS: Record<BinaryOperation | UnaryOperation, string> = {
  add: '+',
  subtract: '\u2212',
  multiply: '\u00d7',
  divide: '\u00f7',
  power: '^',
  percentage: '%',
  sqrt: '\u221a',
}

export const ERROR_MESSAGES = {
  empty: 'Enter a number first',
  isolatedPoint: 'A decimal point needs digits',
  malformed: 'Invalid number format',
  exponentTooLarge: 'Number is too large',
  invalidResult: 'The result is not a valid number',
} as const

export const initialCalculatorState: CalculatorState = {
  phase: 'entering-first',
  display: '0',
  firstOperand: null,
  operation: null,
  chainedOperation: null,
  expression: '',
  result: null,
  pendingRequest: null,
  error: null,
}

export type OperandParseResult =
  | { ok: true; value: number }
  | { ok: false; message: string }

const NUMBER_FORMAT = /^-?(?:\d+\.?\d*|\.\d+)(?:e[+-]?\d+)?$/i

/** Converts display text into a number, rejecting only malformed input. -0 is normalised to 0. */
export function parseOperand(text: string): OperandParseResult {
  const body = text.startsWith('-') ? text.slice(1) : text
  if (body === '') return { ok: false, message: ERROR_MESSAGES.empty }
  if (body === '.') return { ok: false, message: ERROR_MESSAGES.isolatedPoint }
  if (!NUMBER_FORMAT.test(text)) return { ok: false, message: ERROR_MESSAGES.malformed }

  const value = Number(text)
  if (!Number.isFinite(value)) return { ok: false, message: ERROR_MESSAGES.exponentTooLarge }
  return { ok: true, value: value === 0 ? 0 : value }
}

/** Formats a backend result for the display; NaN and ±Infinity are never displayable. */
export function formatResult(value: number): string | null {
  if (!Number.isFinite(value)) return null
  return value === 0 ? '0' : String(value)
}

function operandLabel(text: string): string {
  return text.endsWith('.') ? text.slice(0, -1) : text
}

function countDigits(text: string): number {
  return text.replace(/\D/g, '').length
}

function isZero(text: string): boolean {
  return Number(text) === 0
}

function dropNegativeZero(text: string): string {
  return text.startsWith('-') && isZero(text) ? text.slice(1) : text
}

function appendDigit(text: string, digit: CalculatorDigit): string {
  if (text === '0') return digit
  return countDigits(text) >= MAX_INPUT_DIGITS ? text : text + digit
}

function appendDecimal(text: string): string {
  if (text.includes('.') || countDigits(text) >= MAX_INPUT_DIGITS) return text
  return `${text}.`
}

function toggleSign(text: string): string {
  if (isZero(text)) return text
  return text.startsWith('-') ? text.slice(1) : `-${text}`
}

function removeLastCharacter(text: string): string {
  const next = text.slice(0, -1)
  return next === '' || next === '-' ? '0' : dropNegativeZero(next)
}

function startEntry(display: string): CalculatorState {
  return { ...initialCalculatorState, display }
}

function toError(state: CalculatorState, message: string): CalculatorState {
  return {
    ...initialCalculatorState,
    phase: 'error',
    expression: state.expression,
    error: message,
  }
}

function withRequest(
  state: CalculatorState,
  request: CalculateRequest,
  expression: string,
  chainedOperation: BinaryOperation | null = null,
): CalculatorState {
  return { ...state, expression, chainedOperation, pendingRequest: request, error: null }
}

function selectOperation(state: CalculatorState, operation: BinaryOperation): CalculatorState {
  const symbol = OPERATION_SYMBOLS[operation]

  switch (state.phase) {
    case 'entering-first':
    case 'result': {
      const first = parseOperand(state.display)
      if (!first.ok) return toError(state, first.message)
      const label = operandLabel(state.display)
      return {
        ...state,
        phase: 'operator-selected',
        firstOperand: label,
        operation,
        chainedOperation: null,
        expression: `${label} ${symbol}`,
        error: null,
      }
    }
    case 'operator-selected':
      return {
        ...state,
        operation,
        expression: `${state.firstOperand ?? ''} ${symbol}`,
      }
    case 'entering-second':
      return evaluateBinary(state, operation)
    default:
      return state
  }
}

/** Builds the request for `first <operation> display`; with `chained`, the next operator waits for the result. */
function evaluateBinary(state: CalculatorState, chained: BinaryOperation | null): CalculatorState {
  if (state.operation === null || state.firstOperand === null) return state

  const a = parseOperand(state.firstOperand)
  if (!a.ok) return toError(state, a.message)
  const b = parseOperand(state.display)
  if (!b.ok) return toError(state, b.message)

  const symbol = OPERATION_SYMBOLS[state.operation]
  const base = `${state.firstOperand} ${symbol} ${operandLabel(state.display)}`
  const expression = chained ? `${base} ${OPERATION_SYMBOLS[chained]}` : `${base} =`
  return withRequest(
    state,
    { operation: state.operation, a: a.value, b: b.value },
    expression,
    chained,
  )
}

function applyUnary(state: CalculatorState, operation: UnaryOperation): CalculatorState {
  if (state.phase !== 'entering-first' && state.phase !== 'result') return state

  const operand = parseOperand(state.display)
  if (!operand.ok) return toError(state, operand.message)
  const expression = `${OPERATION_SYMBOLS[operation]}(${operandLabel(state.display)}) =`
  return withRequest(state, { operation, a: operand.value }, expression)
}

function reduceInput(state: CalculatorState, action: CalculatorInputAction): CalculatorState {
  if (action.type === 'clear') return initialCalculatorState

  switch (action.type) {
    case 'digit':
      switch (state.phase) {
        case 'entering-first':
        case 'entering-second':
          return { ...state, display: appendDigit(state.display, action.digit) }
        case 'operator-selected':
          return { ...state, phase: 'entering-second', display: action.digit }
        default:
          return startEntry(action.digit)
      }

    case 'decimal':
      switch (state.phase) {
        case 'entering-first':
        case 'entering-second':
          return { ...state, display: appendDecimal(state.display) }
        case 'operator-selected':
          return { ...state, phase: 'entering-second', display: '0.' }
        default:
          return startEntry('0.')
      }

    case 'toggle-sign':
      switch (state.phase) {
        case 'entering-first':
        case 'entering-second':
          return { ...state, display: toggleSign(state.display) }
        case 'result':
          return startEntry(toggleSign(state.display))
        default:
          return state
      }

    case 'backspace':
      if (state.phase === 'entering-first' || state.phase === 'entering-second') {
        return { ...state, display: removeLastCharacter(state.display) }
      }
      return state

    case 'select-operation':
      return selectOperation(state, action.operation)

    case 'evaluate':
      return state.phase === 'entering-second' ? evaluateBinary(state, null) : state

    case 'unary-operation':
      return applyUnary(state, action.operation)
  }
}

function reduceRequest(state: CalculatorState, action: CalculatorRequestAction): CalculatorState {
  switch (action.type) {
    case 'calculate-request':
      if (state.pendingRequest === null || state.phase === 'loading') return state
      return { ...state, phase: 'loading', pendingRequest: null }

    case 'calculate-success': {
      if (state.phase !== 'loading') return state
      const display = formatResult(action.result)
      if (display === null) return toError(state, ERROR_MESSAGES.invalidResult)

      if (state.chainedOperation !== null) {
        return {
          ...initialCalculatorState,
          phase: 'operator-selected',
          display,
          result: display,
          firstOperand: display,
          operation: state.chainedOperation,
          expression: `${display} ${OPERATION_SYMBOLS[state.chainedOperation]}`,
        }
      }
      return {
        ...state,
        phase: 'result',
        display,
        result: display,
        firstOperand: null,
        operation: null,
        chainedOperation: null,
        error: null,
      }
    }

    case 'calculate-error':
      if (state.phase !== 'loading') return state
      return toError(state, action.message)
  }
}

export function calculatorReducer(
  state: CalculatorState,
  action: CalculatorAction,
): CalculatorState {
  switch (action.type) {
    case 'calculate-request':
    case 'calculate-success':
    case 'calculate-error':
      return reduceRequest(state, action)
    default:
      if (state.phase === 'loading' || state.pendingRequest !== null) return state
      return reduceInput(state, action)
  }
}
