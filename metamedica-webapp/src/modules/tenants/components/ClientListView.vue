<script setup lang="ts">
import { h, watch, computed, ref } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { NDataTable, NTag, NIcon, NPopover } from 'naive-ui';
import { 
    SearchOutline, FilterOutline, ChevronDownOutline, 
    CheckmarkOutline, GlobeOutline 
} from '@vicons/ionicons5';
import { useAuthSearch } from '@/composables/useAuthSearch';

interface Client {
  id: string;
  client_id: string;
  name: string;
  type: 'SPA' | 'M2M';
  is_active: boolean;
  trusted: boolean;
}

const router = useRouter();
const route = useRoute();
const props = defineProps<{
  tenantId?: string;
}>();

const typeOptions = [
  { label: 'Todos los tipos', value: 'all' },
  { label: 'Aplicaciones SPA', value: 'SPA' },
  { label: 'Servicios M2M', value: 'M2M' },
];

// --- REACTIVE STATE SYNCED WITH URL ---
const selectedType = ref((route.query.type as string) || 'all');

const filterString = computed(() => {
    if (selectedType.value === 'all') return undefined;
    return `type:=${selectedType.value}`;
});

const { 
  query, 
  results: clients, 
  loading, 
  page, 
  perPage, 
  total
} = useAuthSearch<Client>({
  domain: 'clients',
  filters: filterString,
  scope: props.tenantId ? { tenant_id: props.tenantId } : undefined
});

// Sync URL when type filter changes
watch(selectedType, (newType) => {
    const newQuery = { ...route.query };
    if (newType !== 'all') newQuery.type = newType;
    else delete newQuery.type;
    router.replace({ query: newQuery });
});

// Sync local state when URL changes (back button)
watch(() => route.query.type, (newType) => {
    if (newType !== selectedType.value) {
        selectedType.value = (newType as string) || 'all';
    }
});

const handlePageChange = (newPage: number) => {
    page.value = newPage;
};

const columns = [
  {
    title: 'Cliente / Aplicación',
    key: 'name',
    render(row: Client) {
        return h('div', { class: 'flex items-center gap-3' }, [
            h(NIcon, { size: 18, class: 'text-orange-500' }, { default: () => h(GlobeOutline) }),
            h('div', { class: 'flex flex-col' }, [
                h('span', { class: 'font-bold text-gray-800' }, row.name || row.client_id),
                h('span', { class: 'text-[10px] text-gray-400 font-mono tracking-tighter' }, row.id)
            ])
        ]);
    }
  },
  {
    title: 'Client ID',
    key: 'client_id',
    render(row: Client) {
        return h('code', { class: 'text-[11px] bg-gray-50 px-2 py-1 rounded border border-gray-100 font-mono text-gray-500' }, row.client_id);
    }
  },
  {
    title: 'Tipo de Acceso',
    key: 'type',
    width: 150,
    render(row: Client) {
        return h(
            NTag,
            { 
                type: row.type === 'SPA' ? 'info' : 'warning', 
                bordered: false, 
                round: true,
                size: 'small',
                class: 'px-3 font-black text-[9px] uppercase tracking-wider'
            },
            { default: () => row.type }
        );
    }
  },
  {
    title: 'Estado',
    key: 'is_active',
    width: 120,
    render(row: Client) {
      return h(
        NTag,
        {
          type: row.is_active ? 'success' : 'error',
          bordered: false,
          round: true,
          size: 'small',
          class: 'px-3 font-black text-[9px] uppercase tracking-wider'
        },
        { default: () => (row.is_active ? 'ACTIVO' : 'INACTIVO') }
      );
    }
  }
];
</script>

<template>
  <div class="flex flex-col gap-4 animate-fade-in">
      <!-- Toolbar -->
      <div class="flex flex-col md:flex-row items-center justify-between bg-white p-2 rounded-xl shadow-sm border border-gray-100 gap-3">
        <div class="relative w-full md:max-w-md group">
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-gray-400 group-focus-within:text-primary transition-colors">
                <NIcon size="18"><SearchOutline /></NIcon>
            </div>
            <input 
              v-model="query" 
              type="text"
              class="w-full pl-10 pr-4 py-2 bg-transparent outline-none text-gray-600 placeholder-gray-400 text-sm transition-all"
              placeholder="Buscar por ID o nombre..."
            />
        </div>

        <div class="flex items-center gap-2 w-full md:w-auto justify-end border-t md:border-t-0 pt-2 md:pt-0 border-gray-50">
            <!-- Filter Popover -->
            <NPopover trigger="click" placement="bottom-end" :show-arrow="false" style="padding: 0; width: 220px; border-radius: 12px; box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);">
                <template #trigger>
                    <button class="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium text-gray-600 hover:bg-gray-50 hover:text-primary transition-all duration-200 relative">
                        <NIcon size="16"><FilterOutline /></NIcon>
                        Tipos
                        <NIcon size="12" class="opacity-50"><ChevronDownOutline /></NIcon>
                        <div v-if="selectedType !== 'all'" class="w-1.5 h-1.5 rounded-full bg-primary absolute top-2 right-2"></div>
                    </button>
                </template>
                <div class="p-3 bg-white rounded-xl flex flex-col gap-2">
                    <span class="text-xs font-bold text-gray-400 uppercase tracking-wider px-2">Tipo de Cliente</span>
                    <button 
                        v-for="opt in typeOptions" 
                        :key="opt.value"
                        @click="selectedType = opt.value"
                        class="flex items-center justify-between px-3 py-2 rounded-lg text-sm transition-colors"
                        :class="selectedType === opt.value ? 'bg-blue-50 text-primary font-medium' : 'text-gray-600 hover:bg-gray-50'"
                    >
                        {{ opt.label }}
                        <NIcon v-if="selectedType === opt.value" class="text-primary"><CheckmarkOutline /></NIcon>
                    </button>
                </div>
            </NPopover>
        </div>
      </div>

      <!-- Table -->
      <div class="bg-white rounded-2xl shadow-sm border border-gray-100 overflow-hidden">
          <NDataTable
            remote
            :columns="columns"
            :data="clients"
            :loading="loading"
            :bordered="false"
            class="client-table"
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
:deep(.client-table .n-data-table-th) {
    background-color: #f9fafb;
    text-transform: uppercase;
    font-size: 10px;
    font-weight: 800;
    letter-spacing: 0.05em;
    color: #9ca3af;
    padding: 12px 20px;
}
:deep(.client-table .n-data-table-td) {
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
