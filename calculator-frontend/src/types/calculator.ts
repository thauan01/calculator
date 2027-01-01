// Wire contract of POST /api/v1/calculate (see calculator-backend/internal/http).

export type Operation =
  | 'add'
  | 'subtract'
  | 'multiply'
  | 'divide'
  | 'power'
  | 'sqrt'
  | 'percentage'

/** `b` is required by binary operations and omitted by unary ones (sqrt). */
export interface CalculateRequest {
  operation: Operation
  a: number
  b?: number
}

/** 200 response body. */
export interface CalculateSuccess {
  result: number
}

/** Error response body, as sent by the backend. */
export interface CalculateError {
  error: string
}

export type CalculatorErrorKind =
  | 'request'
  | 'server'
  | 'invalid_response'
  | 'network'
  | 'timeout'
  | 'aborted'
