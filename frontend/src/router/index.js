import { createRouter, createWebHistory } from 'vue-router'
import BoardsView from '../views/BoardsView.vue'
import BoardView from '../views/BoardView.vue'
import LoginView from '@/views/LoginView.vue'
import { isAuthenticated } from '@/api/session.js'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/login', name: 'login', component: LoginView },
    { path: '/', name: 'boards', component: BoardsView , meta: { requiresAuth: true },},
    { path: '/boards/:id', name: 'board', component: BoardView, props: true , meta: { requiresAuth: true },},
  ],
})

// Türsteher: läuft vor JEDEM Seitenwechsel
router.beforeEach((to) => {
  // Geschützte Seite ohne Token → Login (und merken, wohin es gehen sollte)
  if (to.meta.requiresAuth && !isAuthenticated()) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  // Eingeloggt, aber auf /login → direkt zur Übersicht
  if (to.name === 'login' && isAuthenticated()) {
    return { name: 'boards' }
  }
})

export default router