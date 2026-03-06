import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      redirect: '/dashboard',
    },
    {
      path: '/dashboard',
      name: 'Dashboard',
      component: () => import('@/views/Dashboard.vue'),
      meta: { title: '仪表盘', icon: 'Odometer' },
    },
    {
      path: '/questions',
      name: 'Questions',
      component: () => import('@/views/QuestionBank.vue'),
      meta: { title: '题库管理', icon: 'Document' },
    },
    {
      path: '/learn',
      name: 'Learn',
      component: () => import('@/views/Learning.vue'),
      meta: { title: '开始学习', icon: 'Reading' },
    },
    {
      path: '/knowledge',
      name: 'Knowledge',
      component: () => import('@/views/Knowledge.vue'),
      meta: { title: '知识区', icon: 'Collection' },
    },
    {
      path: '/wrong-book',
      name: 'WrongBook',
      component: () => import('@/views/WrongBook.vue'),
      meta: { title: '错题本', icon: 'DocumentDelete' },
    },
    {
      path: '/ai-chat',
      name: 'AIChat',
      component: () => import('@/views/AIChat.vue'),
      meta: { title: 'AI 对话', icon: 'ChatDotRound' },
    },
    {
      path: '/learning-path',
      name: 'LearningPath',
      component: () => import('@/views/LearningPath.vue'),
      meta: { title: '学习路径', icon: 'Share' },
    },
    {
      path: '/sprint',
      name: 'Sprint',
      component: () => import('@/views/SprintMode.vue'),
      meta: { title: '考前冲刺', icon: 'Timer' },
    },
    {
      path: '/stats',
      name: 'Stats',
      component: () => import('@/views/Statistics.vue'),
      meta: { title: '学习统计', icon: 'DataAnalysis' },
    },
    {
      path: '/settings',
      name: 'Settings',
      component: () => import('@/views/Settings.vue'),
      meta: { title: '设置', icon: 'Setting' },
    },
  ],
})

export default router
