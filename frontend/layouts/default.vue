<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Navigation -->
    <nav class="bg-white shadow-sm border-b">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between h-16">
          <div class="flex items-center">
            <NuxtLink to="/" class="text-xl font-bold text-gray-900">Go-NAS-Apps</NuxtLink>
          </div>
          <div class="flex items-center space-x-4">
            <NuxtLink v-if="authStore.isAuthenticated" to="/" class="text-gray-500 hover:text-gray-900">Dashboard</NuxtLink>
            <NuxtLink v-if="authStore.isAuthenticated" to="/files" class="text-gray-500 hover:text-gray-900">Files</NuxtLink>
            <span v-if="authStore.isAuthenticated && authStore.user" class="text-gray-700">
              Welcome, {{ authStore.user.username }}
            </span>
            <button v-if="authStore.isAuthenticated" @click="handleLogout" class="text-gray-500 hover:text-gray-900">
              Logout
            </button>
            <NuxtLink v-if="!authStore.isAuthenticated" to="/auth/login" class="text-gray-500 hover:text-gray-900">
              Login
            </NuxtLink>
          </div>
        </div>
      </div>
    </nav>

    <!-- Main content -->
    <main class="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
      <slot />
      <div v-if="errorMessage" class="mt-4 p-4 bg-red-100 text-red-700 rounded">
        {{ errorMessage }}
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useAuthStore } from '~/stores/auth'
import { useSystemStore } from '~/stores/system'

const authStore = useAuthStore()
const systemStore = useSystemStore()
const errorMessage = ref('')

onMounted(async () => {
  errorMessage.value = ''
  try {
    await authStore.initializeAuth()
    if (authStore.isAuthenticated) {
      await systemStore.fetchSystemInfo()
    }
  } catch (error: any) {
    errorMessage.value = error?.message || 'An error occurred during initialization.'
    console.error('Error during initialization:', error)
  }
})

watch(
  () => authStore.isAuthenticated,
  async (isAuth: boolean) => {
    if (isAuth) {
      try {
        await systemStore.fetchSystemInfo()
      } catch (error: any) {
        errorMessage.value = error?.message || 'An error occurred while fetching system info.'
        console.error('Error fetching system info:', error)
      }
    }
  }
)

const handleLogout = async () => {
  errorMessage.value = ''
  try {
    await authStore.logout()
    navigateTo('/auth/login')
  } catch (error: any) {
    errorMessage.value = error?.message || 'An error occurred during logout.'
    console.error('Error during logout:', error)
  }
}
</script>
