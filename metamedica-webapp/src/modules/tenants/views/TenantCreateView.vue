<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { 
  NSwitch, NSelect, NIcon, useMessage 
} from 'naive-ui';
import { TenantApi, type CreateTenantRequest } from '@/services/TenantApi';
import { ArrowBackOutline } from '@vicons/ionicons5';
import NeuCard from '@/components/ui/NeuCard.vue';
import PasswordRegexInput from '@/components/tenants/PasswordRegexInput.vue';

const router = useRouter();
const message = useMessage();
const loading = ref(false);

const model = ref<CreateTenantRequest>({
    name: '',
    is_active: true,
    security_config: {
        token_ttl_seconds: 3600,
        mfa_enforcement_status: 'OPTIONAL',
        password_complexity_regex: '^(?=.*[A-Za-z])(?=.*\\d)[A-Za-z\\d]{8,}$'
    },
    fhir_config: {
        fhir_base_url: ''
    }
});

const mfaOptions = [
    { label: 'Desactivado', value: 'OFF' },
    { label: 'Opcional', value: 'OPTIONAL' },
    { label: 'Requerido', value: 'REQUIRED' }
];

const handleSubmit = async () => {
    if (!model.value.name) {
        message.warning('El nombre es requerido');
        return;
    }
    
    loading.value = true;
    try {
        await TenantApi.createTenant(model.value);
        message.success('Tenant creado exitosamente');
        router.push('/tenants');
    } catch (error: any) {
        if (error.response && error.response.status === 400) {
            const msg = error.response.data?.message || 'Datos inválidos. Por favor verifique el formulario.';
            message.error(msg);
        } else {
            message.error('Error al crear tenant');
        }
    } finally {
        loading.value = false;
    }
};
</script>

<template>
  <div class="page-container flex flex-col">
      
      <!-- Header -->
      <div class="flex items-center gap-1">
           <button 
              @click="router.back()" 
              class="group flex items-center gap-1.5 px-2 -ml-2 py-1 rounded-md text-gray-400 hover:text-gray-600 hover:bg-gray-100/50 transition-all duration-200 w-fit"
           >
               <NIcon size="16" class="group-hover:-translate-x-0.5 transition-transform"><ArrowBackOutline /></NIcon>
               <span class="text-xs font-semibold tracking-wide">Volver a Cuentas Comerciales</span>
           </button>
      </div>
      
      <div class="flex items-center justify-between">
          <div class="flex flex-col">
            <h1 class="font-bold text-2xl text-gray-800">Nueva Cuenta Comercial</h1>
            <h3 class="text-gray-500 text-lg">Configura los detalles del nuevo tenant.</h3>
          </div>
      </div>

      <div class="flex flex-col gap-6 w-full">
        <NSpace vertical/>
          
          <!-- Main Form Content -->
          <div class="space-y-6">
              <NeuCard title="Información General" class="bg-white">
                  <div class="flex flex-col gap-4">
                      <!-- Name Field -->
                      <div class="flex flex-col gap-1.5">
                          <label class="text-xs font-semibold text-gray-500 ml-1">Nombre de la Organización <span class="text-red-500">*</span></label>
                          <div class="flex items-center bg-white p-1.5 rounded-xl border border-gray-200 focus-within:border-primary focus-within:ring-4 focus-within:ring-primary/10 transition-all duration-300">
                             <input 
                                v-model="model.name" 
                                type="text"
                                class="w-full px-3 py-1.5 bg-transparent outline-none text-gray-700 font-medium placeholder-gray-400 text-sm"
                                placeholder="Ej: Hospital Central"
                             />
                          </div>
                      </div>

                      <!-- Active Switch -->
                      <div class="flex flex-col gap-1.5">
                          <label class="text-xs font-semibold text-gray-500 ml-1">Estado del Tenant</label>
                          <div class="flex items-center gap-3 bg-white p-2 rounded-xl border border-gray-200">
                              <NSwitch v-model:value="model.is_active" size="small">
                                  <template #checked>Activo</template>
                                  <template #unchecked>Inactivo</template>
                              </NSwitch>
                              <span class="text-xs text-gray-400">{{ model.is_active ? 'El tenant está habilitado y puede operar.' : 'El tenant está deshabilitado.' }}</span>
                          </div>
                      </div>

                      <!-- FHIR URL Field -->
                      <div class="flex flex-col gap-1.5">
                          <label class="text-xs font-semibold text-gray-500 ml-1">URL Base FHIR</label>
                          <div class="flex items-center bg-white p-1.5 rounded-xl border border-gray-200 focus-within:border-primary focus-within:ring-4 focus-within:ring-primary/10 transition-all duration-300">
                              <input 
                                v-model="model.fhir_config.fhir_base_url" 
                                type="text"
                                class="w-full px-3 py-1.5 bg-transparent outline-none text-gray-700 font-medium placeholder-gray-400 text-sm"
                                placeholder="https://fhir.example.com"
                             />
                          </div>
                      </div>
                  </div>
              </NeuCard>

              <NeuCard title="Configuración de Seguridad" class="bg-white">
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                       <!-- MFA Select -->
                      <div class="flex flex-col gap-1.5">
                           <label class="text-xs font-semibold text-gray-500 ml-1">Cumplimiento MFA</label>
                           <NSelect 
                              v-model:value="model.security_config.mfa_enforcement_status" 
                              :options="mfaOptions" 
                              class="minimal-select"
                           />
                      </div>

                      <!-- Token TTL -->
                      <div class="flex flex-col gap-1.5">
                           <label class="text-xs font-semibold text-gray-500 ml-1">Token TTL (segundos)</label>
                           <div class="flex items-center bg-white p-1.5 rounded-xl border border-gray-200 focus-within:ring-2 focus-within:ring-primary/20 focus-within:border-primary/50 transition-all duration-200">
                               <input 
                                  v-model.number="model.security_config.token_ttl_seconds" 
                                  type="number"
                                  class="w-full px-3 py-1.5 bg-transparent outline-none text-gray-700 font-medium placeholder-gray-400 text-sm"
                                  placeholder="3600"
                               />
                           </div>
                      </div>

                      <!-- Regex Password -->
                      <div class="md:col-span-2 flex flex-col gap-1.5">
                          <label class="text-xs font-semibold text-gray-500 ml-1">Configuración Estándar de Contraseñas</label>
                           <PasswordRegexInput v-model="model.security_config.password_complexity_regex" />
                      </div>
                  </div>
              </NeuCard>
          </div>

          <!-- Actions Footer -->
          <div class="flex flex-col-reverse sm:flex-row items-center justify-end gap-3 mt-4 pt-4 border-t border-gray-100">
                <button 
                   class="w-full sm:w-auto px-6 py-2.5 rounded-xl text-gray-500 font-medium hover:bg-gray-100 hover:text-gray-700 transition-colors"
                   @click="$router.back()"
                >
                    Cancelar
                </button>
                <button 
                   class="w-full sm:w-auto btn-action-primary"
                   @click="handleSubmit"
                   :disabled="loading"
                >
                    <span v-if="loading">Creando...</span>
                    <span v-else>Crear Cuenta</span>
                </button>
          </div>
      </div>

  </div>
</template>

