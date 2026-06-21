<script setup lang="ts">
import { useServices } from '../composables/useServices'
import { useEvents } from '../composables/useEvents'
import ServiceCard from '../components/ServiceCard.vue'
import EventTimeline from '../components/EventTimeline.vue'

const { services, metrics, toggleService, simulateLatency, simulateError, resetService } = useServices()
const { events } = useEvents()
</script>

<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h2 class="text-2xl font-bold text-white">Dashboard</h2>
      <div class="flex gap-4 text-sm">
        <div class="flex items-center gap-1">
          <span class="w-2 h-2 rounded-full bg-green-500"></span>
          <span class="text-gray-400">{{ metrics.servicesOnline }} online</span>
        </div>
        <div class="flex items-center gap-1">
          <span class="w-2 h-2 rounded-full bg-red-500"></span>
          <span class="text-gray-400">{{ metrics.servicesOffline }} offline</span>
        </div>
        <div class="flex items-center gap-1">
          <span class="w-2 h-2 rounded-full bg-orange-500"></span>
          <span class="text-gray-400">{{ metrics.servicesDegraded }} degradado</span>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <ServiceCard
        v-for="svc in services"
        :key="svc.name"
        :service="svc"
        @toggle="toggleService"
        @latency="simulateLatency"
        @error="simulateError"
        @reset="resetService"
      />
    </div>

    <div>
      <h3 class="text-lg font-semibold text-white mb-3">Eventos Recentes</h3>
      <EventTimeline :events="events.slice(0, 15)" />
    </div>
  </div>
</template>
