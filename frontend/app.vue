<template>
  <div id="app">
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
  </div>
</template>

<script setup lang="ts">
// Global app setup
useHead({
  titleTemplate: (title) => {
    return title ? `${title} - Go-NAS-Apps` : 'Go-NAS-Apps'
  }
})
</script>

<style>
/* Global styles */
#app {
  min-height: 100vh;
}
</style>
