import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import Dashboard from './views/Dashboard.vue'
import Timeline from './views/Timeline.vue'
import Metrics from './views/Metrics.vue'
import Movies from './views/Movies.vue'
import './style.css'

const routes = [
  { path: '/', component: Dashboard },
  { path: '/timeline', component: Timeline },
  { path: '/metrics', component: Metrics },
  { path: '/movies', component: Movies },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

createApp(App).use(router).mount('#app')
