<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useApi } from '../composables/useApi'
import type { Movie } from '../types'

const { get } = useApi()
const movies = ref<Movie[]>([])
const selectedGenre = ref('')
const loading = ref(true)

const genres = ['', 'Action', 'Animation', 'Crime', 'Drama', 'Fantasy', 'Sci-Fi']

const filteredMovies = ref<Movie[]>([])

async function fetchMovies() {
  loading.value = true
  try {
    const path = selectedGenre.value ? `/movies?genre=${selectedGenre.value}` : '/movies'
    movies.value = await get<Movie[]>(path)
    filteredMovies.value = movies.value
  } catch (e) {
    console.error('Failed to fetch movies', e)
  } finally {
    loading.value = false
  }
}

onMounted(fetchMovies)
</script>

<template>
  <div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
      <h2 class="text-2xl font-bold text-white">Catálogo de Filmes</h2>
      <select
        v-model="selectedGenre"
        @change="fetchMovies"
        class="bg-gray-800 text-white border border-gray-700 rounded px-3 py-1.5 text-sm"
      >
        <option value="">Todos os gêneros</option>
        <option v-for="g in genres" :key="g" :value="g">{{ g || 'Todos' }}</option>
      </select>
    </div>

    <div v-if="loading" class="text-center py-12 text-gray-400">Carregando...</div>

    <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
      <div
        v-for="movie in filteredMovies"
        :key="movie.id"
        class="bg-gray-800 rounded-lg border border-gray-700 overflow-hidden hover:border-gray-600 transition-colors"
      >
        <div class="h-32 bg-gradient-to-br from-blue-900 to-purple-900 flex items-center justify-center">
          <span class="text-4xl">FILM</span>
        </div>
        <div class="p-3">
          <h3 class="font-semibold text-white truncate">{{ movie.title }}</h3>
          <div class="flex items-center gap-2 mt-1 text-xs text-gray-400">
            <span>{{ movie.year }}</span>
            <span>•</span>
            <span>{{ movie.genre }}</span>
            <span>•</span>
            <span class="text-yellow-400">{{ movie.rating }}</span>
          </div>
          <p class="text-xs text-gray-500 mt-2 line-clamp-2">{{ movie.description }}</p>
        </div>
      </div>
    </div>
  </div>
</template>
