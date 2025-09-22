export default defineNuxtRouteMiddleware((to, from) => {
    const { $router } = useNuxtApp()

    // This middleware runs on client-side navigation
    if (process.client) {
        const token = localStorage.getItem('auth_token')

        if (!token) {
            return navigateTo('/auth/login')
        }
    }
})
