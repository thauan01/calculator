import type { Theme } from '../hooks/useTheme'
import styles from './ThemeToggle.module.css'

export interface ThemeToggleProps {
  theme: Theme
  onToggle: () => void
}

export function ThemeToggle({ theme, onToggle }: ThemeToggleProps) {
  const dark = theme === 'dark'

  return (
    <button
      type="button"
      className={styles.toggle}
      aria-label="Dark mode"
      aria-pressed={dark}
      onClick={onToggle}
    >
      <span aria-hidden="true" className={styles.icon}>
        {dark ? '\u263e' : '\u2600'}
      </span>
      <span aria-hidden="true">{dark ? 'Dark' : 'Light'}</span>
    </button>
  )
}
