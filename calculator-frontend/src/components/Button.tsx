import type { MouseEvent, ReactNode } from 'react'
import styles from './Button.module.css'

export type ButtonVariant = 'digit' | 'operator' | 'action' | 'equals'

export interface ButtonProps {
  variant: ButtonVariant
  /** Accessible name, e.g. "divide" for the "÷" glyph. */
  label: string
  onPress: () => void
  className?: string
  children: ReactNode
}

// Keeps focus out of the button after a pointer press, so Enter still means "equals".
function keepFocus(event: MouseEvent<HTMLButtonElement>) {
  event.preventDefault()
}

export function Button({ variant, label, onPress, className, children }: ButtonProps) {
  const classes = [styles.button, styles[variant], className].filter(Boolean).join(' ')

  return (
    <button
      type="button"
      className={classes}
      aria-label={label}
      onMouseDown={keepFocus}
      onClick={onPress}
    >
      <span aria-hidden="true">{children}</span>
    </button>
  )
}
