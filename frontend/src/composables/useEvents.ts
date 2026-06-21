import { ref, onMounted, onUnmounted } from 'vue'
import type { StreamEvent } from '../types'
import { useApi } from './useApi'

const events = ref<StreamEvent[]>([])
const loading = ref(false)

export function useEvents() {
  const { get } = useApi()
  let interval: ReturnType<typeof setInterval> | null = null

  async function fetchEvents() {
    try {
      events.value = await get<StreamEvent[]>('/events?limit=50')
    } catch {
      console.warn('Failed to fetch events')
    } finally {
      loading.value = false
    }
  }

  onMounted(() => {
    fetchEvents()
    interval = setInterval(fetchEvents, 3000)
  })

  onUnmounted(() => {
    if (interval) clearInterval(interval)
  })

  return {
    events,
    loading,
    fetchEvents,
  }
}
