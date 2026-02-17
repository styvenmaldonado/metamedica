<script setup lang="ts">
import { defineAsyncComponent } from 'vue';

defineProps<{
  tenantId: string;
}>();

const GroupListView = defineAsyncComponent(() => import('../../components/GroupListView.vue'));
</script>

<template>
  <div class="animate-in fade-in slide-in-from-bottom-2 duration-300">
      <GroupListView :tenantId="tenantId" />
  </div>
</template>
