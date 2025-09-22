import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { useAuthStore } from './auth'

interface ApiResponse<T> {
    success: boolean
    data?: T
    error?: string
}

interface FileItem {
    id: string
    name: string
    path: string
    size: number
    mime_type: string
    hash: string
    is_directory: boolean
    parent_id?: string
    owner_id: string
    permissions: string
    download_url?: string
    thumbnail_url?: string
    created_at: string
    updated_at: string
}

export const useFilesStore = defineStore('files', () => {
    const files = ref<FileItem[]>([])
    const loading = ref(false)
    const error = ref<string | null>(null)
    const authStore = useAuthStore()

    const fetchFiles = async (parentId?: string) => {
        if (!authStore.isAuthenticated) {
            error.value = 'Authentication required'
            return
        }

        loading.value = true
        error.value = null

        try {
            const query = parentId ? `?parent_id=${encodeURIComponent(parentId)}` : ''
            const resp = await fetch(`/api/v1/files${query}`, {
                method: 'GET',
                headers: {
                    ...authStore.getAuthHeaders(),
                    'Content-Type': 'application/json'
                }
            })

            const payload = await resp.json().catch(() => ({})) as ApiResponse<FileItem[]>
            if (!resp.ok || !payload || payload.success !== true) {
                throw new Error(payload?.error || `HTTP error! status: ${resp.status}`)
            }

            files.value = payload.data || []
        } catch (err: any) {
            error.value = err.message || 'Failed to fetch files'
            console.error('Fetch files error:', err)
        } finally {
            loading.value = false
        }
    }

    const uploadFile = async (file: File, parentId?: string) => {
        if (!authStore.isAuthenticated) {
            throw new Error('Authentication required')
        }

        loading.value = true
        error.value = null

        try {
            const formData = new FormData()
            formData.append('file', file)
            if (parentId) {
                formData.append('parent_id', parentId)
            }

            const resp = await fetch('/api/v1/files/upload', {
                method: 'POST',
                body: formData,
                headers: authStore.getAuthHeaders()
            })

            const payload = await resp.json().catch(() => ({})) as ApiResponse<FileItem>
            if (!resp.ok || !payload || payload.success !== true) {
                throw new Error(payload?.error || `HTTP error! status: ${resp.status}`)
            }

            // Refresh files list
            await fetchFiles(parentId)

            return payload.data
        } catch (err: any) {
            error.value = err.message || 'Failed to upload file'
            console.error('Upload file error:', err)
            throw new Error(error.value)
        } finally {
            loading.value = false
        }
    }

    const deleteFile = async (fileId: string) => {
        if (!authStore.isAuthenticated) {
            throw new Error('Authentication required')
        }

        loading.value = true
        error.value = null

        try {
            const resp = await fetch(`/api/v1/files/${fileId}`, {
                method: 'DELETE',
                headers: {
                    ...authStore.getAuthHeaders(),
                    'Content-Type': 'application/json'
                }
            })

            const payload = await resp.json().catch(() => ({})) as ApiResponse<unknown>
            if (!resp.ok || !payload || payload.success !== true) {
                throw new Error(payload?.error || `HTTP error! status: ${resp.status}`)
            }

            // Remove from local state
            files.value = files.value.filter(f => f.id !== fileId)
        } catch (err: any) {
            error.value = err.message || 'Failed to delete file'
            console.error('Delete file error:', err)
            throw new Error(error.value)
        } finally {
            loading.value = false
        }
    }

    const createFolder = async (name: string, parentId?: string) => {
        if (!authStore.isAuthenticated) {
            throw new Error('Authentication required')
        }

        loading.value = true
        error.value = null

        try {
            const resp = await fetch('/api/v1/files/folder', {
                method: 'POST',
                body: JSON.stringify({ name, parent_id: parentId }),
                headers: {
                    ...authStore.getAuthHeaders(),
                    'Content-Type': 'application/json'
                }
            })

            const payload = await resp.json().catch(() => ({})) as ApiResponse<FileItem>
            if (!resp.ok || !payload || payload.success !== true) {
                throw new Error(payload?.error || `HTTP error! status: ${resp.status}`)
            }

            // Refresh files list
            await fetchFiles(parentId)

            return payload.data
        } catch (err: any) {
            error.value = err.message || 'Failed to create folder'
            console.error('Create folder error:', err)
            throw new Error(error.value)
        } finally {
            loading.value = false
        }
    }

    return {
        files: computed(() => files.value),
        loading: computed(() => loading.value),
        error: computed(() => error.value),
        fetchFiles,
        uploadFile,
        deleteFile,
        createFolder
    }
})
