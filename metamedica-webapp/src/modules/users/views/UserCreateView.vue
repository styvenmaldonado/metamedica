<script setup lang="ts">
import { ref } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { useMessage } from 'naive-ui';
import { UserApi, type CreateUserRequest } from '@/services/UserApi';
import { ArrowBackOutline, PersonAddOutline } from '@vicons/ionicons5';
import { NIcon } from 'naive-ui';
import NeuCard from '@/components/ui/NeuCard.vue';

const router = useRouter();
const route = useRoute();
const message = useMessage();
const loading = ref(false);

const tenantId = route.params.tenantId as string; // Ideally passed via route
const model = ref<CreateUserRequest>({
    email: '',
    first_name: '',
    last_name: '',
    tenant_id: tenantId || '', // Pre-fill if available
});

// If tenantId is missing, we might need a selector or default to something? 
// For now assuming we are in a tenant context or user fills it (if admin).
// But UI for tenant selection is complex. I'll assume standard flow: tenants/:id/users/create.

const handleSubmit = async () => {
    if (!model.value.email || !model.value.first_name || !model.value.last_name || !model.value.tenant_id) {
        message.warning('Todos los campos son obligatorios');
        return;
    }
    
    loading.value = true;
    try {
        await UserApi.createUser(model.value);
        message.success('Usuario creado exitosamente. Se ha enviado un correo de invitación.');
        
        router.back();
    } catch (error: any) {
        message.error(error.message || 'Error al crear usuario');
    } finally {
        loading.value = false;
    }
};
</script>

<template>
  <div class="flex flex-col">
      <!-- Header -->
      <div class="flex items-center gap-1">
           <button 
              @click="router.back()" 
              class="group flex items-center gap-1.5 px-2 -ml-2 py-1 rounded-md text-gray-400 hover:text-gray-600 hover:bg-gray-100/50 transition-all duration-200 w-fit"
           >
               <NIcon size="16" class="group-hover:-translate-x-0.5 transition-transform"><ArrowBackOutline /></NIcon>
               <span class="text-xs font-semibold tracking-wide">Volver</span>
           </button>
      </div>
      
      <div class="flex items-center justify-between mb-6">
          <div class="flex flex-col">
            <h1 class="font-bold text-2xl text-gray-800 flex items-center gap-2">
                <NIcon class="text-primary"><PersonAddOutline/></NIcon>
                Nuevo Usuario
            </h1>
            <h3 class="text-gray-500 text-lg">Registra un nuevo usuario en la organización.</h3>
          </div>
      </div>

      <div class="flex flex-col gap-6 w-full">
          <!-- Main Form Content -->
          <div class="space-y-6">
              <NeuCard title="Información Personal" class="bg-white">
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <!-- First Name -->
                      <div class="flex flex-col gap-1.5">
                          <label class="text-xs font-semibold text-gray-500 ml-1">Nombre <span class="text-red-500">*</span></label>
                          <div class="flex items-center bg-white p-1.5 rounded-xl border border-gray-200 focus-within:border-primary focus-within:ring-4 focus-within:ring-primary/10 transition-all duration-300">
                             <input 
                                v-model="model.first_name" 
                                type="text"
                                class="w-full px-3 py-1.5 bg-transparent outline-none text-gray-700 font-medium placeholder-gray-400 text-sm"
                                placeholder="Ej: Juan"
                             />
                          </div>
                      </div>

                      <!-- Last Name -->
                      <div class="flex flex-col gap-1.5">
                          <label class="text-xs font-semibold text-gray-500 ml-1">Apellido <span class="text-red-500">*</span></label>
                          <div class="flex items-center bg-white p-1.5 rounded-xl border border-gray-200 focus-within:border-primary focus-within:ring-4 focus-within:ring-primary/10 transition-all duration-300">
                             <input 
                                v-model="model.last_name" 
                                type="text"
                                class="w-full px-3 py-1.5 bg-transparent outline-none text-gray-700 font-medium placeholder-gray-400 text-sm"
                                placeholder="Ej: Pérez"
                             />
                          </div>
                      </div>

                      <!-- Email -->
                      <div class="md:col-span-2 flex flex-col gap-1.5">
                          <label class="text-xs font-semibold text-gray-500 ml-1">Correo Electrónico <span class="text-red-500">*</span></label>
                          <div class="flex items-center bg-white p-1.5 rounded-xl border border-gray-200 focus-within:border-primary focus-within:ring-4 focus-within:ring-primary/10 transition-all duration-300">
                             <input 
                                v-model="model.email" 
                                type="email"
                                class="w-full px-3 py-1.5 bg-transparent outline-none text-gray-700 font-medium placeholder-gray-400 text-sm"
                                placeholder="usuario@empresa.com"
                             />
                          </div>
                      </div>

                      <!-- Tenant ID (Auto-filled or manual) -->
                      <div class="md:col-span-2 flex flex-col gap-1.5">
                          <label class="text-xs font-semibold text-gray-500 ml-1">Organización (ID) <span class="text-red-500">*</span></label>
                          <div class="flex items-center bg-white p-1.5 rounded-xl border border-gray-200 bg-gray-50">
                             <input 
                                v-model="model.tenant_id" 
                                type="text"
                                :disabled="!!route.params.tenantId"
                                class="w-full px-3 py-1.5 bg-transparent outline-none text-gray-700 font-mono text-xs placeholder-gray-400"
                                placeholder="UUID de la organización"
                             />
                          </div>
                          <span v-if="!route.params.tenantId" class="text-[10px] text-gray-400 ml-1">Ingresa el ID del Tenant manualmente.</span>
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
                    <span v-if="loading">Guardando...</span>
                    <span v-else>Crear Usuario</span>
                </button>
          </div>
      </div>
  </div>
</template>
