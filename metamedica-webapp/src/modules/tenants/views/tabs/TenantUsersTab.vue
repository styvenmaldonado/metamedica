<script setup lang="ts">
import { defineAsyncComponent, h } from 'vue';
import { NSkeleton } from 'naive-ui';

defineProps<{
  tenantId: string;
}>();

const UserListView = defineAsyncComponent({
  loader: () => import('../../components/UserListView.vue'),
  loadingComponent: () => h(NSkeleton, { text: true, repeat: 5 })
});
</script>

<template>
  <div class="animate-in fade-in slide-in-from-bottom-2 duration-300">
      <UserListView :tenantId="tenantId" />
  </div>
</template>
