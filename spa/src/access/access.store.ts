import { ref, computed } from 'vue'

import { defineStore } from 'pinia'

// login is an email and password, or an emailed code instead (see Login.vue and rpc/access):
// logging in sets the session cookie, which every request then carries. GET /session says who that cookie belongs to
export interface SessionUser {
  ulid: string
  name: string
  username: string
  email: string
  role: string
  initials: string
  siteUlid: string
}

export interface Site {
  siteUlid: string
  name: string
}

// the email step's answer (and a refused password's). sites is only filled in once the email
// belongs to more than one site
export interface LoginStep {
  codeSent: boolean
  siteUlid: string
  sites: Site[]
  error?: string
  siteError?: string
  notice?: string
}

function anon(): SessionUser {
  return { ulid: '', name: '', username: '', email: '', role: '', initials: '', siteUlid: '' }
}

// the login route, under wherever the spa is mounted (see APP_BASE in vite.config.ts)
function loginPath() {
  return `${import.meta.env.BASE_URL}login`
}

// sends the browser to the login screen, coming back to where it was afterwards. next is relative
// to the spa's base, since that's what the router navigates by
export function redirectToLogin() {
  const base = import.meta.env.BASE_URL
  let path = window.location.pathname
  if (path.startsWith(base)) {
    path = '/' + path.slice(base.length)
  }
  const next = path + window.location.search
  window.location.assign(`${loginPath()}?next=${encodeURIComponent(next)}`)
}

async function post<T>(url: string, body: unknown): Promise<{ ok: boolean; data: T }> {
  const response = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify(body),
  })
  const data = response.status === 204 ? ({} as T) : ((await response.json()) as T)
  return { ok: response.ok, data }
}

export const useUserAccessStore = defineStore('access', () => {
  const user = ref<SessionUser>(anon())
  const sites = ref<Site[]>([])

  const isLoggedIn = computed(() => user.value.ulid !== '' && user.value.siteUlid !== '')
  const siteUlid = computed(() => user.value.siteUlid)
  const personUlid = computed(() => user.value.ulid)

  // loads the session behind the cookie. nobody logged in just leaves the user anonymous; the
  // router sends them to the login screen
  async function load() {
    const response = await fetch('/session', { headers: { Accept: 'application/json' } })
    if (response.status === 401) {
      user.value = anon()
      sites.value = []
      return
    }
    if (!response.ok) {
      throw new Error(`loading the session failed: ${response.status}`)
    }
    const data = (await response.json()) as { user: SessionUser; sites: Site[] }
    user.value = data.user
    sites.value = data.sites ?? []
  }

  // logs in with a password, answering with the sites to pick from first when the password works
  // for more than one. null means it worked
  async function loginWithPassword(email: string, password: string, siteUlid: string) {
    const { ok, data } = await post<LoginStep>('/session/password', { email, password, siteUlid })
    if (!ok) {
      return data
    }
    await load()
    return null
  }

  // emails a login code, or answers with the sites to pick from first
  async function sendCode(email: string, siteUlid: string, resend = false) {
    const { data } = await post<LoginStep>('/session/code', { email, siteUlid, resend })
    return data
  }

  // swaps the code for a session, throwing the server's message when it's refused
  async function login(email: string, siteUlid: string, code: string) {
    const { ok, data } = await post<{ error?: string }>('/session', { email, siteUlid, code })
    if (!ok) {
      throw new Error(data.error ?? 'Login failed')
    }
    await load()
  }

  async function logout() {
    await fetch('/logout', { method: 'POST' })
    user.value = anon()
    window.location.assign(loginPath())
  }

  return { user, sites, isLoggedIn, siteUlid, personUlid, load, loginWithPassword, sendCode, login, logout }
})
