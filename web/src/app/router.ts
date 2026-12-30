import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { detour } from '@/features/auth/auth'
import { useSessionStore } from '@/stores/session'

const stub = () => import('@/pages/StubPage.vue')

// Development-only pages; they are not part of the production build.
const devRoutes: RouteRecordRaw[] = [
  {
    path: '/dev/stream/:matchId?',
    name: 'dev-stream',
    component: () => import('@/pages/DevStreamPage.vue'),
    meta: { tab: 'home', inner: true },
  },
  {
    path: '/dev/ui',
    name: 'dev-ui',
    component: () => import('@/pages/DevUiPage.vue'),
  },
]

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: () => import('@/pages/HomePage.vue'),
      meta: { tab: 'home' },
    },

    {
      path: '/matches/:matchId',
      name: 'match',
      component: () => import('@/pages/MatchPage.vue'),
      meta: { tab: 'home', inner: true },
    },

    {
      path: '/leagues',
      name: 'leagues',
      component: () => import('@/pages/LeaguePage.vue'),
      meta: { tab: 'leagues' },
    },

    {
      path: '/teams/:teamId',
      name: 'team',
      component: () => import('@/pages/TeamPage.vue'),
      meta: { tab: 'leagues', inner: true },
    },

    {
      path: '/players/:playerId',
      name: 'player',
      component: () => import('@/pages/PlayerPage.vue'),
      meta: { tab: 'leagues', inner: true },
    },

    {
      path: '/matches/:matchId/simulator',
      name: 'simulator',
      component: () => import('@/pages/SimulatorPage.vue'),
      meta: { tab: 'simulator', inner: true },
    },
    {
      path: '/simulator',
      name: 'simulator-pick',
      component: () => import('@/pages/SimulatorPickPage.vue'),
      meta: { tab: 'simulator' },
    },
    {
      path: '/search',
      name: 'search',
      component: () => import('@/pages/SearchPage.vue'),
      meta: { tab: 'search', title: 'Поиск' },
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/pages/AuthPage.vue'),
      meta: { bare: true },
    },

    {
      path: '/forgot',
      name: 'forgot',
      component: () => import('@/pages/AuthPage.vue'),
      meta: { bare: true },
    },

    // Screens from the mockup that are not built yet
    {
      path: '/settings',
      name: 'settings',
      component: () => import('@/pages/SettingsPage.vue'),
      meta: { tab: 'profile', signedIn: true },
    },
    {
      path: '/favorites',
      name: 'favorites',
      component: () => import('@/pages/FavoritesPage.vue'),
      meta: { tab: 'favorites', inner: true, signedIn: true },
    },
    { path: '/notifications', component: stub, meta: { inner: true, stubTitle: 'Уведомления' } },
    ...(import.meta.env.DEV ? devRoutes : []),
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('@/pages/NotFoundPage.vue'),
    },
  ],
})

// Профиль is for the signed in, and Вход for guests
router.beforeEach((to) => detour(to, useSessionStore().signedIn) ?? true)
