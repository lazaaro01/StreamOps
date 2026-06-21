import { ref, onMounted, onUnmounted } from 'vue'
import type { ServiceInfo, MonitoringMetrics } from '../types'
import { useApi } from './useApi'

const services = ref<ServiceInfo[]>([])
const metrics = ref<MonitoringMetrics>({ totalChecks: 0, failedChecks: 0, servicesOnline: 0, servicesOffline: 0, servicesDegraded: 0 })
const loading = ref(false)

export function useServices() {
  const { get, post } = useApi()
  let interval: ReturnType<typeof setInterval> | null = null

  async function fetchServices() {
    try {
      services.value = await get<ServiceInfo[]>('/services')
    } catch {
      console.warn('Failed to fetch services list')
    }
    try {
      metrics.value = await get<MonitoringMetrics>('/monitoring/metrics')
    } catch {
      console.warn('Failed to fetch monitoring metrics')
    }
    loading.value = false
  }

  async function toggleService(name: string) {
    try {
      await post(`/services/${name}/toggle`)
      await fetchServices()
    } catch (e) {
      console.error('Failed to toggle service', e)
    }
  }

  async function simulateLatency(name: string, ms: number = 2000) {
    try {
      await post(`/services/${name}/simulate/latency?ms=${ms}`)
      await fetchServices()
    } catch (e) {
      console.error('Failed to simulate latency', e)
    }
  }

  async function simulateError(name: string) {
    try {
      await post(`/services/${name}/simulate/error`)
      await fetchServices()
    } catch (e) {
      console.error('Failed to simulate error', e)
    }
  }

  async function resetService(name: string) {
    try {
      await post(`/services/${name}/simulate/reset`)
      await fetchServices()
    } catch (e) {
      console.error('Failed to reset service', e)
    }
  }

  onMounted(() => {
    fetchServices()
    interval = setInterval(fetchServices, 3000)
  })

  onUnmounted(() => {
    if (interval) clearInterval(interval)
  })

  return {
    services,
    metrics,
    loading,
    fetchServices,
    toggleService,
    simulateLatency,
    simulateError,
    resetService,
  }
}
