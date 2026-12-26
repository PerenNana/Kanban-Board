// Gemeinsame Axios-Instanz
import axios from 'axios'
import { getToken, clearSession } from './session.js'

export const client = axios.create({
    baseURL: '/api/v2',
    headers: { 'Content-Type': 'application/json' },
})

// 📤 AUSGANG: Token an jede Anfrage hängen
client.interceptors.request.use((config) => {
  const token = getToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// EINGANG: bei 401 - ausloggen und zur Login-Seite
const AUTH_URLS = ['/auth/login', '/auth/register']

client.interceptors.response.use(
  (response) => response,
  (error) => {
    const isAuthCall = AUTH_URLS.includes(error.config?.url)
    if (error.response?.status === 401 && !isAuthCall) {
      clearSession()                    // 🗑️ Token wegwerfen (abgelaufen/ungültig)
      window.location.href = '/login'   // 🚪 zurück zum Eingang
    }
    return Promise.reject(error)        // Fehler trotzdem weiterreichen
  },
)

// Fehlermeldung aus {"error": "..."} holen
export function errorMessage(err) {
    return err.response?.data?.error ?? err.message
}