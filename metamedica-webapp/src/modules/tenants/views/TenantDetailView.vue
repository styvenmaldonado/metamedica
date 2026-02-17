<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { 
  NIcon, useMessage, NModal
} from 'naive-ui';
import { 
  PencilOutline, TrashOutline, ArrowBackOutline, 
  ReaderOutline, 
  PeopleOutline, ShieldCheckmarkOutline, 
  LayersOutline, GlobeOutline, WarningOutline
} from '@vicons/ionicons5';
import { useTenantStore } from '@/stores/tenant';
import { useTenantHierarchy } from '@/composables/useTenantHierarchy';
import { useResource } from '@/composables/useResource';
import PageSkeleton from '@/components/ui/PageSkeleton.vue';

const route = useRoute();
const router = useRouter();
const message = useMessage();
const tenantStore = useTenantStore();

const tenantId = route.params.id as string;
const { data: hierarchy, loading: hierarchyLoading } = useTenantHierarchy(tenantId);

const tenant = computed(() => tenantStore.currentTenant);

// Data Fetching with useResource
const { execute: initData, loading: isLoadingData } = useResource(
    async () => {
        return await tenantStore.fetchTenant(tenantId);
    },
    { 
        showError: true 
    }
);

const showDeleteModal = ref(false);
const deleteConfirmationText = ref('');
const deleteLoading = ref(false);

const openDeleteModal = () => {
    deleteConfirmationText.value = '';
    showDeleteModal.value = true;
};

const confirmDelete = async () => {
    if (deleteConfirmationText.value !== tenant.value?.name) return;
    
    deleteLoading.value = true;
    try {
        const { TenantApi } = await import('@/services/TenantApi');
        await TenantApi.deleteTenant(tenantId);
        message.success('Tenant eliminado');
        showDeleteModal.value = false;
        router.push('/tenants');
    } catch (error) {
        message.error('Error al eliminar tenant');
    } finally {
        deleteLoading.value = false;
    }
};

// Sync active tab with route name
const activeTab = computed(() => {
    const name = route.name as string;
    if (name?.includes('General')) return 'general';
    if (name?.includes('Users')) return 'users';
    if (name?.includes('Roles')) return 'roles';
    if (name?.includes('Groups')) return 'groups';
    if (name?.includes('Clients')) return 'clients';
    return 'general';
});

const handleTabClick = (tabId: string) => {
    const routeNames: Record<string, string> = {
        general: 'TenantGeneral',
        users: 'TenantUsers',
        roles: 'TenantRoles',
        groups: 'TenantGroups',
        clients: 'TenantClients'
    };
    router.push({ name: routeNames[tabId], params: { id: tenantId } });
};

const tabs = computed(() => [
    { id: 'general', label: 'General', icon: ReaderOutline },
    { id: 'users', label: 'Usuarios', icon: PeopleOutline, count: hierarchy.value?.users.count },
    { id: 'roles', label: 'Roles', icon: ShieldCheckmarkOutline, count: hierarchy.value?.roles.count },
    { id: 'groups', label: 'Grupos', icon: LayersOutline, count: hierarchy.value?.groups.count },
    { id: 'clients', label: 'Clientes', icon: GlobeOutline, count: hierarchy.value?.clients.count }
]);

onMounted(() => {
    initData();
});
</script>

<template>
  <div v-if="isLoadingData && !tenant">
      <PageSkeleton />
  </div>
  <div class="page-container flex flex-col gap-4" v-else-if="tenant">
      
      <!-- Header with Glass/Neu effect -->
      <div class="flex flex-col md:flex-row items-start md:items-center justify-between gap-4">
          <div class="flex flex-col gap-1 w-full md:w-auto">
               <button 
                  @click="router.push('/tenants')" 
                  class="group flex items-center gap-1.5 px-2 -ml-2 py-1 rounded-md text-gray-400 hover:text-gray-600 hover:bg-gray-100/50 transition-all duration-200 w-fit"
               >
                   <NIcon size="16" class="group-hover:-translate-x-0.5 transition-transform"><ArrowBackOutline /></NIcon>
                   <span class="text-xs font-semibold tracking-wide uppercase">Volver a Cuentas Comerciales</span>
               </button>
               <div class="flex items-center gap-4 flex-wrap mt-1">
                   <div>
                      <h1 class="text-2xl md:text-3xl font-bold text-gray-800 m-0 break-all leading-tight tracking-tight">{{ tenant.name }}</h1>
                   </div>
                   <div :class="`px-2.5 py-0.5 rounded-md text-[10px] font-black tracking-widest ${tenant.is_active ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`">
                      {{ tenant.is_active ? 'ACTIVO' : 'INACTIVO' }}
                   </div>
               </div>
          </div>
          <div class="flex items-center gap-4 md:gap-6 w-full md:w-auto justify-between md:justify-end">
               <!-- Actions: Icon only on Mobile, Icon+Text on Desktop -->
               <div class="flex items-center gap-3 pl-4">
                  <button 
                      class="group p-2 md:px-3 md:py-2 rounded-xl bg-gray-50 transition-all duration-200 flex items-center gap-2 hover:bg-white hover:shadow-md border border-transparent hover:border-gray-200" 
                      title="Editar"
                      @click="message.info('El modo edición ya está activo')"
                  >
                       <NIcon size="20" class="text-gray-400 group-hover:text-primary transition-colors">
                           <PencilOutline />
                       </NIcon>
                       <span class="hidden md:inline text-xs font-bold text-gray-500 group-hover:text-primary transition-colors uppercase tracking-wider">Configuración</span>
                  </button>
                  <button 
                      @click="openDeleteModal"
                      class="group p-2 md:px-3 md:py-2 rounded-xl border border-red-50 bg-red-50 text-red-600 hover:bg-red-600 hover:text-white transition-all duration-200 flex items-center gap-2 shadow-sm shadow-red-50" 
                      title="Eliminar"
                  >
                      <NIcon size="20" class="text-red-500 group-hover:text-white transition-colors">
                          <TrashOutline />
                      </NIcon>
                      <span class="hidden md:inline text-xs font-bold transition-colors uppercase tracking-wider">Eliminar</span>
                  </button>
               </div>
          </div>
      </div>

      <!-- Minimalist Stats Row (Horizontal Scroll on Mobile/Tablet) -->
      <div v-if="hierarchyLoading" class="flex lg:grid lg:grid-cols-4 gap-4 my-2 overflow-hidden">
          <div v-for="i in 4" :key="i" class="flex-none w-64 lg:w-auto h-24 bg-gray-50 rounded-2xl animate-pulse border border-gray-100"></div>
      </div>
      <div v-else-if="hierarchy" class="flex lg:grid lg:grid-cols-4 gap-4 my-2 overflow-x-auto snap-x snap-mandatory no-scrollbar pb-2 -mx-5 px-5 lg:mx-0 lg:px-0">
          <!-- Users -->
          <div class="flex-none w-60 lg:w-auto snap-center bg-white p-4 rounded-2xl border border-gray-100 shadow-sm flex items-center justify-between group hover:shadow-md transition-all duration-200">
             <div class="flex flex-col gap-1">
                 <p class="text-[10px] uppercase font-bold text-gray-400 tracking-widest">Usuarios</p>
                 <p class="text-2xl font-black text-gray-800 tracking-tighter">{{ hierarchy.users.count }}</p>
             </div>
             <div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-500 flex items-center justify-center group-hover:bg-blue-500 group-hover:text-white transition-all duration-300">
                 <NIcon size="18">
                     <PeopleOutline />
                 </NIcon>
             </div>
          </div>

          <!-- Roles -->
          <div class="flex-none w-60 lg:w-auto snap-center bg-white p-4 rounded-2xl border border-gray-100 shadow-sm flex items-center justify-between group hover:shadow-md transition-all duration-200">
             <div class="flex flex-col gap-1">
                 <p class="text-[10px] uppercase font-bold text-gray-400 tracking-widest">Roles</p>
                 <p class="text-2xl font-black text-gray-800 tracking-tighter">{{ hierarchy.roles.count }}</p>
             </div>
             <div class="w-10 h-10 rounded-xl bg-indigo-50 text-indigo-500 flex items-center justify-center group-hover:bg-indigo-500 group-hover:text-white transition-all duration-300">
                 <NIcon size="18">
                     <ShieldCheckmarkOutline />
                 </NIcon>
             </div>
          </div>

          <!-- Groups -->
          <div class="flex-none w-60 lg:w-auto snap-center bg-white p-4 rounded-2xl border border-gray-100 shadow-sm flex items-center justify-between group hover:shadow-md transition-all duration-200">
             <div class="flex flex-col gap-1">
                 <p class="text-[10px] uppercase font-bold text-gray-400 tracking-widest">Grupos</p>
                 <p class="text-2xl font-black text-gray-800 tracking-tighter">{{ hierarchy.groups.count }}</p>
             </div>
             <div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-500 flex items-center justify-center group-hover:bg-emerald-500 group-hover:text-white transition-all duration-300">
                 <NIcon size="18">
                     <LayersOutline />
                 </NIcon>
             </div>
          </div>

          <!-- Clients -->
          <div class="flex-none w-60 lg:w-auto snap-center bg-white p-4 rounded-2xl border border-gray-100 shadow-sm flex items-center justify-between group hover:shadow-md transition-all duration-200">
             <div class="flex flex-col gap-1">
                 <p class="text-[10px] uppercase font-bold text-gray-400 tracking-widest">Clientes</p>
                 <p class="text-2xl font-black text-gray-800 tracking-tighter">{{ hierarchy.clients.count }}</p>
             </div>
             <div class="w-10 h-10 rounded-xl bg-orange-50 text-orange-500 flex items-center justify-center group-hover:bg-orange-500 group-hover:text-white transition-all duration-300">
                 <NIcon size="18">
                     <GlobeOutline />
                 </NIcon>
             </div>
          </div>
      </div>

      <!-- Custom Dynamic Tabs -->
      <div class="flex items-center gap-1.5 p-1.5 bg-gray-50 p-1.5 rounded-2xl border border-gray-100 overflow-x-auto no-scrollbar ">
          <button 
              v-for="tab in tabs" 
              :key="tab.id"
              @click="handleTabClick(tab.id)"
              class="group flex items-center gap-2 px-5 py-2.5 rounded-xl text-xs font-bold transition-all duration-300 outline-none whitespace-nowrap"
              :class="activeTab === tab.id 
                  ? 'bg-white text-primary shadow-sm ring-1 ring-black/5' 
                  : 'text-gray-400 hover:text-gray-600 hover:bg-white/50'"
          >
              <NIcon size="16" class="opacity-80 group-hover:scale-110 transition-transform">
                  <component :is="tab.icon" />
              </NIcon>
              {{ tab.label }}
              <span v-if="tab.count !== undefined" 
                    class="ml-2 px-1.5 py-0.5 rounded-lg text-[10px] font-black transition-all"
                    :class="activeTab === tab.id ? 'bg-primary text-white' : 'bg-gray-200 text-gray-500'">
                  {{ tab.count }}
              </span>
          </button>
      </div>

      <!-- Tab Content Area -->
      <div class="relative min-h-[500px] mt-2">
           <router-view v-slot="{ Component }">
                <transition 
                    name="fade-slide" 
                    mode="out-in"
                >
                    <component :is="Component" :tenantId="tenantId" />
                </transition>
           </router-view>
      </div>
      
      <!-- Minimalist Delete Confirmation Modal -->
      <NModal v-model:show="showDeleteModal" transform-origin="center">
          <div class="bg-white rounded-2xl p-6 w-[400px] shadow-2xl border border-red-50">
              <div class="flex flex-col items-center gap-4 text-center">
                  <div class="w-12 h-12 rounded-full bg-red-50 text-red-500 flex items-center justify-center mb-2">
                       <NIcon size="24"><WarningOutline /></NIcon>
                  </div>
                  
                  <h3 class="text-xl font-bold text-gray-800 tracking-tight">¿Eliminar Cuenta Comercial?</h3>
                  
                  <p class="text-sm text-gray-500 leading-relaxed">
                      Esta acción es permanente y no se puede deshacer. Todos los datos asociados (usuarios, configuraciones) se perderán.
                  </p>
                  
                  <div class="w-full bg-red-50/30 p-3 rounded-xl border border-red-100 text-xs text-red-700 font-medium">
                      Escribe <span class="font-black select-all">{{ tenant?.name }}</span> para confirmar.
                  </div>

                  <input 
                      v-model="deleteConfirmationText"
                      type="text"
                      class="w-full px-4 py-3 bg-white border border-gray-200 rounded-xl outline-none focus:border-red-500 focus:ring-4 focus:ring-red-500/10 text-center transition-all font-bold text-gray-700"
                      placeholder="Nombre del tenant"
                  />
                  
                  <div class="flex gap-3 w-full mt-2">
                      <button 
                          @click="showDeleteModal = false"
                          class="flex-1 px-4 py-2.5 rounded-xl text-xs font-bold text-gray-500 hover:bg-gray-100 transition-colors uppercase tracking-widest"
                      >
                          Cerrar
                      </button>
                      <button 
                          @click="confirmDelete"
                          :disabled="deleteConfirmationText !== tenant?.name || deleteLoading"
                          class="flex-1 px-4 py-2.5 rounded-xl bg-red-600 text-white text-xs font-black hover:bg-red-700 disabled:opacity-50 disabled:cursor-not-allowed transition-all shadow-lg shadow-red-200 uppercase tracking-widest"
                      >
                          <span v-if="deleteLoading">ELIMINANDO...</span>
                          <span v-else>ELIMINAR AHORA</span>
                      </button>
                  </div>
              </div>
          </div>
      </NModal>
  </div>
</template>

<style scoped>
.no-scrollbar::-webkit-scrollbar {
    display: none;
}
.no-scrollbar {
    -ms-overflow-style: none;
    scrollbar-width: none;
}

/* Transitions */
.fade-slide-enter-active,
.fade-slide-leave-active {
  transition: all 0.25s ease-out;
}

.fade-slide-enter-from {
  opacity: 0;
  transform: translateY(10px);
}

.fade-slide-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}
</style>