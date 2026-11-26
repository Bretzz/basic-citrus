import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: () => import('@/views/FolderView.vue'),
    },
    {
      path: '/folder/:path(.*)*',
      name: 'folder',
      component: () => import('@/views/FolderView.vue'),
    },
  ],
})

export default router