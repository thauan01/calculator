import { useEffect, useMemo, useReducer, useRef } from 'react'
import { CalculatorError, createCalculatorClient } from '../api'
import type { CalculatorClient } from '../api'
import { MESSAGES } from '../api/messages'
import type { CalculateRequest } from '../types/calculator'
import type {
  BinaryOperation,
  CalculatorDigit,
  CalculatorState,
  UnaryOperation,
} from '../types/calculatorState'
import { calculatorReducer, initialCalculatorState } from './calculatorReducer'

export interface CalculatorActions {
  digit: (digit: CalculatorDigit) => void
  decimal: () => void
  toggleSign: () => void
  backspace: () => void
  clear: () => void
  selectOperation: (operation: BinaryOperation) => void
  evaluate: () => void
  unaryOperation: (operation: UnaryOperation) => void
}

export interface UseCalculator {
  state: CalculatorState
  actions: CalculatorActions
}

let defaultClient: CalculatorClient | undefined

function getDefaultClient(): CalculatorClient {
  defaultClient ??= createCalculatorClient()
  return defaultClient
}

function toMessage(error: unknown): string {
  return error instanceof CalculatorError ? error.message : MESSAGES.network
}

/**
 * Connects the pure calculator reducer to the API client. The reducer decides when a
 * request is ready (`pendingRequest`); this hook only sends it and reports the outcome,
 * so every path (success, backend error, network error, timeout) leaves `loading`.
 */
export function useCalculator(client?: CalculatorClient): UseCalculator {
  const [state, dispatch] = useReducer(calculatorReducer, initialCalculatorState)
  const controllerRef = useRef<AbortController | null>(null)
  const { pendingRequest } = state

  useEffect(() => {
    if (pendingRequest === null) return

    const controller = new AbortController()
    controllerRef.current = controller
    dispatch({ type: 'calculate-request' })

    // An aborted controller means the component unmounted: nothing may be dispatched.
    async function send(request: CalculateRequest) {
      try {
        const { result } = await (client ?? getDefaultClient()).calculate(request, {
          signal: controller.signal,
        })
        if (!controller.signal.aborted) dispatch({ type: 'calculate-success', result })
      } catch (error) {
        if (!controller.signal.aborted) {
          dispatch({ type: 'calculate-error', message: toMessage(error) })
        }
      } finally {
        if (controllerRef.current === controller) controllerRef.current = null
      }
    }
    void send(pendingRequest)
  }, [pendingRequest, client])

  // Abort only on unmount; the send effect must not abort itself when pendingRequest is cleared.
  useEffect(
    () => () => {
      controllerRef.current?.abort()
    },
    [],
  )

  const actions = useMemo<CalculatorActions>(
    () => ({
      digit: (digit) => dispatch({ type: 'digit', digit }),
      decimal: () => dispatch({ type: 'decimal' }),
      toggleSign: () => dispatch({ type: 'toggle-sign' }),
      backspace: () => dispatch({ type: 'backspace' }),
      clear: () => dispatch({ type: 'clear' }),
      selectOperation: (operation) => dispatch({ type: 'select-operation', operation }),
      evaluate: () => dispatch({ type: 'evaluate' }),
      unaryOperation: (operation) => dispatch({ type: 'unary-operation', operation }),
    }),
    [],
  )

  return { state, actions }
}
