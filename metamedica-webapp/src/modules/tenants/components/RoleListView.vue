<script setup lang="ts">
import { h } from 'vue';
import { NDataTable, NSpace, NTag, NIcon } from 'naive-ui';
import { SearchOutline } from '@vicons/ionicons5';
import { useAuthSearch } from '@/composables/useAuthSearch';

interface Role {
  id: string;
  name: string;
  description: string;
  permissions: string[];
}


const props = defineProps<{
  tenantId?: string;
}>();

const { 
  query, 
  results: roles, 
  loading, 
  page, 
  perPage, 
  total
} = useAuthSearch<Role>({
  domain: 'roles',
  scope: props.tenantId ? { tenant_id: props.tenantId } : undefined
});

const handlePageChange = (newPage: number) => {
    page.value = newPage;
};

const columns = [
  {
    title: 'Nombre',
    key: 'name',
    width: 200,
    render(row: Role) {
        return h('span', { class: 'font-bold text-gray-800' }, row.name);
    }
  },
  {
    title: 'Descripción',
    key: 'description',
    render(row: Role) {
        return h('span', { class: 'text-gray-500 text-sm' }, row.description || 'Sin descripción');
    }
  },
  {
    title: 'Permisos',
    key: 'permissions',
    render(row: Role) {
      if (!row.permissions || row.permissions.length === 0) return h('span', { class: 'text-gray-400 text-xs italic' }, 'Sin permisos');
      const display = row.permissions.slice(0, 3);
      const remaining = row.permissions.length - 3;
      return h(NSpace, { size: 'small' }, {
          default: () => [
              ...display.map(p => h(NTag, { size: 'small', bordered: false, round: true, class: 'bg-indigo-50 text-indigo-600 font-semibold text-[10px]' }, { default: () => p })),
              remaining > 0 ? h(NTag, { size: 'small', type: 'info', bordered: false, round: true, class: 'text-[10px] font-bold' }, { default: () => `+${remaining}` }) : null
          ]
      });
    }
  }
];
</script>

<template>
  <div class="flex flex-col gap-4 animate-fade-in">
      <!-- Toolbar -->
      <div class="flex items-center justify-between bg-white p-2 rounded-xl shadow-sm border border-gray-100 mb-4">
        <div class="relative w-full max-w-md group">
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-gray-400 group-focus-within:text-primary transition-colors">
                <NIcon size="18"><SearchOutline /></NIcon>
            </div>
            <input 
              v-model="query" 
              type="text"
              class="w-full pl-10 pr-4 py-2 bg-transparent outline-none text-gray-600 placeholder-gray-400 text-sm transition-all"
              placeholder="Buscar roles por nombre o descripción..."
            />
        </div>
      </div>

      <!-- Table -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden">
          <NDataTable
            remote
            :columns="columns"
            :data="roles"
            :loading="loading"
            :bordered="false"
            class="role-table"
            :pagination="{ 
                page: page,
                pageSize: perPage,
                itemCount: total,
                onChange: handlePageChange,
                prefix: () => h('span', { class: 'text-gray-400 text-xs' }, `Total: ${total}`)
            }"
          />
      </div>
  </div>
</template>

<style scoped>
:deep(.role-table .n-data-table-th) {
    background-color: #f9fafb;
    text-transform: uppercase;
    font-size: 10px;
    font-weight: 800;
    letter-spacing: 0.05em;
    color: #9ca3af;
    padding: 12px 20px;
}
:deep(.role-table .n-data-table-td) {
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
