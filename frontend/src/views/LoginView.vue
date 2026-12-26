<template>
  <section class="login">
    <h1>{{ mode === 'login' ? '🔑 Einloggen' : '📝 Registrieren' }}</h1>

    <form @submit.prevent="submit">
      <label>
        Benutzername
        <input v-model.trim="username" autocomplete="username" required />
      </label>

      <label>
        Passwort
        <input
          v-model="password"
          type="password"
          :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
          required
        />
      </label>

      <p v-if="error" class="error">❌ {{ error }}</p>

      <button type="submit" :disabled="loading">
        {{ loading ? '⏳ …' : mode === 'login' ? 'Einloggen' : 'Konto anlegen' }}
      </button>
    </form>

    <p class="switch">
      <template v-if="mode === 'login'">
        Noch kein Konto?
        <a href="#" @click.prevent="toggle">Registrieren</a>
      </template>
      <template v-else>
        Schon registriert?
        <a href="#" @click.prevent="toggle">Einloggen</a>
      </template>
    </p>
  </section>
</template>

<script>
import { login, register } from '@/api/auth'
import { errorMessage } from '@/api/client'

export default {
  name: 'LoginView',
  data() {
    return {
      mode: 'login', // 'login' | 'register'
      username: '',
      password: '',
      error: null,
      loading: false,
    }
  },
  methods: {
    toggle() {
      this.mode = this.mode === 'login' ? 'register' : 'login'
      this.error = null
    },
    async submit() {
      this.loading = true
      this.error = null
      try {
        if (this.mode === 'register') {
          await register(this.username, this.password)
        }
        await login(this.username, this.password) // nach Registrierung direkt einloggen
        this.$router.push(this.$route.query.redirect || '/')
      } catch (err) {
        this.error = errorMessage(err)
      } finally {
        this.loading = false
      }
    },
  },
}
</script>

<style scoped>
.login {
  max-width: 340px;
  margin: 3rem auto;
  background: #fff;
  padding: 1.5rem;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.15);
}
form {
  display: grid;
  gap: 0.75rem;
}
label {
  display: grid;
  gap: 0.25rem;
  font-size: 0.9rem;
}
.error {
  color: #c5221f;
  margin: 0;
}
.switch {
  margin-top: 1rem;
  font-size: 0.9rem;
}
</style>