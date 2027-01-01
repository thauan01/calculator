import { renderHook } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CalculatorActions } from './useCalculator'
import { useCalculatorKeyboard } from './useCalculatorKeyboard'

function setup() {
  const actions = {
    digit: vi.fn(),
    decimal: vi.fn(),
    toggleSign: vi.fn(),
    backspace: vi.fn(),
    clear: vi.fn(),
    selectOperation: vi.fn(),
    evaluate: vi.fn(),
    unaryOperation: vi.fn(),
  }
  const hook = renderHook(() => useCalculatorKeyboard(actions as unknown as CalculatorActions))
  return { actions, user: userEvent.setup(), ...hook }
}

describe('useCalculatorKeyboard', () => {
  it('maps digits, decimal, operators, equals, backspace and escape', async () => {
    const { actions, user } = setup()

    await user.keyboard('5.+-*/^%=')
    await user.keyboard('{Enter}{Backspace}{Escape}')

    expect(actions.digit).toHaveBeenCalledWith('5')
    expect(actions.decimal).toHaveBeenCalledTimes(1)
    expect(actions.selectOperation.mock.calls.map(([operation]) => operation)).toEqual([
      'add',
      'subtract',
      'multiply',
      'divide',
      'power',
      'percentage',
    ])
    expect(actions.evaluate).toHaveBeenCalledTimes(2)
    expect(actions.backspace).toHaveBeenCalledTimes(1)
    expect(actions.clear).toHaveBeenCalledTimes(1)
  })

  it('ignores unmapped keys and shortcuts with modifiers', async () => {
    const { actions, user } = setup()

    await user.keyboard('a{Control>}7{/Control}{Meta>}+{/Meta}{Alt>}{Enter}{/Alt}')

    expect(actions.digit).not.toHaveBeenCalled()
    expect(actions.selectOperation).not.toHaveBeenCalled()
    expect(actions.evaluate).not.toHaveBeenCalled()
  })

  it('stops listening after unmount', async () => {
    const { actions, user, unmount } = setup()

    unmount()
    await user.keyboard('7')

    expect(actions.digit).not.toHaveBeenCalled()
  })
})
