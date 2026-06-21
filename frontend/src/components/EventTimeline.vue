<script setup lang="ts">
import type { StreamEvent } from '../types'
import { EVENT_COLORS } from '../types'

const props = defineProps<{
  events: StreamEvent[]
}>()

function formatTimestamp(ts: string): string {
  const d = new Date(ts)
  return d.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

function getEventIcon(type: string): string {
  const icons: Record<string, string> = {
    SERVICE_UP: '↑',
    SERVICE_DOWN: '↓',
    SERVICE_RECOVERING: '⟳',
    SERVICE_RECOVERED: '✓',
    SERVICE_RESTARTED: '↻',
    LATENCY_SIMULATION: '◷',
    ERROR_SIMULATION: '✕',
    OPERATOR_ACTION: '⚑',
  }
  return icons[type] || '●'
}
</script>

<template>
  <div class="space-y-1">
    <div
      v-for="event in events"
      :key="event.id"
      class="flex items-start gap-3 px-3 py-2 rounded-lg bg-gray-800/50 hover:bg-gray-800 transition-colors"
    >
      <span
        class="w-6 h-6 rounded-full flex items-center justify-center text-xs mt-0.5"
        :class="EVENT_COLORS[event.type] || 'bg-gray-600'"
      >
        {{ getEventIcon(event.type) }}
      </span>
      <div class="flex-1 min-w-0">
        <div class="flex items-center gap-2">
          <span class="text-sm font-medium text-white">{{ event.service }}</span>
          <span class="text-xs px-1.5 py-0.5 rounded bg-gray-700 text-gray-300">
            {{ event.type }}
          </span>
        </div>
        <div v-if="event.details" class="text-xs text-gray-400 mt-0.5 truncate">
          {{ typeof event.details === 'string' ? event.details : JSON.stringify(event.details) }}
        </div>
      </div>
      <span class="text-xs text-gray-500 whitespace-nowrap">{{ formatTimestamp(event.timestamp) }}</span>
    </div>
    <div v-if="events.length === 0" class="text-center py-8 text-gray-500">
      Nenhum evento registrado
    </div>
  </div>
</template>
