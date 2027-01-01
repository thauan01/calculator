import type { CalculatorActions } from '../hooks/useCalculator'
import type { BinaryOperation, CalculatorDigit } from '../types/calculatorState'
import { Button } from './Button'
import type { ButtonVariant } from './Button'
import styles from './Keypad.module.css'

interface KeyDefinition {
  id: string
  label: string
  text: string
  variant: ButtonVariant
  press: (actions: CalculatorActions) => void
  wide?: boolean
}

const digit = (value: CalculatorDigit): KeyDefinition => ({
  id: `digit-${value}`,
  label: value,
  text: value,
  variant: 'digit',
  press: (actions) => actions.digit(value),
})

const operator = (operation: BinaryOperation, label: string, text: string): KeyDefinition => ({
  id: operation,
  label,
  text,
  variant: 'operator',
  press: (actions) => actions.selectOperation(operation),
})

// Rendered in reading order, four columns per row.
const KEYS: readonly KeyDefinition[] = [
  { id: 'clear', label: 'clear', text: 'C', variant: 'action', press: (a) => a.clear() },
  {
    id: 'backspace',
    label: 'backspace',
    text: '\u232b',
    variant: 'action',
    press: (a) => a.backspace(),
  },
  {
    id: 'sqrt',
    label: 'square root',
    text: '\u221a',
    variant: 'operator',
    press: (a) => a.unaryOperation('sqrt'),
  },
  operator('power', 'power', 'x\u02b8'),
  digit('7'),
  digit('8'),
  digit('9'),
  operator('divide', 'divide', '\u00f7'),
  digit('4'),
  digit('5'),
  digit('6'),
  operator('multiply', 'multiply', '\u00d7'),
  digit('1'),
  digit('2'),
  digit('3'),
  operator('subtract', 'subtract', '\u2212'),
  digit('0'),
  {
    id: 'decimal',
    label: 'decimal point',
    text: '.',
    variant: 'digit',
    press: (a) => a.decimal(),
  },
  {
    id: 'toggle-sign',
    label: 'toggle sign',
    text: '\u00b1',
    variant: 'action',
    press: (a) => a.toggleSign(),
  },
  operator('add', 'add', '+'),
  operator('percentage', 'percent', '%'),
  {
    id: 'equals',
    label: 'equals',
    text: '=',
    variant: 'equals',
    press: (a) => a.evaluate(),
    wide: true,
  },
]

export interface KeypadProps {
  actions: CalculatorActions
}

export function Keypad({ actions }: KeypadProps) {
  return (
    <div role="group" aria-label="Keypad" className={styles.keypad}>
      {KEYS.map((key) => (
        <Button
          key={key.id}
          variant={key.variant}
          label={key.label}
          className={key.wide ? styles.wide : undefined}
          onPress={() => key.press(actions)}
        >
          {key.text}
        </Button>
      ))}
    </div>
  )
}
