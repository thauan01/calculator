import type { CalculateRequest, Operation } from './calculator'

/** Operations typed between two operands: `a <op> b`. */
export type BinaryOperation = Exclude<Operation, 'sqrt'>

/** Operations that only need the current operand. Only sqrt is unary in the backend contract. */
export type UnaryOperation = Extract<Operation, 'sqrt'>

export type CalculatorDigit = '0' | '1' | '2' | '3' | '4' | '5' | '6' | '7' | '8' | '9'

export type CalculatorPhase =
  | 'entering-first'
  | 'operator-selected'
  | 'entering-second'
  | 'result'
  | 'error'
  | 'loading'

export interface CalculatorState {
  phase: CalculatorPhase
  /** Text shown in the main display: typed operand, last result, or "0". */
  display: string
  /** First operand, kept as text once an operator is selected. */
  firstOperand: string | null
  operation: BinaryOperation | null
  /**
   * Operator typed while a second operand existed (`7 + 2 ×`). The pending request
   * computes `7 + 2` in the backend and the result then becomes the first operand
   * of this operation.
   */
  chainedOperation: BinaryOperation | null
  /** Expression line shown above the display, e.g. `7 × 6 =`. */
  expression: string
  /** Last value returned by the backend, formatted for display. */
  result: string | null
  /** Request ready to be sent; the consumer must dispatch `calculate-request` when it sends it. */
  pendingRequest: CalculateRequest | null
  /** Message shown in the error phase: local format error or the backend message verbatim. */
  error: string | null
}

/** Actions originated by the user; ignored while a request is pending or loading. */
export type CalculatorInputAction =
  | { type: 'digit'; digit: CalculatorDigit }
  | { type: 'decimal' }
  | { type: 'toggle-sign' }
  | { type: 'backspace' }
  | { type: 'clear' }
  | { type: 'select-operation'; operation: BinaryOperation }
  | { type: 'evaluate' }
  | { type: 'unary-operation'; operation: UnaryOperation }

/** Actions that drive the request lifecycle. */
export type CalculatorRequestAction =
  | { type: 'calculate-request' }
  | { type: 'calculate-success'; result: number }
  | { type: 'calculate-error'; message: string }

export type CalculatorAction = CalculatorInputAction | CalculatorRequestAction
