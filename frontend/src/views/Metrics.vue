<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { useServices } from '../composables/useServices'
import { useEvents } from '../composables/useEvents'

const { services, metrics } = useServices()
const { events } = useEvents()

const onlineCount = computed(() => services.value.filter(s => s.status === 'ONLINE').length)
const offlineCount = computed(() => services.value.filter(s => s.status === 'OFFLINE').length)
const degradedCount = computed(() => services.value.filter(s => s.status === 'DEGRADED' || s.status === 'RECOVERING').length)

const eventTypeCounts = computed(() => {
  const counts: Record<string, number> = {}
  for (const e of events.value) {
    counts[e.type] = (counts[e.type] || 0) + 1
  }
  return counts
})

const avgRecoveryTime = computed(() => {
  const recoveryEvents = events.value.filter(e => e.type === 'SERVICE_RECOVERED')
  if (recoveryEvents.length === 0) return '0s'
  return `${recoveryEvents.length * 3}s estimado`
})
</script>

<template>
  <div class="p-6 space-y-6">
    <h2 class="text-2xl font-bold text-white">Métricas</h2>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="bg-gray-800 rounded-lg border border-gray-700 p-4">
        <div class="text-sm text-gray-400">Serviços Online</div>
        <div class="text-3xl font-bold text-green-400 mt-1">{{ onlineCount }}</div>
        <div class="text-xs text-gray-500 mt-1">de {{ services.length }} total</div>
      </div>
      <div class="bg-gray-800 rounded-lg border border-gray-700 p-4">
        <div class="text-sm text-gray-400">Serviços Offline</div>
        <div class="text-3xl font-bold text-red-400 mt-1">{{ offlineCount }}</div>
      </div>
      <div class="bg-gray-800 rounded-lg border border-gray-700 p-4">
        <div class="text-sm text-gray-400">Degradados</div>
        <div class="text-3xl font-bold text-orange-400 mt-1">{{ degradedCount }}</div>
      </div>
      <div class="bg-gray-800 rounded-lg border border-gray-700 p-4">
        <div class="text-sm text-gray-400">Tempo Médio de Recuperação</div>
        <div class="text-3xl font-bold text-blue-400 mt-1">{{ avgRecoveryTime }}</div>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <div class="bg-gray-800 rounded-lg border border-gray-700 p-4">
        <h3 class="text-lg font-semibold text-white mb-3">Health Checks</h3>
        <div class="space-y-3">
          <div>
            <div class="flex justify-between text-sm text-gray-400 mb-1">
              <span>Total de verificações</span>
              <span class="text-white font-mono">{{ metrics.totalChecks }}</span>
            </div>
            <div class="w-full bg-gray-700 rounded-full h-2">
              <div
                class="bg-blue-500 h-2 rounded-full"
                :style="{ width: Math.min(100, (metrics.totalChecks / 100) * 100) + '%' }"
              ></div>
            </div>
          </div>
          <div>
            <div class="flex justify-between text-sm text-gray-400 mb-1">
              <span>Falhas detectadas</span>
              <span class="text-red-400 font-mono">{{ metrics.failedChecks }}</span>
            </div>
            <div class="w-full bg-gray-700 rounded-full h-2">
              <div
                class="bg-red-500 h-2 rounded-full"
                :style="{ width: metrics.totalChecks > 0 ? (metrics.failedChecks / metrics.totalChecks) * 100 + '%' : '0%' }"
              ></div>
            </div>
          </div>
        </div>
      </div>

      <div class="bg-gray-800 rounded-lg border border-gray-700 p-4">
        <h3 class="text-lg font-semibold text-white mb-3">Eventos por Tipo</h3>
        <div class="space-y-2">
          <div
            v-for="(count, type) in eventTypeCounts"
            :key="type"
            class="flex justify-between items-center"
          >
            <span class="text-sm text-gray-300">{{ type }}</span>
            <span class="text-sm font-mono text-white">{{ count }}</span>
          </div>
          <div v-if="Object.keys(eventTypeCounts).length === 0" class="text-gray-500 text-sm">
            Nenhum evento registrado
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
