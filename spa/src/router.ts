import { createRouter, createWebHistory } from 'vue-router'
import personRoutes from './person/person.routes'
import { useUserAccessStore } from './access/access.store'

const router = createRouter({
  // the spa's mount point comes from APP_BASE (see vite.config.ts)
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      meta: {
        title: 'Home',
        icon: 'fad-home-alt',
        inSidebar: true,
        sortPosition: 1,
      },
      component: () => import('@/Home.vue'),
    },
    {
      path: '/uploads',
      name: 'uploads',
      meta: {
        title: 'Uploads',
        icon: 'fad-cubes',
        inSidebar: true,
        sortPosition: 2,
      },
      component: () => import('@/uploads/Uploads.vue'),
    },
    ...personRoutes,
    {
      path: '/login',
      name: 'login',
      meta: {
        title: 'Login',
        isPublic: true,
        isBarebones: true,
        showSidebar: false,
      },
      component: () => import('@/access/Login.vue'),
    },
    {
      // the sidebar's logout link; the server ends the session and we head back to the login screen
      path: '/logout',
      name: 'logout',
      component: { render: () => null },
      beforeEnter: () => {
        useUserAccessStore().logout()
        return false
      },
    },
  ],
})

// loaded once, before the first navigation is let through
let sessionLoaded: Promise<void> | undefined

// everything but the login screen needs a session; the login screen comes back here afterwards
router.beforeEach(async (to) => {
  const access = useUserAccessStore()
  await (sessionLoaded ??= access.load())
  if (to.meta.isPublic || access.isLoggedIn) {
    return
  }
  return { name: 'login', query: { next: to.fullPath } }
})

export default router
