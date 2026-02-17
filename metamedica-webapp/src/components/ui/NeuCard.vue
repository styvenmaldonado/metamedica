<script setup lang="ts">


defineProps<{
    title?: string;
    loading?: boolean;
}>();
</script>

<template>
  <div class="neu-card relative overflow-hidden">
      <!-- Loading Overlay -->
      <div v-if="loading" class="absolute inset-0 bg-background/50 z-10 flex items-center justify-center backdrop-blur-sm">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
      </div>

      <div v-if="title" class="mb-6 border-b border-gray-200/50 pb-2">
          <h3 class="text-xl font-bold text-gray-700">{{ title }}</h3>
      </div>
      <slot></slot>
  </div>
</template>
