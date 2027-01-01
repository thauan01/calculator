import styles from './StatusMessage.module.css'

export interface StatusMessageProps {
  error: string | null
  loading: boolean
}

/**
 * The polite live region is always mounted so that screen readers announce the
 * error when its text changes. State is conveyed with text and an icon, not just color.
 */
export function StatusMessage({ error, loading }: StatusMessageProps) {
  return (
    <div className={styles.status}>
      <p className={styles.error} aria-live="polite" aria-atomic="true" data-active={error !== null}>
        {error !== null && (
          <span key={error} className={styles.errorContent}>
            <span aria-hidden="true" className={styles.icon}>
              {'\u26a0'}
            </span>
            <strong>Error:</strong> <span>{error}</span>
          </span>
        )}
      </p>
      {loading && (
        <p className={styles.loading}>
          <span aria-hidden="true" className={styles.spinner} />
          Calculating…
        </p>
      )}
    </div>
  )
}
