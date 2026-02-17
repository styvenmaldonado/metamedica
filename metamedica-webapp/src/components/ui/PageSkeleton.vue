<script setup lang="ts">
import { NSkeleton } from 'naive-ui';
</script>

<template>
  <div class="page-container flex flex-col gap-6 p-4">
      <!-- Header Skeleton -->
      <div class="flex justify-between items-center">
          <div class="flex flex-col gap-2">
              <NSkeleton text style="width: 200px" />
              <div class="flex items-center gap-4">
                  <NSkeleton height="40px" width="300px" />
                  <NSkeleton height="20px" width="60px" round />
              </div>
          </div>
          <div class="flex gap-2">
              <NSkeleton height="40px" width="40px" round />
              <NSkeleton height="40px" width="40px" round />
          </div>
      </div>

      <!-- Stats Skeleton -->
      <div class="flex gap-4 overflow-hidden">
          <NSkeleton v-for="i in 4" :key="i" height="100px" width="100%" class="flex-1 rounded-2xl" />
      </div>

      <!-- Tabs Skeleton -->
      <div class="flex gap-2">
          <NSkeleton v-for="i in 3" :key="i" height="40px" width="120px" round />
      </div>

      <!-- Content Skeleton -->
      <NSkeleton height="400px" width="100%" class="rounded-xl" />
  </div>
</template>
