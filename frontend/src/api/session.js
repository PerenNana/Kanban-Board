import { reactive } from 'vue'

const TOKEN_KEY = 'kanban_token'
const USER_KEY = 'kanban_user'

function loadUser() {
  try {
    return JSON.parse(localStorage.getItem(USER_KEY))
  } catch {
    return null
  }
}

// 🔄 reaktiv: ändert sich etwas, aktualisiert Vue alle Stellen, die es anzeigen
export const session = reactive({
  token: localStorage.getItem(TOKEN_KEY),
  user: loadUser(),
})

export function setSession(token, user) {
  session.token = token
  session.user = user
  localStorage.setItem(TOKEN_KEY, token)
  localStorage.setItem(USER_KEY, JSON.stringify(user))
}

export function clearSession() {
  session.token = null
  session.user = null
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
}

export const getToken = () => session.token
export const isAuthenticated = () => !!session.token