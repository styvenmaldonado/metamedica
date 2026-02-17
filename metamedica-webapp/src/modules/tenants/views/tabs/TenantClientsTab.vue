<script setup lang="ts">
import { defineAsyncComponent, h } from 'vue';

defineProps<{
  tenantId: string;
}>();

const ClientListView = defineAsyncComponent({
  loader: () => import('../../components/ClientListView.vue'),
  loadingComponent: () => h('div', { class: 'p-4 text-gray-500 animate-pulse' }, 'Cargando clientes...'),
  errorComponent: () => h('div', { class: 'p-4 text-red-500' }, 'Error cargando ClientListView.'),
  timeout: 10000
});
</script>

<template>
  <div class="animate-in fade-in slide-in-from-bottom-2 duration-300">
      <ClientListView :tenantId="tenantId" />
  </div>
</template>
