<script setup lang="ts">
import { ref, computed } from 'vue'
import { useEvents } from '../composables/useEvents'
import EventTimeline from '../components/EventTimeline.vue'

const { events } = useEvents()
const filterType = ref<string>('')

const filteredEvents = computed(() => {
  if (!filterType.value) return events.value
  return events.value.filter(e => e.type === filterType.value)
})

const eventTypes = [
  { value: '', label: 'Todos' },
  { value: 'SERVICE_UP', label: 'Online' },
  { value: 'SERVICE_DOWN', label: 'Offline' },
  { value: 'SERVICE_RECOVERING', label: 'Recuperando' },
  { value: 'SERVICE_RECOVERED', label: 'Recuperado' },
  { value: 'SERVICE_RESTARTED', label: 'Reiniciado' },
  { value: 'LATENCY_SIMULATION', label: 'Lentidão' },
  { value: 'ERROR_SIMULATION', label: 'Erro' },
  { value: 'OPERATOR_ACTION', label: 'Operador' },
]
</script>

<template>
  <div class="p-6 space-y-4">
    <div class="flex items-center justify-between">
      <h2 class="text-2xl font-bold text-white">Timeline de Eventos</h2>
      <select
        v-model="filterType"
        class="bg-gray-800 text-white border border-gray-700 rounded px-3 py-1.5 text-sm"
      >
        <option v-for="opt in eventTypes" :key="opt.value" :value="opt.value">
          {{ opt.label }}
        </option>
      </select>
    </div>
    <div class="text-sm text-gray-500">
      {{ filteredEvents.length }} eventos encontrados
    </div>
    <EventTimeline :events="filteredEvents" />
  </div>
</template>
