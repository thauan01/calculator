import type { CalculatorErrorKind } from '../types/calculator'

/** Error whose `message` is always safe to show to the user. */
export class CalculatorError extends Error {
  readonly kind: CalculatorErrorKind
  readonly status?: number

  constructor(kind: CalculatorErrorKind, message: string, status?: number) {
    super(message)
    this.name = 'CalculatorError'
    this.kind = kind
    this.status = status
  }
}
