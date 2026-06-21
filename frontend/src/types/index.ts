export interface ServiceInfo {
  name: string
  status: 'ONLINE' | 'OFFLINE' | 'RECOVERING' | 'DEGRADED'
  uptime: number
  lastCheck: string
  latency?: number
  error?: string
}

export interface Movie {
  id: string
  title: string
  genre: string
  year: number
  description: string
  posterUrl: string
  rating: number
}

export interface StreamProgress {
  movieId: string
  progress: number
  bitrate: number
  buffering: boolean
  quality: string
}

export interface Recommendation {
  movieId: string
  title: string
  score: number
  reason: string
}

export interface StreamEvent {
  id: string
  type: EventType
  service: string
  timestamp: string
  details: string
}

export type EventType =
  | 'SERVICE_UP'
  | 'SERVICE_DOWN'
  | 'SERVICE_RECOVERING'
  | 'SERVICE_RECOVERED'
  | 'SERVICE_RESTARTED'
  | 'LATENCY_SIMULATION'
  | 'ERROR_SIMULATION'
  | 'OPERATOR_ACTION'

export interface MonitoringMetrics {
  totalChecks: number
  failedChecks: number
  servicesOnline: number
  servicesOffline: number
  servicesDegraded: number
}

export const EVENT_COLORS: Record<EventType, string> = {
  SERVICE_UP: 'bg-green-500',
  SERVICE_DOWN: 'bg-red-500',
  SERVICE_RECOVERING: 'bg-yellow-500',
  SERVICE_RECOVERED: 'bg-green-400',
  SERVICE_RESTARTED: 'bg-blue-500',
  LATENCY_SIMULATION: 'bg-orange-500',
  ERROR_SIMULATION: 'bg-red-400',
  OPERATOR_ACTION: 'bg-purple-500',
}

export const STATUS_COLORS: Record<string, string> = {
  ONLINE: 'bg-green-500',
  OFFLINE: 'bg-red-500',
  RECOVERING: 'bg-yellow-500',
  DEGRADED: 'bg-orange-500',
}

export const STATUS_TEXT_COLORS: Record<string, string> = {
  ONLINE: 'text-green-400',
  OFFLINE: 'text-red-400',
  RECOVERING: 'text-yellow-400',
  DEGRADED: 'text-orange-400',
}
