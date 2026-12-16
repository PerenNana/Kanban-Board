// Gemeinsame Axios-Instanz
import axios from 'axios'

export const client = axios.create({
    baseURL: '/api/v2',
    headers: { 'Content-Type': 'application/json' },
})

// Fehlermeldung aus {"error": "..."} holen
export function errorMessage(err) {
    return err.response?.data?.error ?? err.message
}