import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import AppLayout from '@/layouts/AppLayout.vue'
import AuthLayout from '@/layouts/AuthLayout.vue'
import { useAuth } from '@/composables/useAuth'
import { useSite } from '@/composables/useSite'

declare module 'vue-router' {
  interface RouteMeta {
    requiresAuth?: boolean
    requiresAdmin?: boolean
    guest?: boolean
    noindex?: boolean
    titleKey?: string
  }
}

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    component: AuthLayout,
    children: [
      {
        path: '',
        name: 'login',
        component: () => import('@/views/auth/login.vue'),
        meta: { guest: true, titleKey: 'auth.login' },
      },
    ],
  },
  {
    path: '/',
    component: AppLayout,
    children: [
      {
        path: 'account/password',
        name: 'account-password',
        component: () => import('@/views/account/password.vue'),
        meta: { requiresAuth: true, titleKey: 'auth.change_password' },
      },
      {
        path: 'users',
        name: 'admin-users',
        component: () => import('@/views/admin/users.vue'),
        meta: { requiresAuth: true, requiresAdmin: true, titleKey: 'users.title' },
      },
      {
        path: 'branches',
        name: 'admin-branches',
        component: () => import('@/views/admin/branches.vue'),
        meta: { requiresAuth: true, requiresAdmin: true, titleKey: 'branches.title' },
      },
      {
        path: 'edit',
        name: 'wiki-edit',
        component: () => import('@/views/wiki/edit.vue'),
        meta: { requiresAuth: true, titleKey: 'page.edit' },
      },
      {
        path: 'history',
        name: 'wiki-history',
        component: () => import('@/views/wiki/history.vue'),
        meta: { noindex: true, titleKey: 'page.history' },
      },
      {
        path: 'files/:rest(.*)?',
        name: 'files',
        component: () => import('@/views/wiki/files.vue'),
        meta: { requiresAuth: true, titleKey: 'files.title' },
      },
      {
        path: 'b/:branch/files/:rest(.*)?',
        name: 'branch-files',
        component: () => import('@/views/wiki/files.vue'),
        meta: { requiresAuth: true, titleKey: 'files.title' },
      },
      {
        path: 'b/:branch',
        name: 'wiki-branch',
        component: () => import('@/views/wiki/page.vue'),
      },
      {
        path: 'b/:branch/:slug(.*)',
        name: 'wiki-branch-page',
        component: () => import('@/views/wiki/page.vue'),
      },
      {
        path: '',
        name: 'wiki-home',
        component: () => import('@/views/wiki/page.vue'),
      },
      {
        path: ':slug(.*)',
        name: 'wiki-page',
        component: () => import('@/views/wiki/page.vue'),
      },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, saved) {
    if (saved) {
      return saved
    }

    if (to.hash) {
      return { el: to.hash, top: 72, behavior: 'smooth' }
    }

    if (to.path === from.path) {
      return false
    }

    return { top: 0 }
  },
})

router.beforeEach(async (to) => {
  const site = useSite()
  const auth = useAuth()

  if (!site.ready.value) {
    await site.fetchSite()
  }

  if (!auth.ready.value) {
    await auth.fetchMe()
  }

  if (to.meta.guest && auth.isAuthenticated.value) {
    return { path: '/' }
  }

  if (to.meta.requiresAuth && !auth.isAuthenticated.value) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }

  if (to.meta.requiresAdmin && !auth.isAdmin.value) {
    return { path: '/' }
  }

  return true
})

export default router
