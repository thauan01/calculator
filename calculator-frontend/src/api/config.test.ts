import { afterEach, describe, expect, it, vi } from 'vitest'
import { DEFAULT_API_BASE_URL, getApiBaseUrl, resolveApiBaseUrl } from './config'

afterEach(() => {
  vi.unstubAllEnvs()
})

describe('resolveApiBaseUrl', () => {
  it('uses /api when VITE_API_URL is not configured', () => {
    expect(DEFAULT_API_BASE_URL).toBe('/api')
    expect(resolveApiBaseUrl(undefined)).toBe('/api')
    expect(resolveApiBaseUrl('')).toBe('/api')
    expect(resolveApiBaseUrl('   ')).toBe('/api')
  })

  it('uses VITE_API_URL when configured, without trailing slashes', () => {
    expect(resolveApiBaseUrl('https://calc.example.com/api')).toBe('https://calc.example.com/api')
    expect(resolveApiBaseUrl(' http://localhost:8080/api/// ')).toBe('http://localhost:8080/api')
  })
})

describe('getApiBaseUrl', () => {
  it('reads VITE_API_URL from the Vite environment', () => {
    vi.stubEnv('VITE_API_URL', 'http://localhost:9090/api')
    expect(getApiBaseUrl()).toBe('http://localhost:9090/api')
  })

  it('falls back to /api when the variable is empty', () => {
    vi.stubEnv('VITE_API_URL', '')
    expect(getApiBaseUrl()).toBe('/api')
  })
})
