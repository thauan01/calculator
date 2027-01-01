import { render, screen } from '@testing-library/react'
import { expect, test } from 'vitest'
import App from '../App'

test('renders the calculator inside the single main landmark', () => {
  render(<App />)

  expect(screen.getByRole('main')).toBeInTheDocument()
  expect(screen.getByRole('heading', { level: 1, name: 'Calculator' })).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'equals' })).toBeInTheDocument()
})
