// Generic fallbacks, used only when the backend did not send a usable error message.

export const MESSAGES = {
  request: 'The request could not be processed. Check the values and try again.',
  server: 'The server ran into a problem. Please try again shortly.',
  invalidResponse: 'Received an unexpected response from the server. Please try again.',
  network: 'Unable to reach the server. Check your connection and try again.',
  timeout: 'The server took too long to respond. Please try again.',
  aborted: 'The operation was cancelled.',
} as const
