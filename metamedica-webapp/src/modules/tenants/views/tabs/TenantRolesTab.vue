<script setup lang="ts">
import { defineAsyncComponent } from 'vue';

defineProps<{
  tenantId: string;
}>();

const RoleListView = defineAsyncComponent(() => import('../../components/RoleListView.vue'));
</script>

<template>
  <div class="animate-in fade-in slide-in-from-bottom-2 duration-300">
      <RoleListView :tenantId="tenantId" />
  </div>
</template>
