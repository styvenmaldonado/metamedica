<script setup lang="ts">
import { h, reactive, computed, watch } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { 
    useMessage, NPopconfirm, NTooltip, NDataTable, NTag, NIcon, NButton, 
    NAvatar, NSelect, NPopover, NSwitch, NDivider
} from 'naive-ui';
import { 
    SearchOutline, AddOutline, CreateOutline, TrashOutline, PowerOutline,
    FilterOutline, ChevronDownOutline, PersonCircleOutline, EyeOutline
} from '@vicons/ionicons5';
import { useAuthSearch } from '@/composables/useAuthSearch';
import { UserApi } from '@/services/UserApi';
import type { User } from '@/types/api/search';

const message = useMessage();
const router = useRouter();
const route = useRoute();

const props = defineProps<{
  tenantId?: string;
}>();

// --- SMART FILTERS STATE ---
const filters = reactive({
    isEnabled: (route.query.isEnabled as string) || 'all',
    isSuperAdmin: (route.query.isSuperAdmin as string) || 'all',
    mfaEnabled: (route.query.mfaEnabled as string) || 'all',
    status: (route.query.status as string) || null,
});

const filterString = computed(() => {
    const parts: string[] = [];
    if (filters.isEnabled !== 'all') parts.push(`is_enabled:=${filters.isEnabled}`);
    if (filters.isSuperAdmin !== 'all') parts.push(`is_super_admin:=${filters.isSuperAdmin}`);
    if (filters.mfaEnabled !== 'all') parts.push(`mfa_enabled:=${filters.mfaEnabled}`);
    if (filters.status) parts.push(`status:=${filters.status}`);
    return parts.length > 0 ? parts.join(' && ') : undefined;
});

const { 
  query, 
  results: users, 
  loading, 
  page, 
  perPage, 
  total,
  refresh
} = useAuthSearch<User>({
  domain: 'users',
  filters: filterString,
  scope: props.tenantId ? { tenant_id: props.tenantId } : undefined
});

// Update URL when local filters change
watch(filters, (newFilters) => {
    const newQuery = { ...route.query };
    
    if (newFilters.isEnabled !== 'all') newQuery.isEnabled = newFilters.isEnabled;
    else delete newQuery.isEnabled;
    
    if (newFilters.isSuperAdmin !== 'all') newQuery.isSuperAdmin = newFilters.isSuperAdmin;
    else delete newQuery.isSuperAdmin;

    if (newFilters.mfaEnabled !== 'all') newQuery.mfaEnabled = newFilters.mfaEnabled;
    else delete newQuery.mfaEnabled;

    if (newFilters.status) newQuery.status = newFilters.status;
    else delete newQuery.status;

    router.replace({ query: newQuery });
}, { deep: true });

// Sync internal filters if URL changes (back button)
watch(() => route.query, (newQuery) => {
    if (newQuery.isEnabled !== filters.isEnabled) filters.isEnabled = (newQuery.isEnabled as string) || 'all';
    if (newQuery.isSuperAdmin !== filters.isSuperAdmin) filters.isSuperAdmin = (newQuery.isSuperAdmin as string) || 'all';
    if (newQuery.mfaEnabled !== filters.mfaEnabled) filters.mfaEnabled = (newQuery.mfaEnabled as string) || 'all';
    if (newQuery.status !== filters.status) filters.status = (newQuery.status as string) || null;
});

const handlePageChange = (newPage: number) => {
    page.value = newPage;
};

// --- HELPERS ---
const formatDate = (dateStr?: string) => {
    if (!dateStr) return 'Nunca';
    return new Date(dateStr).toLocaleString('es-ES', {
        day: '2-digit',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
    });
};

const getStatusType = (status: string) => {
    switch(status.toLowerCase()) {
        case 'active': return 'success';
        case 'pending_setup': return 'warning';
        case 'disabled': return 'error';
        default: return 'default';
    }
};

const resetFilters = () => {
    filters.isEnabled = 'all';
    filters.isSuperAdmin = 'all';
    filters.mfaEnabled = 'all';
    filters.status = null;
    query.value = '*';
};

// --- CRUD ACTIONS ---
const handleCreate = () => {
    if (props.tenantId) {
        router.push(`/tenants/${props.tenantId}/users/create`);
    } else {
        router.push('/users/create');
    }
};

const handleView = (user: User) => {
    if (props.tenantId) {
        router.push(`/tenants/${props.tenantId}/users/${user.id}`);
    } else {
        router.push(`/users/${user.id}`);
    }
};

const handleEdit = (user: User) => {
    if (props.tenantId) {
        router.push(`/tenants/${props.tenantId}/users/${user.id}/edit`);
    } else {
        router.push(`/users/${user.id}/edit`);
    }
};

const handleToggleStatus = async (user: User) => {
    try {
        await UserApi.changeStatus(user.id, !user.is_enabled);
        message.success(`Usuario ${user.is_enabled ? 'desactivado' : 'activado'} correctamente`);
        refresh();
    } catch (e) {
        message.error('Error al actualizar el estado del usuario');
    }
};

const handleDelete = async (user: User) => {
    try {
        await UserApi.deleteUser(user.id);
        message.success('Usuario eliminado permanentemente');
        refresh();
    } catch (e) {
        message.error('No se pudo eliminar el usuario');
    }
};

// --- TABLE COLUMNS ---
const columns = [
  {
    title: 'Usuario',
    key: 'name',
    width: 320,
    render(row: User) {
       const initials = `${row.first_name?.[0] || 'U'}${row.last_name?.[0] || ''}`.toUpperCase();
       return h('div', { 
           class: 'flex items-center gap-4 cursor-pointer group py-2',
           onClick: () => handleEdit(row)
       }, [
            h(NAvatar, {
                round: true,
                size: 44,
                src: row.image,
                fallbackSrc: undefined,
                class: 'transition-all duration-500'
            }, { default: () => initials }),
            h('div', { class: 'flex flex-col gap-0 min-w-0' }, [
                 h('div', { class: 'flex items-center gap-2' }, [
                    h('span', { class: 'font-bold text-gray-800 group-hover:text-primary transition-colors truncate tracking-tight text-[13px]' }, `${row.first_name} ${row.last_name}`),
                    row.is_super_admin ? h('div', { class: 'w-1 h-1 rounded-full bg-amber-400' }) : null
                 ]),
                 h('span', { class: 'text-[9px] text-gray-400 font-medium tracking-wider opacity-60 uppercase' }, row.id.split('-')[0])
            ])
       ])
    }
  },
  {
    title: 'Contacto',
    key: 'email',
    width: 240,
    render(row: User) {
        return h('div', { class: 'flex flex-col gap-1' }, [
            h('span', { class: 'text-[12px] font-medium text-gray-600' }, row.email),
            h('div', { class: 'flex items-center gap-2' }, [
                row.is_email_verified ? 
                    h('span', { class: 'text-[9px] text-emerald-500 font-bold tracking-widest uppercase opacity-80' }, 'Verificado') :
                    h('span', { class: 'text-[9px] text-amber-500 font-bold tracking-widest uppercase opacity-80' }, 'Pendiente')
            ])
        ])
    }
  },
  {
    title: 'Actividad',
    key: 'last_login_at',
    width: 200,
    render(row: User) {
        return h('div', { class: 'flex flex-col gap-0.5' }, [
            h('span', { class: 'text-[11px] font-medium text-gray-500' }, formatDate(row.last_login_at)),
            h('span', { class: 'text-[9px] text-gray-300 font-medium' }, [
                'Alta: ',
                h('span', { class: 'opacity-70' }, new Date(row.created_at).toLocaleDateString())
            ])
        ])
    }
  },
  {
    title: 'Estado',
    key: 'status',
    width: 180,
    render(row: User) {
       return h('div', { class: 'flex items-center gap-3' }, [
           h(NTag, 
            { type: getStatusType(row.status), size: 'small', bordered: false, class: 'px-2 py-0 bg-transparent !text-[10px] uppercase font-bold tracking-widest' }, 
            { default: () => row.status.replace('_', ' ') }
           ),
           row.mfa_enabled ? h('div', { class: 'w-1 h-1 rounded-full bg-primary' }) : null
       ])
    }
  },
  {
    title: 'Gestión',
    key: 'actions',
    align: 'right' as const,
    width: 140,
    fixed: 'right' as const,
    render(row: User) {
       return h('div', { class: 'flex items-center justify-end gap-1 px-2' }, [
            h(NTooltip, { trigger: 'hover', placement: 'top' }, {
                trigger: () => h(NButton, { 
                    size: 'small', 
                    quaternary: true, 
                    circle: true, 
                    class: 'hover:bg-primary/10 hover:text-primary transition-all active:scale-90',
                    onClick: () => handleView(row) 
                }, { icon: () => h(NIcon, null, { default: () => h(EyeOutline) }) }),
                default: () => 'Visualizar Detalles'
            }),
            h(NTooltip, { trigger: 'hover', placement: 'top' }, {
                trigger: () => h(NButton, { 
                    size: 'small', 
                    quaternary: true, 
                    circle: true, 
                    class: 'hover:bg-primary/10 hover:text-primary transition-all active:scale-90',
                    onClick: () => handleEdit(row) 
                }, { icon: () => h(NIcon, null, { default: () => h(CreateOutline) }) }),
                default: () => 'Configurar Usuario'
            }),
            h(NPopconfirm, { onPositiveClick: () => handleToggleStatus(row) }, {
                trigger: () => h(NButton, { 
                    size: 'small', 
                    quaternary: true, 
                    circle: true, 
                    type: row.is_enabled ? 'warning' : 'success',
                    class: row.is_enabled ? 'hover:bg-amber-50 active:scale-90' : 'hover:bg-green-50 active:scale-90',
                }, { icon: () => h(NIcon, null, { default: () => h(PowerOutline) }) }),
                default: () => row.is_enabled ? '¿Seguro que deseas DESACTIVAR el acceso de este usuario?' : '¿Deseas RESTAURAR el acceso para este usuario?'
            }),
            h(NPopconfirm, { onPositiveClick: () => handleDelete(row) }, {
                trigger: () => h(NButton, { 
                    size: 'small', 
                    quaternary: true, 
                    circle: true, 
                    type: 'error', 
                    class: 'hover:bg-red-50 text-red-300 hover:text-red-500 active:scale-90' 
                }, { icon: () => h(NIcon, null, { default: () => h(TrashOutline) }) }),
                default: () => '¿Eliminar permanentemente de la base de datos? Esta operación es IRREVERSIBLE.'
            })
       ])
    }
  }
];
</script>

<template>
  <div class="flex flex-col gap-4 animate-fade-in">
    <!-- TOOLBAR -->
    <div class="flex flex-col md:flex-row items-center justify-between bg-white p-2 rounded-xl shadow-sm border border-gray-100 gap-3">
        <!-- Search -->
        <div class="relative w-full md:max-w-md group">
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-gray-400 group-focus-within:text-primary transition-colors">
                <NIcon size="18"><SearchOutline /></NIcon>
            </div>
            <input 
              v-model="query" 
              type="text"
              class="w-full pl-10 pr-4 py-2 bg-transparent outline-none text-gray-600 placeholder-gray-400 text-sm transition-all"
              placeholder="Buscar por nombre, email o ID..."
            />
        </div>

        <div class="flex items-center gap-2 w-full md:w-auto justify-end border-t md:border-t-0 pt-2 md:pt-0 border-gray-50">
            <!-- Filter Popover -->
            <NPopover trigger="click" placement="bottom-end" :show-arrow="false" style="padding: 0; width: 280px; border-radius: 12px; box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1)">
                <template #trigger>
                    <button class="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium text-gray-600 hover:bg-gray-50 hover:text-primary transition-all duration-200 relative">
                        <NIcon size="16"><FilterOutline /></NIcon>
                        Filtros
                        <NIcon size="12" class="opacity-50"><ChevronDownOutline /></NIcon>
                        <div v-if="filterString" class="w-1.5 h-1.5 rounded-full bg-primary absolute top-2 right-2"></div>
                    </button>
                </template>
                
                <div class="p-4 flex flex-col gap-4 bg-white">
                    <div class="flex items-center justify-between px-1">
                        <span class="text-xs font-bold text-gray-400 uppercase tracking-wider">Filtros Avanzados</span>
                        <NButton text type="primary" size="tiny" @click="resetFilters">Limpiar</NButton>
                    </div>
                    
                    <div class="flex flex-col gap-3">
                        <div class="flex flex-col gap-1.5">
                            <label class="text-[10px] font-bold text-gray-400 uppercase tracking-widest px-1">Estado de Cuenta</label>
                            <NSelect 
                                v-model:value="filters.isEnabled" 
                                size="small"
                                :options="[
                                    { label: 'Todos', value: 'all' },
                                    { label: 'Solo Activos', value: 'true' },
                                    { label: 'Solo Inactivos', value: 'false' },
                                ]" 
                            />
                        </div>

                        <div class="flex flex-col gap-1.5">
                            <label class="text-[10px] font-bold text-gray-400 uppercase tracking-widest px-1">Flujo de Usuario</label>
                            <NSelect 
                                v-model:value="filters.status" 
                                placeholder="Cualquier flujo" 
                                clearable 
                                size="small"
                                :options="[
                                    { label: 'Activos', value: 'active' },
                                    { label: 'Pendientes', value: 'pending_setup' },
                                    { label: 'Desactivados', value: 'disabled' },
                                ]" 
                            />
                        </div>

                        <NDivider style="margin: 4px 0" />

                        <div class="flex items-center justify-between px-1">
                            <span class="text-xs font-medium text-gray-600">Super Admins</span>
                            <NSwitch v-model:value="filters.isSuperAdmin" checked-value="true" unchecked-value="all" size="small" />
                        </div>

                        <div class="flex items-center justify-between px-1">
                            <span class="text-xs font-medium text-gray-600">MFA Activado</span>
                            <NSwitch v-model:value="filters.mfaEnabled" checked-value="true" unchecked-value="all" size="small" />
                        </div>
                    </div>
                </div>
            </NPopover>

            <button 
                @click="handleCreate" 
                class="flex items-center gap-2 px-4 py-2 bg-primary text-white rounded-lg text-sm font-bold shadow-sm hover:bg-primary-dark transition-all duration-200"
            >
                <NIcon size="18"><AddOutline /></NIcon>
                <span>Nuevo Usuario</span>
            </button>
        </div>
    </div>

    <!-- DATA TABLE -->
    <div class="flex flex-col gap-4">
        <!-- Results Summary -->
        <div class="flex items-center justify-between px-1">
            <div class="flex items-center gap-4 text-xs">
                <span class="text-gray-400 font-medium">Resultados: {{ total }}</span>
                <span v-if="filterString" class="text-primary/50 font-bold tracking-tight cursor-pointer hover:text-primary transition-colors" @click="resetFilters">
                  Limpiar filtros activos
                </span>
            </div>
        </div>

        <div class="bg-white border-t border-gray-50 overflow-hidden">
            <NDataTable
                remote
                :columns="columns"
                :data="users"
                :loading="loading"
                :bordered="false"
                class="user-table-minimal"
                @update:page="handlePageChange"
            >
                <template #empty>
                    <div class="py-20 flex flex-col items-center gap-4">
                        <div class="w-16 h-16 bg-gray-50 rounded-full flex items-center justify-center text-gray-300">
                            <NIcon size="32"><PersonCircleOutline /></NIcon>
                        </div>
                        <div class="flex flex-col items-center">
                            <span class="text-gray-600 font-bold text-lg">No se encontraron usuarios</span>
                            <p class="text-gray-400 text-sm">Intenta ajustar los filtros o la búsqueda</p>
                        </div>
                        <NButton secondary round @click="resetFilters">Ver todos los usuarios</NButton>
                    </div>
                </template>
            </NDataTable>
            
            <!-- Simple Pagination Footer -->
            <div class="border-t border-gray-50 px-4 py-3 flex items-center justify-between text-xs">
                <span class="text-gray-400">Página {{ page }} de {{ Math.ceil(total / perPage) || 1 }}</span>

                <div class="flex items-center gap-1">
                    <NButton 
                        text 
                        size="tiny" 
                        :disabled="page === 1" 
                        @click="handlePageChange(page - 1)"
                        class="!px-3 !text-gray-400 hover:!text-primary font-medium"
                    >
                        Anterior
                    </NButton>
                    <div class="flex gap-2 mx-2">
                        <button 
                            v-for="p in Math.min(Math.ceil(total / perPage), 5)" 
                            :key="p"
                            @click="handlePageChange(p)"
                            class="text-[11px] font-medium transition-colors hover:text-primary"
                            :class="page === p ? 'text-primary font-bold underline underline-offset-4' : 'text-gray-400'"
                        >
                            {{ p }}
                        </button>
                    </div>
                    <NButton 
                        text 
                        size="tiny" 
                        :disabled="page >= Math.ceil(total / perPage)" 
                        @click="handlePageChange(page + 1)"
                        class="!px-3 !text-gray-400 hover:!text-primary font-medium"
                    >
                        Siguiente
                    </NButton>
                </div>
            </div>
        </div>
    </div>
  </div>
</template>

<style scoped>
:deep(.user-table-minimal) {
    --n-border-radius: 0;
    --n-header-color: transparent;
    --n-header-text-color: #9ca3af;
    --n-header-font-weight: 500;
}

:deep(.user-table-minimal .n-data-table-th) {
    font-size: 11px;
    letter-spacing: 0.02em;
    padding: 20px 12px;
    font-weight: 700;
    color: #4b5563;
    background-color: #f9fafb !important;
    border-bottom: 1px solid #f1f5f9;
}

:deep(.user-table-minimal .n-data-table-td) {
    padding: 16px 12px;
    border-bottom: 1px solid #f8fafc;
}

:deep(.user-table-minimal .n-data-table-tr:hover .n-data-table-td) {
    background-color: #fafbfc;
}

.animate-fade-in {
    animation: fadeIn 0.4s ease-out;
}

@keyframes fadeIn {
    from { opacity: 0; transform: translateY(10px); }
    to { opacity: 1; transform: translateY(0); }
}
</style>
