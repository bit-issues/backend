import { loginApi, registerApi, logoutApi } from '$lib/api/auth'
import { passkeyLoginBegin, passkeyLoginComplete } from '$lib/api/passkey'
import type { User } from '$lib/types/api'

let _accessToken = $state<string | null>(null)
let _refreshToken = $state<string | null>(null)
let _user = $state<User | null>(null)

const AUTH_KEYS = new Set(['access_token', 'refresh_token', 'user'])

export function setTokens(accessToken: string, refreshToken: string) {
  _accessToken = accessToken
  _refreshToken = refreshToken
  persist()
}

export function getAccessToken(): string | null {
  return _accessToken
}

export function getRefreshToken(): string | null {
  return _refreshToken
}

export function getUser(): User | null {
  return _user
}

export function isAuthenticated(): boolean {
  return !!_accessToken
}

export function isAdmin(): boolean {
  return _user?.role === 'admin'
}

function persist() {
  if (_accessToken) localStorage.setItem('access_token', _accessToken)
  if (_refreshToken) localStorage.setItem('refresh_token', _refreshToken)
  if (_user) localStorage.setItem('user', JSON.stringify(_user))
}

function restore() {
  _accessToken = localStorage.getItem('access_token')
  _refreshToken = localStorage.getItem('refresh_token')
  const userStr = localStorage.getItem('user')
  if (userStr) {
    try {
      _user = JSON.parse(userStr)
    } catch {
      clear()
    }
  }
}

// syncFromStorage re-reads the tokens persisted in localStorage, which are
// shared across tabs, into this tab's in-memory snapshot. Another tab may
// have rotated the refresh token (each refresh revokes the presented one),
// so this tab must adopt the stored values instead of presenting its stale
// snapshot. Returns true if the stored state differed from the snapshot.
export function syncFromStorage(): boolean {
  const accessToken = localStorage.getItem('access_token')
  const refreshToken = localStorage.getItem('refresh_token')
  const userStr = localStorage.getItem('user')
  let user: User | null = null
  if (userStr) {
    try {
      user = JSON.parse(userStr) as User
    } catch {
      user = null
    }
  }
  const changed =
    accessToken !== _accessToken ||
    refreshToken !== _refreshToken ||
    JSON.stringify(user) !== JSON.stringify(_user)
  _accessToken = accessToken
  _refreshToken = refreshToken
  _user = user
  return changed
}

// Adopt tokens written by other tabs (login, refresh rotation, logout) so
// no tab acts on its stale in-memory snapshot. The storage event fires only
// in tabs other than the one that wrote.
if (typeof window !== 'undefined') {
  window.addEventListener('storage', (e) => {
    if (e.key === null || AUTH_KEYS.has(e.key)) {
      syncFromStorage()
    }
  })
}

export function clear() {
  _accessToken = null
  _refreshToken = null
  _user = null
  localStorage.removeItem('access_token')
  localStorage.removeItem('refresh_token')
  localStorage.removeItem('user')
}

export async function login(email: string, password: string): Promise<void> {
  const res = await loginApi({ email, password })
  _user = res.user
  setTokens(res.access_token, res.refresh_token)
}

export async function register(email: string, password: string): Promise<User> {
  const user = await registerApi({ email, password })
  return user
}

export async function loginWithPasskey(): Promise<void> {
  const options = await passkeyLoginBegin()
  const credential = await navigator.credentials.get({ publicKey: options })
  if (!credential) throw new Error('Passkey authentication cancelled')

  const res = await passkeyLoginComplete(credential as PublicKeyCredential)
  _user = res.user
  setTokens(res.access_token, res.refresh_token)
}

// For conditional mediation (autofill) - called on page load
export async function conditionalPasskeyLogin(): Promise<void> {
  try {
    const options = await passkeyLoginBegin()
    const credential = await navigator.credentials.get({
      publicKey: options,
      mediation: 'conditional',
    })
    if (!credential) return

    const res = await passkeyLoginComplete(credential as PublicKeyCredential)
    _user = res.user
    setTokens(res.access_token, res.refresh_token)
  } catch {
    // Silently fail - conditional may not be supported or user didn't interact
  }
}

export async function logout(): Promise<void> {
  try {
    if (_refreshToken) {
      await logoutApi({ refresh_token: _refreshToken })
    }
  } catch { /* ignore */ }
  clear()
}

restore()
