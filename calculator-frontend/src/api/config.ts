export const DEFAULT_API_BASE_URL = '/api'

export function resolveApiBaseUrl(configured: string | undefined): string {
  const trimmed = configured?.trim().replace(/\/+$/, '')
  return trimmed ? trimmed : DEFAULT_API_BASE_URL
}

export function getApiBaseUrl(): string {
  return resolveApiBaseUrl(import.meta.env.VITE_API_URL)
}
