import { createRouter, createWebHistory } from 'vue-router'
import General from '../components/general.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'general',
      component: General,
      redirect: '/dashboard',
      children: [
        {
          path: '/dashboard',
          name: 'dashboard',
          component: () => import('../views/dashboard/index.vue'),
        },
        {
          path: '/target_grp',
          name: 'target_grp',
          component: () => import('../views/target_grp/index.vue'),
        },
        {
          path: '/target',
          name: 'target',
          component: () => import('../views/target/index.vue'),
        },
        {
          path: '/target/:targetId/dashboard',
          name: 'target_dashboard',
          component: () => import('../views/target/dashboard.vue'),
        }
      ]
    },
    // {
    //   path: '/about',
    //   name: 'about',
    //   // route level code-splitting
    //   // this generates a separate chunk (About.[hash].js) for this route
    //   // which is lazy-loaded when the route is visited.
    //   component: () => import('../views/AboutView.vue'),
    // },
  ],
})

export default router
