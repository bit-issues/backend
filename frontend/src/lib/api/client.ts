import { clear, getAccessToken, getRefreshToken, setTokens, syncFromStorage } from '$lib/stores/auth.svelte'
import type { ApiError, RefreshResponse } from '$lib/types/api'

let onUnauthorized: (() => void) | null = null
let refreshInFlight: Promise<boolean> | null = null

const REFRESH_LOCK = 'auth-refresh'

// withRefreshLock serializes token rotation across tabs of the same origin:
// refresh tokens are single-use, so two tabs refreshing concurrently would
// revoke each other's token. Falls back to running unlocked when the Web
// Locks API is unavailable (syncFromStorage still covers the stale case).
async function withRefreshLock<T>(fn: () => Promise<T>): Promise<T> {
  if (typeof navigator !== 'undefined' && 'locks' in navigator) {
    return navigator.locks.request(REFRESH_LOCK, fn)
  }
  return fn()
}

export function setOnUnauthorized(cb: () => void) {
  onUnauthorized = cb
}

export function failUnauthorized(): void {
  clear()
  onUnauthorized?.()
}

export async function refreshTokens(): Promise<boolean> {
  if (!getRefreshToken()) return false
  if (refreshInFlight) return refreshInFlight

  refreshInFlight = withRefreshLock(async () => {
    // Another tab may have rotated the refresh token while this tab was
    // waiting for the lock (or simply held a stale snapshot). Adopt the
    // latest tokens from shared storage before presenting one: our
    // snapshot may already be revoked by the other tab's rotation.
    syncFromStorage()
    const refreshTokenSnapshot = getRefreshToken()
    if (!refreshTokenSnapshot) return false
    try {
      const res = await fetch('/api/v1/auth/refresh', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ refresh_token: refreshTokenSnapshot }),
      })
      if (!res.ok) return false
      const data: RefreshResponse = await res.json()
      if (getRefreshToken() !== refreshTokenSnapshot) return false
      setTokens(data.access_token, data.refresh_token)
      return true
    } catch {
      return false
    }
  })

  try {
    return await refreshInFlight
  } finally {
    refreshInFlight = null
  }
}

export class ApiErrorResponse extends Error {
  code: number
  errors?: { field: string; message: string }[]

  constructor(code: number, message: string, errors?: { field: string; message: string }[]) {
    super(message)
    this.code = code
    this.errors = errors
  }
}

export async function apiRequest<T>(
  method: string,
  path: string,
  body?: unknown,
): Promise<T> {
  const headers: Record<string, string> = {}
  if (body !== undefined && !(body instanceof FormData)) {
    headers['Content-Type'] = 'application/json'
  }
  if (getAccessToken()) {
    headers['Authorization'] = `Bearer ${getAccessToken()}`
  }

  const requestBody = body instanceof FormData ? body : body !== undefined ? JSON.stringify(body) : undefined

  let res = await fetch(`/api/v1${path}`, {
    method,
    headers,
    body: requestBody,
  })

  if (res.status === 401 && getRefreshToken()) {
    const refreshed = await refreshTokens()
    if (refreshed) {
      headers['Authorization'] = `Bearer ${getAccessToken()}`
      res = await fetch(`/api/v1${path}`, {
        method,
        headers,
        body: requestBody,
      })
    } else {
      failUnauthorized()
      throw new ApiErrorResponse(401, 'Unauthorized')
    }
  }

  if (res.status === 401) {
    failUnauthorized()
  }

  if (!res.ok) {
    const errBody = await res.json().catch(() => ({ message: res.statusText }))
    throw new ApiErrorResponse(res.status, errBody.message, errBody.errors)
  }

  if (res.status === 204) return undefined as T
  return res.json()
}
