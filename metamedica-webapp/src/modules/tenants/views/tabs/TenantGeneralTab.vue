<script setup lang="ts">
import { ref, watch, toRaw, computed } from 'vue';
import { 
  NSelect, NSwitch, useMessage, NModal, NIcon
} from 'naive-ui';
import { WarningOutline } from '@vicons/ionicons5';
import { useTenantStore } from '@/stores/tenant';
import { type UpdateTenantPolicyRequest } from '@/services/TenantApi';
import { useHotForm } from '@/composables/useHotForm';
import { useRouter } from 'vue-router';
import NeuCard from '@/components/ui/NeuCard.vue';
import PasswordRegexInput from '@/components/tenants/PasswordRegexInput.vue';

const props = defineProps<{
  tenantId: string;
}>();

const tenantStore = useTenantStore();
const message = useMessage();
const router = useRouter();

const tenant = computed(() => tenantStore.currentTenant);

// Policy Form Model
const policyModel = ref<UpdateTenantPolicyRequest>({});
const mfaOptions = [
    { label: 'Desactivado', value: 'OFF' },
    { label: 'Opcional', value: 'OPTIONAL' },
    { label: 'Requerido', value: 'REQUIRED' }
];

// Initialize form from current tenant data
if (tenant.value) {
    policyModel.value = {
        name: tenant.value.name,
        fhir_base_url: tenant.value.fhir_config.fhir_base_url,
        token_ttl_seconds: tenant.value.security_config.token_ttl_seconds,
        password_complexity_regex: tenant.value.security_config.password_complexity_regex,
        mfa_enforcement_status: tenant.value.security_config.mfa_enforcement_status
    };
}

// Hot Form Logic
const { isSaving, lastSavedAt, error: saveError, setInitialData } = useHotForm(policyModel, {
    onSave: async (data) => {
        await tenantStore.updatePolicy(props.tenantId, toRaw(data));
    },
    debounceTime: 1000
});

// Set initial data for dirty check
if (tenant.value) {
    setInitialData({ ...policyModel.value });
}

watch(saveError, (err) => {
    if (err) message.error('Error al guardar cambios automáticos');
});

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
        await TenantApi.deleteTenant(props.tenantId);
        message.success('Tenant eliminado');
        showDeleteModal.value = false;
        router.push('/tenants');
    } catch (error) {
        message.error('Error al eliminar tenant');
    } finally {
        deleteLoading.value = false;
    }
};

const handleStatusChange = async (newValue: boolean) => {
    try {
        const { TenantApi } = await import('@/services/TenantApi');
        await TenantApi.changeStatus(props.tenantId, newValue);
        message.success(`Tenant ${newValue ? 'activado' : 'desactivado'} correctamente`);
        // Refresh data is handled by parent or by fetching again here
        await tenantStore.fetchTenant(props.tenantId);
    } catch (error) {
        message.error('Error al cambiar estado del tenant');
    }
};
</script>

<template>
  <div class="animate-in fade-in slide-in-from-bottom-2 duration-300 flex flex-col gap-6 bg-white" v-if="tenant">
      <!-- Status Box at Top (Quick Action) -->
      <div class="flex items-center justify-between p-4 bg-gray-50 rounded-2xl border border-gray-100 mb-2">
          <div class="flex flex-col gap-0.5">
              <span class="text-xs font-bold text-gray-400 uppercase tracking-wider">Estado de Operación</span>
              <span class="text-sm font-medium" :class="tenant.is_active ? 'text-green-600' : 'text-red-600'">
                  {{ tenant.is_active ? 'Este tenant está recibiendo tráfico y procesando solicitudes.' : 'Este tenant está suspendido temporalmente.' }}
              </span>
          </div>
          <div class="flex items-center gap-3 bg-white p-2 px-3 rounded-xl shadow-sm border border-gray-100">
                <NSwitch 
                    :value="tenant.is_active" 
                    @update:value="handleStatusChange" 
                    size="small"
                >
                    <template #checked>Activo</template>
                    <template #unchecked>Inactivo</template>
                </NSwitch>
          </div>
      </div>

      <!-- Hot Form Configuration Card -->
      <NeuCard title="Información General" class="bg-white">
          <template #extra>
              <div v-if="isSaving" class="text-[10px] text-primary font-bold flex items-center gap-1.5 animate-pulse">
                  <span class="w-1.5 h-1.5 bg-primary rounded-full"></span>
                  GUARDANDO...
              </div>
              <div v-else-if="lastSavedAt" class="text-[10px] text-gray-400 font-medium">
                  AUTO-GUARDADO {{ lastSavedAt.toLocaleTimeString() }}
              </div>
          </template>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <!-- Name Field -->
              <div class="flex flex-col gap-1.5">
                  <label class="text-xs font-semibold text-gray-500 ml-1">Nombre de la Cuenta comercial</label>
                  <div class="flex items-center bg-white p-1.5 rounded-xl border border-gray-200 focus-within:ring-2 focus-within:ring-primary/20 focus-within:border-primary/50 transition-all duration-200">
                     <input 
                        v-model="policyModel.name" 
                        type="text"
                        class="w-full px-3 py-1.5 bg-transparent outline-none text-gray-700 font-medium placeholder-gray-400 text-sm"
                        placeholder="Nombre de la empresa"
                     />
                  </div>
              </div>

              <!-- FHIR URL Field -->
              <div class="flex flex-col gap-1.5">
                  <label class="text-xs font-semibold text-gray-500 ml-1">FHIR Base URL</label>
                  <div class="flex items-center bg-white p-1.5 rounded-xl border border-gray-200 focus-within:ring-2 focus-within:ring-primary/20 focus-within:border-primary/50 transition-all duration-200">
                      <input 
                        v-model="policyModel.fhir_base_url" 
                        type="text"
                        class="w-full px-3 py-1.5 bg-transparent outline-none text-gray-700 font-medium placeholder-gray-400 text-sm"
                        placeholder="https://fhir.example.com"
                     />
                  </div>
              </div>
              
              <!-- MFA Select -->
              <div class="flex flex-col gap-1.5">
                   <label class="text-xs font-semibold text-gray-500 ml-1">MFA Enforcement</label>
                   <NSelect 
                      v-model:value="policyModel.mfa_enforcement_status" 
                      :options="mfaOptions" 
                      class="minimal-select"
                   />
              </div>

              <!-- Token TTL -->
              <div class="flex flex-col gap-1.5">
                   <label class="text-xs font-semibold text-gray-500 ml-1">Token TTL (segundos)</label>
                   <div class="flex items-center bg-white p-1.5 rounded-xl border border-gray-200 focus-within:ring-2 focus-within:ring-primary/20 focus-within:border-primary/50 transition-all duration-200">
                       <input 
                          v-model.number="policyModel.token_ttl_seconds" 
                          type="number"
                          class="w-full px-3 py-1.5 bg-transparent outline-none text-gray-700 font-medium placeholder-gray-400 text-sm"
                          placeholder="3600"
                       />
                   </div>
              </div>
              
              <!-- Regex Password -->
              <div class="md:col-span-2 flex flex-col gap-1.5">
                  <label class="text-xs font-semibold text-gray-500 ml-1">Configuración Estándar de Contraseñas</label>
                   <PasswordRegexInput v-model="policyModel.password_complexity_regex" />
              </div>
          </div>

          <div class="mt-8 pt-6 border-t border-gray-100 flex justify-between items-center">
              <div class="flex flex-col">
                  <span class="text-[10px] uppercase font-bold text-gray-400 tracking-widest">Zona de Peligro</span>
                  <p class="text-xs text-gray-500 mt-1">Eliminar esta cuenta comercial y todos sus datos asociados.</p>
              </div>
              <button 
                  @click="openDeleteModal"
                  class="px-4 py-2 rounded-xl border-2 border-red-50 text-red-600 font-bold text-xs hover:bg-red-500 hover:text-white hover:border-red-500 transition-all duration-200 shadow-sm shadow-red-100"
              >
                  ELIMINAR TENANT
              </button>
          </div>
      </NeuCard>

      <!-- Minimalist Delete Confirmation Modal -->
      <NModal v-model:show="showDeleteModal" transform-origin="center">
          <div class="bg-white rounded-2xl p-6 w-[400px] shadow-xl border border-red-100">
              <div class="flex flex-col items-center gap-4 text-center">
                  <div class="w-12 h-12 rounded-full bg-red-50 text-red-500 flex items-center justify-center mb-2">
                       <NIcon size="24"><WarningOutline /></NIcon>
                  </div>
                  
                  <h3 class="text-xl font-bold text-gray-800">¿Eliminar Cuenta Comercial?</h3>
                  
                  <p class="text-sm text-gray-500 leading-relaxed">
                      Esta acción es permanente y no se puede deshacer. Todos los datos asociados (usuarios, configuraciones) se perderán.
                  </p>
                  
                  <div class="w-full bg-gray-50 p-3 rounded-lg border border-gray-100 text-sm">
                      Escribe <span class="font-bold text-gray-700 select-all">{{ tenant?.name }}</span> para confirmar.
                  </div>

                  <input 
                      v-model="deleteConfirmationText"
                      type="text"
                      class="w-full px-4 py-2 bg-white border border-gray-200 rounded-lg outline-none focus:border-red-500 focus:ring-1 focus:ring-red-500 text-center transition-all"
                      placeholder="Escribe el nombre del tenant"
                  />
                  
                  <div class="flex gap-3 w-full mt-2">
                      <button 
                          @click="showDeleteModal = false"
                          class="flex-1 px-4 py-2 rounded-lg text-gray-600 font-medium hover:bg-gray-100 transition-colors"
                      >
                          Cancelar
                      </button>
                      <button 
                          @click="confirmDelete"
                          :disabled="deleteConfirmationText !== tenant?.name || deleteLoading"
                          class="flex-1 px-4 py-2 rounded-lg bg-red-600 text-white font-bold hover:bg-red-700 disabled:opacity-50 disabled:cursor-not-allowed transition-all shadow-md shadow-red-200"
                      >
                          <span v-if="deleteLoading">Borrando...</span>
                          <span v-else>Eliminar</span>
                      </button>
                  </div>
              </div>
          </div>
      </NModal>
  </div>
</template>

<style scoped>
:deep(.minimal-select .n-base-selection) {
    border-radius: 0.75rem !important;
    border: 1px solid #e5e7eb !important;
    padding-top: 2px;
    padding-bottom: 2px;
    transition: all 0.2s;
}
:deep(.minimal-select .n-base-selection:hover) {
    border-color: #4e54c8 !important;
}
:deep(.minimal-select .n-base-selection--active) {
    border-color: #4e54c8 !important;
    box-shadow: 0 0 0 2px rgba(78, 84, 200, 0.2) !important;
}
</style>
