import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ThemeToggle } from './ThemeToggle'

describe('ThemeToggle', () => {
  it('reflects the theme in aria-pressed and calls onToggle', async () => {
    const onToggle = vi.fn()
    const { rerender } = render(<ThemeToggle theme="light" onToggle={onToggle} />)

    const toggle = screen.getByRole('button', { name: 'Dark mode' })
    expect(toggle).toHaveAttribute('type', 'button')
    expect(toggle).toHaveAttribute('aria-pressed', 'false')

    await userEvent.click(toggle)
    expect(onToggle).toHaveBeenCalledTimes(1)

    rerender(<ThemeToggle theme="dark" onToggle={onToggle} />)
    expect(toggle).toHaveAttribute('aria-pressed', 'true')
  })
})
