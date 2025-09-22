<template>
  <div class="px-4 py-6 sm:px-0">
    <div class="mb-6">
      <h1 class="text-3xl font-bold text-gray-900">Dashboard</h1>
      <p class="text-gray-600 mt-2">Welcome to your Go-NAS-Apps system</p>
    </div>

    <!-- System Stats -->
    <div v-if="authStore.isAuthenticated" class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
      <div class="bg-white shadow rounded-lg p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <svg class="h-8 w-8 text-blue-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z"></path>
            </svg>
          </div>
          <div class="ml-4">
            <h3 class="text-lg font-medium text-gray-900">CPU Usage</h3>
            <p class="text-2xl font-bold text-blue-600">{{ systemStore.systemInfo?.cpu_usage?.toFixed(1) }}%</p>
          </div>
        </div>
      </div>

      <div class="bg-white shadow rounded-lg p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <svg class="h-8 w-8 text-green-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 8h14M5 8a2 2 0 110-4h14a2 2 0 110 4M5 8v10a2 2 0 002 2h10a2 2 0 002-2V8m-9 4h4"></path>
            </svg>
          </div>
          <div class="ml-4">
            <h3 class="text-lg font-medium text-gray-900">Memory</h3>
            <p class="text-2xl font-bold text-green-600">{{ systemStore.systemInfo?.memory_usage?.toFixed(1) }}%</p>
            <p class="text-sm text-gray-500">{{ formatBytes(getMemoryUsage(systemStore.systemInfo?.memory_usage || 0).used) }} / {{ formatBytes(getMemoryUsage(systemStore.systemInfo?.memory_usage || 0).total) }}</p>
          </div>
        </div>
      </div>

      <div class="bg-white shadow rounded-lg p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <svg class="h-8 w-8 text-orange-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 7v10c0 2.21 3.582 4 8 4s8-1.79 8-4V7M4 7c0 2.21 3.582 4 8 4s8-1.79 8-4M4 7c0-2.21 3.582-4 8-4s8 1.79 8 4"></path>
            </svg>
          </div>
          <div class="ml-4">
            <h3 class="text-lg font-medium text-gray-900">Disk Usage</h3>
            <p class="text-2xl font-bold text-orange-600">{{ systemStore.systemInfo?.disk_usage?.toFixed(1) }}%</p>
            <p class="text-sm text-gray-500">{{ formatBytes(systemStore.systemInfo?.disk_used || 0) }} / {{ formatBytes(systemStore.systemInfo?.disk_total || 0) }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Quick Actions -->
    <div v-if="authStore.isAuthenticated" class="bg-white shadow rounded-lg p-6 mb-8">
      <h2 class="text-xl font-bold text-gray-900 mb-4">Quick Actions</h2>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <NuxtLink to="/files" class="flex items-center p-4 border border-gray-200 rounded-lg hover:bg-gray-50">
          <svg class="h-6 w-6 text-blue-500 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z"></path>
          </svg>
          <span class="font-medium">Manage Files</span>
        </NuxtLink>

        <button @click="refreshStats" class="flex items-center p-4 border border-gray-200 rounded-lg hover:bg-gray-50">
          <svg class="h-6 w-6 text-green-500 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path>
          </svg>
          <span class="font-medium">Refresh Stats</span>
        </button>

        <button @click="navigateTo('/files')" class="flex items-center p-4 border border-gray-200 rounded-lg hover:bg-gray-50">
          <svg class="h-6 w-6 text-purple-500 mr-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path>
          </svg>
          <span class="font-medium">Upload Files</span>
        </button>
      </div>
    </div>

    <!-- Login Required -->
    <div v-if="!authStore.isAuthenticated" class="bg-white shadow rounded-lg p-6">
      <h2 class="text-xl font-bold text-gray-900 mb-4">Welcome to Go-NAS-Apps</h2>
      <p class="text-gray-600 mb-4">Please log in to access your file storage system.</p>
      <NuxtLink to="/auth/login" class="btn btn-primary">Login to Get Started</NuxtLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, watch } from 'vue'
import { useAuthStore } from '~/stores/auth'
import { useSystemStore } from '~/stores/system'

const authStore = useAuthStore()
const systemStore = useSystemStore()

// Fetch system info on mount if authenticated
onMounted(() => {
  if (authStore.isAuthenticated) {
    fetchSystemInfo()
  }
})

// Watch for authentication changes
watch(() => authStore.isAuthenticated, (isAuth) => {
  if (isAuth) {
    fetchSystemInfo()
  }
})

const fetchSystemInfo = async () => {
  await systemStore.fetchSystemInfo()
}

const refreshStats = async () => {
  await fetchSystemInfo()
}

const formatBytes = (bytes: number) => {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// Calculate memory usage from percentage (assuming 8GB total for demo)
const getMemoryUsage = (percentage: number) => {
  const totalMemory = 8 * 1024 * 1024 * 1024 // 8GB in bytes
  const usedMemory = (percentage / 100) * totalMemory
  return { used: usedMemory, total: totalMemory }
}
</script>
