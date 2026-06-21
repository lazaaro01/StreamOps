<script setup lang="ts">
import type { ServiceInfo } from '../types'
import { STATUS_COLORS, STATUS_TEXT_COLORS } from '../types'

const props = defineProps<{
  service: ServiceInfo
}>()

const emit = defineEmits<{
  toggle: [name: string]
  latency: [name: string]
  error: [name: string]
  reset: [name: string]
}>()

function formatUptime(seconds: number): string {
  if (seconds < 60) return `${seconds}s`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m ${seconds % 60}s`
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  return `${h}h ${m}m`
}

function formatServiceName(name: string): string {
  return name
    .split('-')
    .map(w => w.charAt(0).toUpperCase() + w.slice(1))
    .join(' ')
}
</script>

<template>
  <div
    class="bg-gray-800 rounded-lg border border-gray-700 p-4"
    :class="{
      'border-green-500/30': service.status === 'ONLINE',
      'border-red-500/30': service.status === 'OFFLINE',
      'border-yellow-500/30': service.status === 'RECOVERING',
      'border-orange-500/30': service.status === 'DEGRADED',
    }"
  >
    <div class="flex items-center justify-between mb-3">
      <div class="flex items-center gap-2">
        <span
          class="w-3 h-3 rounded-full"
          :class="STATUS_COLORS[service.status] || 'bg-gray-500'"
        ></span>
        <h3 class="font-semibold text-white">{{ formatServiceName(service.name) }}</h3>
      </div>
      <span
        class="text-xs font-medium px-2 py-0.5 rounded"
        :class="STATUS_TEXT_COLORS[service.status] || 'text-gray-400'"
      >
        {{ service.status }}
      </span>
    </div>

    <div class="space-y-1 text-sm text-gray-400 mb-3">
      <div class="flex justify-between">
        <span>Uptime</span>
        <span class="text-gray-300">{{ formatUptime(service.uptime) }}</span>
      </div>
      <div class="flex justify-between">
        <span>Latência</span>
        <span class="text-gray-300">{{ service.latency ?? '-' }}ms</span>
      </div>
      <div v-if="service.error" class="text-red-400 text-xs mt-1 truncate">
        {{ service.error }}
      </div>
    </div>

    <div class="grid grid-cols-2 gap-2">
      <button
        @click="emit('toggle', service.name)"
        class="px-2 py-1.5 text-xs rounded bg-gray-700 hover:bg-gray-600 transition-colors"
        :class="service.status === 'OFFLINE' ? 'text-green-400' : 'text-red-400'"
      >
        {{ service.status === 'OFFLINE' ? 'Ativar' : 'Desligar' }}
      </button>
      <button
        @click="emit('latency', service.name)"
        class="px-2 py-1.5 text-xs rounded bg-gray-700 hover:bg-gray-600 text-orange-400 transition-colors"
      >
        Lentidão
      </button>
      <button
        @click="emit('error', service.name)"
        class="px-2 py-1.5 text-xs rounded bg-gray-700 hover:bg-gray-600 text-red-400 transition-colors"
      >
        Erro
      </button>
      <button
        @click="emit('reset', service.name)"
        class="px-2 py-1.5 text-xs rounded bg-gray-700 hover:bg-gray-600 text-blue-400 transition-colors"
      >
        Reset
      </button>
    </div>
  </div>
</template>
