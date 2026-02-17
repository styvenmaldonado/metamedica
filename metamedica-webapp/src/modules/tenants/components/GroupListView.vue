<script setup lang="ts">
import { h } from 'vue';
import { NDataTable, NIcon, NTag } from 'naive-ui';
import { SearchOutline, LayersOutline } from '@vicons/ionicons5';
import { useAuthSearch } from '@/composables/useAuthSearch';

interface Group {
  id: string;
  name: string;
  description: string;
  user_ids: string[];
}


const props = defineProps<{
  tenantId?: string;
}>();

const { 
  query, 
  results: groups, 
  loading, 
  page, 
  perPage, 
  total
} = useAuthSearch<Group>({
  domain: 'groups',
  scope: props.tenantId ? { tenant_id: props.tenantId } : undefined
});

const handlePageChange = (newPage: number) => {
    page.value = newPage;
};

const columns = [
  {
    title: 'Nombre del Grupo',
    key: 'name',
    render(row: Group) {
        return h('div', { class: 'flex items-center gap-3' }, [
            h(NIcon, { size: 18, class: 'text-emerald-500' }, { default: () => h(LayersOutline) }),
            h('span', { class: 'font-bold text-gray-800' }, row.name)
        ]);
    }
  },
  {
    title: 'Descripción',
    key: 'description',
    render(row: Group) {
        return h('span', { class: 'text-gray-500 text-sm' }, row.description || 'Sin descripción');
    }
  },
  {
    title: 'Miembros',
    key: 'user_ids',
    width: 120,
    render(row: Group) {
       const count = row.user_ids ? row.user_ids.length : 0;
       return h(NTag, { 
           size: 'small', 
           bordered: false, 
           round: true,
           class: count > 0 ? 'bg-emerald-50 text-emerald-600 font-bold px-3' : 'bg-gray-50 text-gray-400 font-medium px-3'
       }, { 
           default: () => `${count} usuarios` 
       });
    }
  }
];
</script>

<template>
  <div class="flex flex-col gap-4 animate-fade-in">
      <!-- Toolbar -->
      <div class="flex items-center justify-between bg-white p-2 rounded-xl shadow-sm border border-gray-100 mb-4">
        <div class="relative w-full md:max-w-md group">
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-gray-400 group-focus-within:text-primary transition-colors">
                <NIcon size="18"><SearchOutline /></NIcon>
            </div>
            <input 
              v-model="query" 
              type="text"
              class="w-full pl-10 pr-4 py-2 bg-transparent outline-none text-gray-600 placeholder-gray-400 text-sm transition-all"
              placeholder="Buscar grupos por nombre..."
            />
        </div>
      </div>

      <!-- Table -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden">
          <NDataTable
            remote
            :columns="columns"
            :data="groups"
            :loading="loading"
            :bordered="false"
            class="group-table"
            :pagination="{ 
                page: page,
                pageSize: perPage,
                itemCount: total,
                onChange: handlePageChange,
                prefix: () => h('span', { class: 'text-gray-400 text-xs font-semibold' }, `TOTAL: ${total}`)
            }"
          />
      </div>
  </div>
</template>

<style scoped>
:deep(.group-table .n-data-table-th) {
    background-color: #f9fafb;
    text-transform: uppercase;
    font-size: 10px;
    font-weight: 800;
    letter-spacing: 0.05em;
    color: #9ca3af;
    padding: 12px 20px;
}
:deep(.group-table .n-data-table-td) {
    padding: 16px 20px;
}
.animate-fade-in {
    animation: fadeIn 0.4s ease-out;
}
@keyframes fadeIn {
    from { opacity: 0; transform: translateY(10px); }
    to { opacity: 1; transform: translateY(0); }
}
</style>