<template>
  <div class="px-4 py-6 sm:px-0">
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold text-gray-900">File Manager</h1>
      <div class="flex space-x-2">
        <button
          v-if="authStore.isAuthenticated"
          @click="uploadFile"
          class="btn btn-primary"
        >
          Upload File
        </button>
        <button
          v-if="authStore.isAuthenticated"
          @click="createFolder"
          class="btn btn-secondary"
        >
          New Folder
        </button>
        <button
          v-if="!authStore.isAuthenticated"
          @click="navigateTo('/auth/login')"
          class="btn btn-outline"
        >
          Login Required
        </button>
      </div>
    </div>

    <!-- Loading indicator -->
    <div v-if="filesStore.loading" class="text-center py-8">
      <p class="text-gray-500">Loading...</p>
    </div>

    <!-- Error message -->
    <div v-else-if="filesStore.error" class="text-center py-8">
      <p class="text-red-500">{{ filesStore.error }}</p>
      <button @click="fetchFiles" class="btn btn-primary mt-4">Retry</button>
    </div>

    <!-- File upload -->
    <div v-else-if="showUpload && authStore.isAuthenticated" class="mb-6">
      <div class="border-2 border-dashed border-gray-300 rounded-lg p-6 text-center">
        <input
          ref="fileInput"
          type="file"
          multiple
          @change="handleFileSelect"
          class="hidden"
        >
        <p class="text-gray-600">Drag and drop files here or click to select</p>
        <button
          @click="$refs.fileInput.click()"
          class="mt-2 btn btn-primary"
        >
          Select Files
        </button>
      </div>
    </div>

    <!-- File list -->
    <div v-else class="bg-white shadow rounded-lg">
      <div class="px-4 py-3 border-b border-gray-200">
        <h3 class="text-lg font-medium text-gray-900">Files</h3>
      </div>
      <div class="p-4">
        <div v-if="filesStore.files.length === 0" class="text-center py-8">
          <p class="text-gray-500">No files found</p>
          <button v-if="authStore.isAuthenticated" @click="fetchFiles" class="btn btn-outline mt-4">Refresh</button>
        </div>
        <div v-else class="space-y-2">
          <div
            v-for="file in filesStore.files"
            :key="file.id"
            class="flex items-center justify-between p-3 rounded-lg hover:bg-gray-50"
          >
            <div class="flex items-center space-x-3">
              <div class="flex-shrink-0">
                <svg v-if="file.is_directory" class="h-5 w-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2H5a2 2 0 00-2 2z"></path>
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 5a2 2 0 012-2h4a2 2 0 012 2v2H8V5z"></path>
                </svg>
                <svg v-else class="h-5 w-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path>
                </svg>
              </div>
              <div>
                <p class="text-sm font-medium text-gray-900">{{ file.name }}</p>
                <p class="text-sm text-gray-500">{{ formatFileSize(file.size) }}</p>
              </div>
            </div>
            <div v-if="authStore.isAuthenticated" class="flex space-x-2">
              <button
                @click="downloadFile(file)"
                class="text-primary-600 hover:text-primary-900"
              >
                Download
              </button>
              <button
                @click="deleteFile(file)"
                class="text-red-600 hover:text-red-900"
              >
                Delete
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useAuthStore } from '~/stores/auth'
import { useFilesStore } from '~/stores/files'

const authStore = useAuthStore()
const filesStore = useFilesStore()

const showUpload = ref(false)

// Fetch files on component mount if authenticated
onMounted(() => {
  if (authStore.isAuthenticated) {
    fetchFiles()
  }
})

// Watch for authentication changes
watch(() => authStore.isAuthenticated, (isAuth) => {
  if (isAuth) {
    fetchFiles()
  } else {
    showUpload.value = false
  }
})

const fetchFiles = async () => {
  await filesStore.fetchFiles()
}

const uploadFile = () => {
  showUpload.value = !showUpload.value
}

const createFolder = async () => {
  const folderName = prompt('Enter folder name:')
  if (folderName) {
    try {
      await filesStore.createFolder(folderName)
      await fetchFiles()
    } catch (error: any) {
      alert(error.message || 'Failed to create folder')
    }
  }
}

const handleFileSelect = async (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files && target.files.length > 0) {
    try {
      for (const file of Array.from(target.files)) {
        await filesStore.uploadFile(file)
      }
      showUpload.value = false
    } catch (error: any) {
      alert(error.message || 'Failed to upload file')
    }
  }
}

const downloadFile = (file: any) => {
  // In real app, download from server
  alert(`Downloading ${file.name}`)
}

const deleteFile = async (file: any) => {
  if (confirm(`Are you sure you want to delete ${file.name}?`)) {
    try {
      await filesStore.deleteFile(file.id)
    } catch (error: any) {
      alert(error.message || 'Failed to delete file')
    }
  }
}

const formatFileSize = (bytes: number) => {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}
</script>
