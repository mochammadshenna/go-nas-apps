import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

interface User {
    id: string
    username: string
    email: string
    full_name: string
    phone?: string
    status: number
    role: string
    created_at: string
    updated_at: string
}

interface ApiResponse<T> {
    success: boolean
    data?: T
    error?: string
}

interface LoginResponse {
    token: string
    user: User
}

export const useAuthStore = defineStore('auth', () => {
    const token = ref<string | null>(null)
    const user = ref<User | null>(null)

    const isAuthenticated = computed(() => !!token.value)

    const login = async (username: string, password: string): Promise<LoginResponse> => {
        try {
            const resp = await fetch('/api/v1/auth/login', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username, password })
            })

            const payload = await resp.json().catch(() => ({})) as ApiResponse<LoginResponse>

            if (!resp.ok || !payload || payload.success !== true || !payload.data) {
                throw new Error(payload?.error || `HTTP error! status: ${resp.status}`)
            }

            token.value = payload.data.token
            user.value = payload.data.user

            // Store in localStorage
            if (typeof window !== 'undefined') {
                localStorage.setItem('auth_token', token.value)
                localStorage.setItem('user', JSON.stringify(user.value))
            }

            return payload.data
        } catch (error: any) {
            const errorMessage = error?.message || 'Login failed'
            throw new Error(errorMessage)
        }
    }

    const logout = () => {
        token.value = null
        user.value = null

        if (typeof window !== 'undefined') {
            localStorage.removeItem('auth_token')
            localStorage.removeItem('user')
        }

        // Navigate to login page - this should be called from a component/page
        // For now, we'll just clear the state
    }

    const initializeAuth = () => {
        if (typeof window !== 'undefined') {
            const storedToken = localStorage.getItem('auth_token')
            const storedUser = localStorage.getItem('user')

            if (storedToken && storedUser) {
                try {
                    token.value = storedToken
                    user.value = JSON.parse(storedUser)
                } catch (error) {
                    // Clear invalid data
                    localStorage.removeItem('auth_token')
                    localStorage.removeItem('user')
                }
            }
        }
    }

    const getAuthHeaders = () => {
        if (!token.value) return {}
        return {
            'Authorization': `Bearer ${token.value}`
        }
    }

    return {
        token: computed(() => token.value),
        user: computed(() => user.value),
        isAuthenticated,
        login,
        logout,
        initializeAuth,
        getAuthHeaders
    }
})
