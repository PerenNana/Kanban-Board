import { client } from './client'
import { setSession, clearSession } from './session'

// 🔑 Einloggen → Token + Nutzer merken
export async function login(username, password) {
  const { data } = await client.post('/auth/login', { username, password })
  setSession(data.token, data.user)
  return data.user
}

// 📝 Registrieren (danach separat einloggen)
export async function register(username, password) {
  const { data } = await client.post('/auth/register', { username, password })
  return data
}

// ✅ Ist das gespeicherte Token noch gültig?
export async function verify() {
  const { data } = await client.get('/auth/verify')
  return data
}

// 👋 Ausloggen = Eintrittskarte wegwerfen
export function logout() {
  clearSession()
}