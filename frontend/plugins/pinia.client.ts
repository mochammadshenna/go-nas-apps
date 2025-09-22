export default defineNuxtPlugin(async (nuxtApp) => {
    // This plugin ensures Pinia stores are properly initialized on the client
    if (process.client) {
        const { useAuthStore } = await import('~/stores/auth')
        const authStore = useAuthStore()

        // Initialize auth from localStorage
        authStore.initializeAuth()
    }
})
