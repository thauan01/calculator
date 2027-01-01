import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { CalculatorError } from '../api'
import type { CalculatorClient } from '../api'
import { THEME_STORAGE_KEY } from '../hooks/useTheme'
import { Calculator } from './Calculator'

type CalculateFn = CalculatorClient['calculate']

function setup(impl: CalculateFn = () => Promise.resolve({ result: 0 })) {
  const calculate = vi.fn<CalculateFn>(impl)
  const user = userEvent.setup()
  render(<Calculator client={{ calculate }} />)
  return { user, calculate }
}

const press = (user: ReturnType<typeof userEvent.setup>, ...names: string[]) =>
  names.reduce(
    (chain, name) => chain.then(() => user.click(screen.getByRole('button', { name }))),
    Promise.resolve(),
  )

const value = () => screen.getByRole('status', { name: 'Current value' })

const expectValue = (text: string) =>
  waitFor(() => expect(value()).toHaveTextContent(new RegExp(`^${text}$`)))

beforeEach(() => {
  window.localStorage.clear()
  delete document.documentElement.dataset.theme
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('Calculator', () => {
  it('renders every expected button with an accessible name', () => {
    setup()

    const names = [
      ...'0123456789',
      'decimal point',
      'add',
      'subtract',
      'multiply',
      'divide',
      'power',
      'square root',
      'percent',
      'clear',
      'backspace',
      'toggle sign',
      'equals',
    ]
    for (const name of names) {
      expect(screen.getByRole('button', { name })).toHaveAttribute('type', 'button')
    }
    expect(screen.getByRole('button', { name: 'Dark mode' })).toHaveAttribute('type', 'button')
    expect(screen.getByRole('heading', { level: 1, name: 'Calculator' })).toBeInTheDocument()
    expect(value()).toHaveTextContent(/^0$/)
  })

  it('shows 42 for 7 × 6 = and the expression line', async () => {
    const { user, calculate } = setup(() => Promise.resolve({ result: 42 }))

    await press(user, '7', 'multiply', '6', 'equals')

    await expectValue('42')
    expect(calculate).toHaveBeenCalledWith(
      { operation: 'multiply', a: 7, b: 6 },
      expect.anything(),
    )
    expect(screen.getByText('7 × 6 =')).toBeInTheDocument()
  })

  it('exposes the loading state with aria-busy', async () => {
    let finish!: (result: { result: number }) => void
    const { user } = setup(() => new Promise((resolve) => (finish = resolve)))

    await press(user, '7', 'multiply', '6', 'equals')

    const display = screen.getByRole('region', { name: 'Display' })
    expect(display).toHaveAttribute('aria-busy', 'true')
    expect(screen.getByText('Calculating…')).toBeInTheDocument()

    finish({ result: 42 })
    await expectValue('42')
    expect(display).toHaveAttribute('aria-busy', 'false')
    expect(screen.queryByText('Calculating…')).not.toBeInTheDocument()
  })

  it('shows the error returned for 1 ÷ 0 with a text label', async () => {
    const { user } = setup(() =>
      Promise.reject(new CalculatorError('request', 'division by zero', 400)),
    )

    await press(user, '1', 'divide', '0', 'equals')

    expect(await screen.findByText('division by zero')).toBeInTheDocument()
    expect(screen.getByText('Error:')).toBeInTheDocument()
    expect(value()).toHaveTextContent(/^$/)
  })

  it('computes the square root of 4', async () => {
    const { user, calculate } = setup(() => Promise.resolve({ result: 2 }))

    await press(user, '4', 'square root')

    await expectValue('2')
    expect(calculate).toHaveBeenCalledWith({ operation: 'sqrt', a: 4 }, expect.anything())
  })

  it('computes 10 to the power of 2', async () => {
    const { user, calculate } = setup(() => Promise.resolve({ result: 100 }))

    await press(user, '1', '0', 'power', '2', 'equals')

    await expectValue('100')
    expect(calculate).toHaveBeenCalledWith(
      { operation: 'power', a: 10, b: 2 },
      expect.anything(),
    )
  })

  it('handles backspace, toggle sign and clear', async () => {
    const { user } = setup()

    await press(user, '1', '2', '3', 'backspace')
    expect(value()).toHaveTextContent(/^12$/)

    await press(user, 'toggle sign')
    expect(value()).toHaveTextContent(/^-12$/)

    await press(user, 'clear')
    expect(value()).toHaveTextContent(/^0$/)
  })

  it('supports the keyboard: digits, operators, Enter, Backspace and Escape', async () => {
    const { user, calculate } = setup(() => Promise.resolve({ result: 42 }))

    await user.keyboard('7*6')
    expect(screen.getByText('7 ×')).toBeInTheDocument()
    await user.keyboard('{Enter}')
    await expectValue('42')
    expect(calculate).toHaveBeenCalledTimes(1)

    await user.keyboard('{Escape}')
    expect(value()).toHaveTextContent(/^0$/)

    await user.keyboard('12.5{Backspace}')
    expect(value()).toHaveTextContent(/^12\.$/)
  })

  it('does not evaluate twice when Enter activates a focused button', async () => {
    const { user, calculate } = setup(() => Promise.resolve({ result: 3 }))

    await user.keyboard('1+2')
    screen.getByRole('button', { name: 'equals' }).focus()
    await user.keyboard('{Enter}')

    await expectValue('3')
    expect(calculate).toHaveBeenCalledTimes(1)
  })

  it('toggles the theme and persists it', async () => {
    const { user } = setup()
    const toggle = screen.getByRole('button', { name: 'Dark mode' })

    expect(toggle).toHaveAttribute('aria-pressed', 'false')
    expect(document.documentElement).toHaveAttribute('data-theme', 'light')

    await user.click(toggle)
    expect(toggle).toHaveAttribute('aria-pressed', 'true')
    expect(document.documentElement).toHaveAttribute('data-theme', 'dark')
    expect(window.localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark')

    await user.click(toggle)
    expect(document.documentElement).toHaveAttribute('data-theme', 'light')
    expect(window.localStorage.getItem(THEME_STORAGE_KEY)).toBe('light')
  })

  it('restores the persisted theme', () => {
    window.localStorage.setItem(THEME_STORAGE_KEY, 'dark')
    setup()

    expect(document.documentElement).toHaveAttribute('data-theme', 'dark')
    expect(screen.getByRole('button', { name: 'Dark mode' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
  })

  it('falls back to the system preference when nothing is stored', () => {
    vi.stubGlobal('matchMedia', () => ({ matches: true }))
    try {
      setup()
      expect(document.documentElement).toHaveAttribute('data-theme', 'dark')
    } finally {
      vi.unstubAllGlobals()
    }
  })
})
