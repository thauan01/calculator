import { StatusMessage } from './StatusMessage'
import styles from './Display.module.css'

export interface DisplayProps {
  /** Expression line shown above the value, e.g. "12 × 3 =". */
  expression: string
  value: string
  error: string | null
  loading: boolean
  /** Animates the value when it is a freshly received result. */
  isResult?: boolean
}

const LONG_VALUE_LENGTH = 12

export function Display({ expression, value, error, loading, isResult = false }: DisplayProps) {
  const shown = error === null ? value : ''
  const classes = [
    styles.value,
    shown.length > LONG_VALUE_LENGTH ? styles.long : '',
    loading ? styles.pending : '',
  ]
    .filter(Boolean)
    .join(' ')

  return (
    <section className={styles.display} aria-label="Display" aria-busy={loading}>
      <p className={styles.expression}>{expression || '\u00a0'}</p>
      <p
        role="status"
        aria-live="polite"
        aria-atomic="true"
        aria-label="Current value"
        className={classes}
      >
        <span key={shown} className={isResult ? styles.reveal : undefined}>
          {shown}
        </span>
      </p>
      <StatusMessage error={error} loading={loading} />
    </section>
  )
}
