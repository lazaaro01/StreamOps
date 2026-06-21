<script setup lang="ts">
import { RouterView, RouterLink, useRoute } from 'vue-router'

const route = useRoute()

const navLinks = [
  { path: '/', label: 'Dashboard', icon: '⊞' },
  { path: '/timeline', label: 'Eventos', icon: '≡' },
  { path: '/metrics', label: 'Métricas', icon: '◉' },
  { path: '/movies', label: 'Catálogo', icon: '♪' },
]
</script>

<template>
  <div class="flex h-screen bg-gray-900">
    <aside class="w-64 bg-gray-800 border-r border-gray-700 flex flex-col">
      <div class="p-4 border-b border-gray-700">
        <h1 class="text-xl font-bold text-blue-400">StreamOps</h1>
        <p class="text-xs text-gray-400 mt-1">Plataforma de Streaming Resiliente</p>
      </div>
      <nav class="flex-1 p-4 space-y-2">
        <RouterLink
          v-for="link in navLinks"
          :key="link.path"
          :to="link.path"
          class="flex items-center gap-3 px-3 py-2 rounded-lg transition-colors"
          :class="route.path === link.path ? 'bg-blue-600 text-white' : 'text-gray-300 hover:bg-gray-700'"
        >
          <span>{{ link.icon }}</span>
          <span>{{ link.label }}</span>
        </RouterLink>
      </nav>
      <div class="p-4 border-t border-gray-700 text-xs text-gray-500">
        StreamOps v1.0.0
      </div>
    </aside>
    <main class="flex-1 overflow-auto">
      <RouterView />
    </main>
  </div>
</template>
