<template>
  <header class="topbar">
    <RouterLink to="/" class="logo">🗂️ Kanban</RouterLink>

    <div v-if="session.user" class="user">
      👤 {{ session.user.username }}
      <button @click="onLogout">Logout</button>
    </div>
  </header>

  <main class="content">
    <RouterView />
  </main>
</template>

<script>
import { session } from '@/api/session'
import { verify, logout } from '@/api/auth'

export default {
  name: 'App',
  data() {
    return { session } // 🔄 reaktiv → Name erscheint/verschwindet automatisch
  },
  async created() {
    // Beim Start: Ist das gespeicherte Token noch gültig?
    if (session.token) {
      try {
        session.user = await verify()
      } catch {
        // ungültig → der 401-Interceptor leitet bereits zum Login um
      }
    }
  },
  methods: {
    onLogout() {
      logout()
      this.$router.push({ name: 'login' })
    },
  },
}
</script>

<style scoped>
.topbar {
  background: #0b57d0;
  padding: 0.75rem 1.5rem;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.logo {
  color: #fff;
  font-weight: 700;
  font-size: 1.2rem;
  text-decoration: none;
}
.user {
  color: #fff;
  display: flex;
  gap: 0.75rem;
  align-items: center;
}
.content {
  padding: 1.5rem;
}
</style>