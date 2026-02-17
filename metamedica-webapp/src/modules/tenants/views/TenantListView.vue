<script setup lang="ts">
import { h, computed, ref } from 'vue';
import { NDataTable, NButton, NIcon, useMessage, NPopover, NDropdown, NTag } from 'naive-ui';
import { useRouter } from 'vue-router';
import { 
    AddOutline, EyeOutline, SearchOutline, 
    FilterOutline, DownloadOutline, ChevronDownOutline, CheckmarkOutline 
} from '@vicons/ionicons5';
import { type Tenant } from '@/services/TenantApi';
import { useAuthSearch } from '@/composables/useAuthSearch';
import TableSkeleton from '@/components/ui/TableSkeleton.vue';

const router = useRouter();
const message = useMessage();

const statusOptions = [
  { label: 'Todos', value: 'all' },
  { label: 'Activos', value: 'true' },
  { label: 'Inactivos', value: 'false' },
];

const exportOptions = [
    { label: 'Exportar a CSV', key: 'csv' },
    { label: 'Exportar a JSON', key: 'json' },
    { label: 'Exportar a TXT', key: 'txt' }
];

// We need a ref for filters to pass to the composable
const filterRef = ref<string | undefined>(undefined);

// Helper for UI state if needed, though we use filterRef directly for logic
const selectedStatus = computed(() => {
    if (!filterRef.value) return 'all';
    const match = filterRef.value.match(/is_active:=(\w+)/);
    return match ? match[1] : 'all';
});

const { 
  query, 
  results: tenants, 
  loading, 
  page, 
  perPage,
  total
} = useAuthSearch<Tenant>({
  domain: 'tenants',
  filters: filterRef
});

// Handle status change
const handleStatusUpdate = (val: string) => {
    if (val === 'all') {
        filterRef.value = undefined;
    } else {
        filterRef.value = `is_active:=${val}`;
    }
};

const handleExport = (key: string) => {
    if (!tenants.value || tenants.value.length === 0) {
        message.warning('No hay datos para exportar');
        return;
    }

    const dataToExport = tenants.value.map(t => ({
        ID: t.id,
        Nombre: t.name,
        Estado: t.is_active ? 'Activo' : 'Inactivo',
        FHIR_URL: t.fhir_config.fhir_base_url,
        Actualizado: new Date(t.updated_at).toLocaleString()
    }));

    let content = '';
    let mimeType = '';
    let fileName = `tenants_export_${new Date().toISOString().split('T')[0]}`;

    if (key === 'json') {
        content = JSON.stringify(dataToExport, null, 2);
        mimeType = 'application/json';
        fileName += '.json';
    } else if (key === 'csv') {
        const headers = Object.keys(dataToExport[0]!).join(',');
        const rows = dataToExport.map(row => Object.values(row).map(v => `"${v}"`).join(','));
        content = [headers, ...rows].join('\n');
        mimeType = 'text/csv';
        fileName += '.csv';
    } else if (key === 'txt') {
         content = dataToExport.map(row => 
            `Nombre: ${row.Nombre}\nEstado: ${row.Estado}\nURL: ${row.FHIR_URL}\n-------------------`
         ).join('\n');
         mimeType = 'text/plain';
         fileName += '.txt';
    }

    const blob = new Blob([content], { type: mimeType });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = fileName;
    a.click();
    window.URL.revokeObjectURL(url);
    message.success(`Exportado correctamente a ${key.toUpperCase()}`);
};

const columns = [
  {
    title: 'Nombre',
    key: 'name',
    sorter: 'default' as const
  },
  {
    title: 'Estado',
    key: 'is_active',
    render(row: Tenant) {
      return h(
        NTag,
        {
          type: row.is_active ? 'success' : 'error',
          bordered: false
        },
        { default: () => (row.is_active ? 'Activo' : 'Inactivo') }
      );
    }
  },
  {
    title: 'FHIR Base URL',
    key: 'fhir_config.fhir_base_url'
  },
  {
    title: 'Acciones',
    key: 'actions',
    render(row: Tenant) {
      return h(
        NButton,
        {
          size: 'small',
          secondary: true,
          onClick: () => router.push(`/tenants/${row.id}`)
        },
        { icon: () => h(NIcon, null, { default: () => h(EyeOutline) }) }
      );
    }
  }
];

const handlePageChange = (newPage: number) => {
    page.value = newPage;
};
</script>

<template>
  <div class="page-container flex flex-col gap-4">
      <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
          <div class="flex flex-col">
            <h1 class="font-bold text-2xl sm:text-3xl">Cuentas Empresariales</h1>
            <h3 class="text-gray-500 text-sm sm:text-lg">Gestiona las cuentas empresariales, y todos sus recursos.</h3>
          </div>
          <button 
              @click="$router.push('/tenants/create')" 
              class="w-full sm:w-auto btn-action-primary"
          >
              <NIcon size="20"><AddOutline /></NIcon>
             <span>Nueva Cuenta</span>
          </button>
      </div>
      
      <div class="flex flex-col md:flex-row items-center justify-between bg-white p-2 rounded-xl shadow-sm border border-gray-100 gap-3">
        <div class="relative w-full md:max-w-md group">
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-gray-400 group-focus-within:text-primary transition-colors">
                <NIcon><SearchOutline /></NIcon>
            </div>
            <input 
              v-model="query" 
              type="text"
              class="w-full pl-10 pr-4 py-2 bg-transparent outline-none text-gray-600 placeholder-gray-400 text-sm transition-all"
              placeholder="Buscar por nombre..."
            />
        </div>
        
        <div class="flex items-center gap-2 w-full md:w-auto justify-end border-t md:border-t-0 pt-2 md:pt-0 border-gray-50">
            <!-- Filter Popover -->
            <NPopover trigger="click" placement="bottom-end" :show-arrow="false" style="padding: 0; width: 220px; border-radius: 12px; box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);">
                <template #trigger>
                    <button class="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium text-gray-600 hover:bg-gray-50 hover:text-primary transition-all duration-200">
                        <NIcon size="16"><FilterOutline /></NIcon>
                        Filtros
                        <NIcon size="12" class="opacity-50"><ChevronDownOutline /></NIcon>
                        <div v-if="selectedStatus !== 'all'" class="w-1.5 h-1.5 rounded-full bg-primary absolute top-2 right-2"></div>
                    </button>
                </template>
                <div class="p-3 bg-white rounded-xl flex flex-col gap-2">
                    <span class="text-xs font-bold text-gray-400 uppercase tracking-wider px-2">Estado</span>
                    <button 
                        v-for="opt in statusOptions" 
                        :key="opt.value"
                        @click="handleStatusUpdate(opt.value)"
                        class="flex items-center justify-between px-3 py-2 rounded-lg text-sm transition-colors"
                        :class="selectedStatus === opt.value ? 'bg-blue-50 text-primary font-medium' : 'text-gray-600 hover:bg-gray-50'"
                    >
                        {{ opt.label }}
                        <NIcon v-if="selectedStatus === opt.value" class="text-primary"><CheckmarkOutline /></NIcon>
                    </button>
                </div>
            </NPopover>

            <!-- Export Dropdown -->
            <NDropdown trigger="click" :options="exportOptions" @select="handleExport">
                <button class="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium text-gray-600 hover:bg-gray-50 hover:text-primary transition-all duration-200">
                    <NIcon size="16"><DownloadOutline /></NIcon>
                    Exportar
                </button>
            </NDropdown>
        </div>
      </div>
      <div v-if="loading && (!tenants || tenants.length === 0)" class="min-w-[600px]">
          <TableSkeleton :rows="5" :columns="4" />
      </div>
      <div v-else class="overflow-x-auto rounded-xl border border-gray-100 content-visibility-auto contain-intrinsic-size-[500px]">
        <NDataTable
            remote
            :columns="columns"
            :data="tenants"
            :loading="loading"
            :pagination="{ 
                page: page,
                pageSize: perPage,
                itemCount: total,
                onChange: handlePageChange
            }"
            class="min-w-[600px]" 
        />
      </div>
      
  </div>
</template>

<style scoped>
.content-visibility-auto {
  content-visibility: auto;
  contain-intrinsic-size: 500px; /* Approximate height of table to prevent scrollbar jumping */
}
</style>
