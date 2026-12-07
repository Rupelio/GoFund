import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth.js'
import { isNativeApp } from '../services/nativeNotifications.js'

const routes = [
  {
    path: '/apresentacao',
    name: 'landing',
    component: () => import('../views/LandingView.vue'),
    meta: { public: true },
  },
  {
    path: '/privacidade',
    name: 'privacy',
    component: () => import('../views/PrivacyView.vue'),
    meta: { public: true },
  },
  {
    path: '/termos',
    name: 'terms',
    component: () => import('../views/TermsView.vue'),
    meta: { public: true },
  },
  {
    path: '/login',
    name: 'login',
    component: () => import('../views/LoginView.vue'),
    meta: { guest: true },
  },
  {
    path: '/register',
    name: 'register',
    component: () => import('../views/RegisterView.vue'),
    meta: { guest: true },
  },
  {
    path: '/forgot-password',
    name: 'forgot-password',
    component: () => import('../views/ForgotPasswordView.vue'),
    meta: { guest: true },
  },
  {
    path: '/reset-password',
    name: 'reset-password',
    component: () => import('../views/ResetPasswordView.vue'),
    meta: { guest: true },
  },
  {
    path: '/',
    component: () => import('../layouts/DashboardLayout.vue'),
    children: [
      {
        path: '',
        name: 'dashboard',
        component: () => import('../views/DashboardView.vue'),
        meta: { publicRoot: true },
      },
      {
        path: 'assistente',
        alias: ['guardiao', 'guardian'],
        redirect: '/',
      },
      {
        path: 'transactions',
        name: 'transactions',
        component: () => import('../views/TransactionsView.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'accounts',
        name: 'accounts',
        component: () => import('../views/AccountsView.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'budgets',
        name: 'budgets',
        component: () => import('../views/BudgetsView.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'goals',
        name: 'goals',
        component: () => import('../views/GoalsView.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'investments',
        name: 'investments',
        component: () => import('../views/InvestmentsView.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'projection',
        name: 'projection',
        component: () => import('../views/ProjectionView.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'reports',
        name: 'reports',
        component: () => import('../views/ReportsView.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'installments',
        name: 'installments',
        component: () => import('../views/InstallmentsView.vue'),
        meta: { requiresAuth: true },
      },
      {
        path: 'settings',
        name: 'settings',
        component: () => import('../views/SettingsView.vue'),
        meta: { requiresAuth: true },
      },
    ],
  },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  },
})

router.beforeEach((to) => {
  const queryResetToken = typeof to.query?.['reset-token'] === 'string'
    ? to.query['reset-token']
    : (typeof to.query?.token === 'string' ? to.query.token : '')
  if (to.path === '/' && queryResetToken) {
    return { name: 'reset-password', query: { 'reset-token': queryResetToken } }
  }

  const auth = useAuthStore()
  auth.error = ''
  if (to.meta.publicRoot && !auth.isAuthenticated && isNativeApp()) {
    return { name: 'login' }
  }
  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { name: 'login' }
  }
  if (to.meta.guest && auth.isAuthenticated) {
    return { name: 'dashboard' }
  }
})

export default router
