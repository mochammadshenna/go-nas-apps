import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { useAuthStore } from './auth'

interface ApiResponse<T> {
    success: boolean
    data?: T
    error?: string
}

interface SystemStats {
    id: string
    cpu_usage: number
    memory_usage: number
    disk_usage: number
    disk_total: number
    disk_used: number
    disk_available: number
    network_in: number
    network_out: number
    uptime: number
    load_average_1: number
    load_average_5: number
    load_average_15: number
    created_at: string
    updated_at: string
}

export const useSystemStore = defineStore('system', () => {
    const systemStats = ref<SystemStats | null>(null)
    const loading = ref(false)
    const error = ref<string | null>(null)
    const authStore = useAuthStore()

    const fetchSystemInfo = async () => {
        if (!authStore.isAuthenticated) {
            error.value = 'Authentication required'
            return
        }

        loading.value = true
        error.value = null

        try {
            const resp = await fetch('/api/v1/system/stats', {
                method: 'GET',
                headers: authStore.getAuthHeaders()
            })

            const payload = await resp.json().catch(() => ({})) as ApiResponse<SystemStats>
            if (!resp.ok || !payload || payload.success !== true || !payload.data) {
                throw new Error(payload?.error || `HTTP error! status: ${resp.status}`)
            }

            systemStats.value = payload.data
        } catch (err: any) {
            error.value = err?.message || 'Failed to fetch system information'
            console.error('System info error:', err)
        } finally {
            loading.value = false
        }
    }

    return {
        systemInfo: computed(() => systemStats.value),
        loading: computed(() => loading.value),
        error: computed(() => error.value),
        fetchSystemInfo
    }
})
