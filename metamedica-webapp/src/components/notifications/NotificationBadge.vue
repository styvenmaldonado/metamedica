<script setup lang="ts">
import { useNotificationStore } from '@/stores/notifications';
import { computed } from 'vue';
import { NBadge, NIcon } from 'naive-ui';

const store = useNotificationStore();
const count = computed(() => store.unreadCount);
</script>

<template>
  <div class="notification-badge-container">
    <NBadge :value="count" :max="99">
      <NIcon size="24" color="#4b5563">
        <!-- Bell Icon SVG -->
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path>
          <path d="M13.73 21a2 2 0 0 1-3.46 0"></path>
        </svg>
      </NIcon>
    </NBadge>
  </div>
</template>

<style scoped>
.notification-badge-container {
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 8px;
  border-radius: 50%;
  transition: background-color 0.2s;
}

.notification-badge-container:hover {
  background-color: rgba(0, 0, 0, 0.05);
}
</style>
