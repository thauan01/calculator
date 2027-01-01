import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { Button } from './Button'

describe('Button', () => {
  it('is a real button with an accessible name and calls onPress', async () => {
    const onPress = vi.fn()
    render(
      <Button variant="operator" label="divide" onPress={onPress}>
        ÷
      </Button>,
    )

    const button = screen.getByRole('button', { name: 'divide' })
    expect(button).toHaveAttribute('type', 'button')
    await userEvent.click(button)
    expect(onPress).toHaveBeenCalledTimes(1)
  })

  it.each(['digit', 'operator', 'action', 'equals'] as const)(
    'renders the %s variant',
    (variant) => {
      render(
        <Button variant={variant} label={variant} onPress={() => {}} className="extra">
          x
        </Button>,
      )
      expect(screen.getByRole('button', { name: variant })).toHaveClass('extra')
    },
  )
})
