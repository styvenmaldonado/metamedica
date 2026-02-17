<script setup lang="ts">
import { NSkeleton } from 'naive-ui';

defineProps<{
    rows?: number;
    columns?: number;
}>();
</script>

<template>
  <div class="w-full bg-white rounded-xl border border-gray-100 p-4">
      <div class="grid gap-4">
          <!-- Header -->
          <div class="flex gap-4 border-b border-gray-50 pb-2 mb-2">
              <NSkeleton v-for="c in (columns || 4)" :key="`h-${c}`" height="20px" width="100px" round />
          </div>
          <!-- Rows -->
          <div v-for="r in (rows || 5)" :key="`r-${r}`" class="flex gap-4 items-center">
              <NSkeleton v-for="c in (columns || 4)" :key="`c-${r}-${c}`" height="40px" :width="c === 1 ? '150px' : '100%'" round />
          </div>
      </div>
  </div>
</template>
