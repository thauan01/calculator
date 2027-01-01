import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Display } from './Display'

describe('Display', () => {
  it('shows the expression line above the value', () => {
    render(<Display expression="12 × 3 =" value="36" error={null} loading={false} isResult />)

    expect(screen.getByText('12 × 3 =')).toBeInTheDocument()
    const value = screen.getByRole('status', { name: 'Current value' })
    expect(value).toHaveAttribute('aria-live', 'polite')
    expect(value).toHaveTextContent('36')
    expect(screen.getByRole('region', { name: 'Display' })).toHaveAttribute('aria-busy', 'false')
  })

  it('announces errors politely with a text label instead of the value', () => {
    render(<Display expression="1 ÷ 0 =" value="0" error="division by zero" loading={false} />)

    expect(screen.getByText('division by zero').closest('[aria-live]')).toHaveAttribute(
      'aria-live',
      'polite',
    )
    expect(screen.getByText('Error:')).toBeInTheDocument()
    expect(screen.getByRole('status', { name: 'Current value' })).toHaveTextContent(/^$/)
  })

  it('marks the display as busy while loading', () => {
    render(<Display expression="7 × 6 =" value="6" error={null} loading />)

    expect(screen.getByRole('region', { name: 'Display' })).toHaveAttribute('aria-busy', 'true')
    expect(screen.getByText('Calculating…')).toBeInTheDocument()
  })
})
