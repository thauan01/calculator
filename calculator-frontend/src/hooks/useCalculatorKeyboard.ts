import { useEffect } from 'react'
import type { CalculatorActions } from './useCalculator'
import type { BinaryOperation, CalculatorDigit } from '../types/calculatorState'

const OPERATION_KEYS: Readonly<Record<string, BinaryOperation>> = {
  '+': 'add',
  '-': 'subtract',
  '*': 'multiply',
  x: 'multiply',
  X: 'multiply',
  '/': 'divide',
  '^': 'power',
  '%': 'percentage',
}

const ACTION_KEYS: Readonly<Record<string, (actions: CalculatorActions) => void>> = {
  '.': (actions) => actions.decimal(),
  ',': (actions) => actions.decimal(),
  Enter: (actions) => actions.evaluate(),
  '=': (actions) => actions.evaluate(),
  Backspace: (actions) => actions.backspace(),
  Escape: (actions) => actions.clear(),
}

function isDigit(key: string): key is CalculatorDigit {
  return key.length === 1 && key >= '0' && key <= '9'
}

function resolveKey(key: string): ((actions: CalculatorActions) => void) | undefined {
  if (isDigit(key)) return (actions) => actions.digit(key)
  const operation = OPERATION_KEYS[key]
  if (operation !== undefined) return (actions) => actions.selectOperation(operation)
  return ACTION_KEYS[key]
}

/** Maps physical keyboard input to calculator actions; it holds no calculator rules. */
export function useCalculatorKeyboard(actions: CalculatorActions) {
  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return
      // A focused button activates natively on Enter; do not also evaluate.
      if (event.key === 'Enter' && event.target instanceof HTMLButtonElement) return

      const run = resolveKey(event.key)
      if (run === undefined) return
      event.preventDefault()
      run(actions)
    }

    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [actions])
}
