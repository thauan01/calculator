import { useId } from 'react'
import type { CalculatorClient } from '../api'
import { useCalculator } from '../hooks/useCalculator'
import { useCalculatorKeyboard } from '../hooks/useCalculatorKeyboard'
import { useTheme } from '../hooks/useTheme'
import styles from './Calculator.module.css'
import { Display } from './Display'
import { Keypad } from './Keypad'
import { ThemeToggle } from './ThemeToggle'

export interface CalculatorProps {
  /** Optional API client, injected in tests; defaults to the real one. */
  client?: CalculatorClient
}

export function Calculator({ client }: CalculatorProps) {
  const titleId = useId()
  const { state, actions } = useCalculator(client)
  const { theme, toggleTheme } = useTheme()
  useCalculatorKeyboard(actions)

  return (
    <section className={styles.device} aria-labelledby={titleId}>
      <header className={styles.header}>
        <h1 id={titleId} className={styles.title}>
          Calculator
        </h1>
        <ThemeToggle theme={theme} onToggle={toggleTheme} />
      </header>
      <Display
        expression={state.expression}
        value={state.display}
        error={state.error}
        loading={state.phase === 'loading'}
        isResult={state.phase === 'result'}
      />
      <Keypad actions={actions} />
    </section>
  )
}
