import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CalculatorActions } from '../hooks/useCalculator'
import { Keypad } from './Keypad'

function mockActions(): { [K in keyof CalculatorActions]: ReturnType<typeof vi.fn> } {
  return {
    digit: vi.fn(),
    decimal: vi.fn(),
    toggleSign: vi.fn(),
    backspace: vi.fn(),
    clear: vi.fn(),
    selectOperation: vi.fn(),
    evaluate: vi.fn(),
    unaryOperation: vi.fn(),
  }
}

describe('Keypad', () => {
  it('forwards each button to the matching action', async () => {
    const actions = mockActions()
    const user = userEvent.setup()
    render(<Keypad actions={actions as unknown as CalculatorActions} />)

    const click = (name: string) => user.click(screen.getByRole('button', { name }))

    await click('7')
    expect(actions.digit).toHaveBeenCalledWith('7')
    await click('decimal point')
    expect(actions.decimal).toHaveBeenCalled()
    await click('toggle sign')
    expect(actions.toggleSign).toHaveBeenCalled()
    await click('backspace')
    expect(actions.backspace).toHaveBeenCalled()
    await click('clear')
    expect(actions.clear).toHaveBeenCalled()
    await click('equals')
    expect(actions.evaluate).toHaveBeenCalled()
    await click('square root')
    expect(actions.unaryOperation).toHaveBeenCalledWith('sqrt')

    const operations = {
      add: 'add',
      subtract: 'subtract',
      multiply: 'multiply',
      divide: 'divide',
      power: 'power',
      percent: 'percentage',
    }
    for (const [name, operation] of Object.entries(operations)) {
      await click(name)
      expect(actions.selectOperation).toHaveBeenCalledWith(operation)
    }
  })

  it('renders 22 buttons in a labelled group', () => {
    render(<Keypad actions={mockActions() as unknown as CalculatorActions} />)

    expect(screen.getByRole('group', { name: 'Keypad' })).toBeInTheDocument()
    expect(screen.getAllByRole('button')).toHaveLength(22)
  })
})
