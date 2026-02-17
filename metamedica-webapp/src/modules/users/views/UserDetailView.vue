<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { 
  NIcon, NSwitch, useMessage, NSkeleton, NModal, NInput, NButton, NTag, NSteps, NStep, NQrCode 
} from 'naive-ui';
import { 
  ArrowBackOutline, KeyOutline, 
  LockClosedOutline, TrashOutline
} from '@vicons/ionicons5';
import { UserApi, type EnrollMfaResponse } from '@/services/UserApi';
import type { User } from '@/types/api/search'; // Assuming shared type
import NeuCard from '@/components/ui/NeuCard.vue';
import PageSkeleton from '@/components/ui/PageSkeleton.vue';

const route = useRoute();
const router = useRouter();
const message = useMessage();
const loading = ref(true);

const tenantId = route.params.tenantId as string;
const userId = route.params.userId as string;

const user = ref<User | null>(null);

// MFA State
const showMfaModal = ref(false);
const mfaStep = ref<1 | 2>(1);
const mfaData = ref<EnrollMfaResponse | null>(null);
const mfaCode = ref('');
const mfaLoading = ref(false);

const fetchData = async () => {
    loading.value = true;
    try {
        const data = await UserApi.getUser(userId);
        user.value = data;
    } catch (error: any) {
        message.error('Error al cargar usuario');
    } finally {
        loading.value = false;
    }
};

const handleStatusChange = async (newValue: boolean) => {
    try {
        await UserApi.changeStatus(userId, newValue);
        if (user.value) user.value.is_enabled = newValue;
        message.success(`Usuario ${newValue ? 'activado' : 'desactivado'}`);
    } catch (error) {
        message.error('Error al cambiar estado');
    }
};

const handlePasswordReset = async () => {
    if (!user.value || !user.value.email) return;
    try {
        await UserApi.requestPasswordReset(user.value.email, tenantId);
        message.success('Correo de restablecimiento enviado');
    } catch (error) {
        message.error('Error al enviar correo');
    }
};

const initMfa = async () => {
    mfaLoading.value = true;
    try {
        const data = await UserApi.initiateMfaEnrollment(userId);
        mfaData.value = data;
        mfaStep.value = 1;
        showMfaModal.value = true;
    } catch (error) {
        message.error('Error iniciando enrolamiento MFA');
    } finally {
        mfaLoading.value = false;
    }
};

const completeMfa = async () => {
    if (!mfaCode.value || !mfaData.value) return;
    mfaLoading.value = true;
    try {
        await UserApi.completeMfaEnrollment(userId, 'TOTP', mfaCode.value);
        message.success('MFA Configurado Exitosamente');
        showMfaModal.value = false;
        // Optionally refresh user if MFA status is part of user object
    } catch (error) {
         message.error('Código inválido o error al verificar');
    } finally {
        mfaLoading.value = false;
    }
};

// Assuming User type has some indicator of MFA? Spec doesn't show "mfa_enabled" field in User model specifically, 
// but we have "Remove MFA". I'll add a remove button that is always visible for now, or check typical response.
const removeMfa = async () => {
    try {
        await UserApi.removeMfaFactor(userId, 'TOTP');
        message.success('MFA Eliminado');
    } catch (error) {
        message.error('Error al eliminar MFA');
    }
};

// ABAC
const abacRef = ref(''); // Initialize with existing if available
const updateAbac = async () => {
    try {
        await UserApi.updateAbacRef(userId, abacRef.value);
        message.success('Referencia ABAC actualizada');
    } catch (error) {
        message.error('Error actualizando ABAC');
    }
};

onMounted(() => {
    fetchData();
});
</script>

<template>
  <div v-if="loading && !user">
      <PageSkeleton />
  </div>
  <div class="page-container flex flex-col gap-6" v-else-if="user">
      
      <!-- Header -->
      <div class="flex items-center gap-1">
           <button 
              @click="router.back()" 
              class="group flex items-center gap-1.5 px-2 -ml-2 py-1 rounded-md text-gray-400 hover:text-gray-600 hover:bg-gray-100/50 transition-all duration-200 w-fit"
           >
               <NIcon size="16" class="group-hover:-translate-x-0.5 transition-transform"><ArrowBackOutline /></NIcon>
               <span class="text-xs font-semibold tracking-wide">Volver a Lista</span>
           </button>
      </div>

      <div class="flex items-center justify-between">
          <div class="flex items-center gap-4">
               <div class="w-16 h-16 rounded-full bg-primary/10 text-primary flex items-center justify-center font-bold text-2xl">
                   {{ user.first_name?.[0] || '' }}{{ user.last_name?.[0] || '' }}
               </div>
               <div>
                   <h1 class="text-2xl font-bold text-gray-800">{{ user.first_name || 'Sin Nombre' }} {{ user.last_name || '' }}</h1>
                   <p class="text-gray-500 text-sm flex items-center gap-2">
                       {{ user.email }}
                       <NTag size="small" :type="user.is_enabled ? 'success' : 'error'" class="ml-2">
                           {{ user.is_enabled ? 'Activo' : 'Inactivo' }}
                       </NTag>
                   </p>
               </div>
          </div>
          <div class="flex gap-2">
               <!-- Status Switch -->
               <div class="flex items-center gap-2 bg-white px-3 py-2 rounded-xl border border-gray-100">
                   <span class="text-xs font-bold text-gray-500">Acceso</span>
                   <NSwitch 
                      :value="user.is_enabled" 
                      @update:value="handleStatusChange" 
                      size="medium"
                   />
               </div>
          </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          
          <!-- Column 1: Main Info -->
          <div class="lg:col-span-2 space-y-6">
              <NeuCard title="Información General" class="bg-white">
                  <div class="grid grid-cols-2 gap-4 text-sm">
                      <div class="flex flex-col gap-1">
                          <span class="text-gray-400 font-semibold text-xs uppercase">Nombre</span>
                          <span class="text-gray-700 font-medium">{{ user.first_name }}</span>
                      </div>
                      <div class="flex flex-col gap-1">
                          <span class="text-gray-400 font-semibold text-xs uppercase">Apellido</span>
                          <span class="text-gray-700 font-medium">{{ user.last_name }}</span>
                      </div>
                      <div class="flex flex-col gap-1">
                          <span class="text-gray-400 font-semibold text-xs uppercase">Email</span>
                          <span class="text-gray-700 font-medium">{{ user.email }}</span>
                      </div>
                      <div class="flex flex-col gap-1">
                          <span class="text-gray-400 font-semibold text-xs uppercase">ID</span>
                          <span class="text-gray-700 font-mono text-xs">{{ user.id }}</span>
                      </div>
                  </div>
              </NeuCard>

              <NeuCard title="Control de Acceso (ABAC)" class="bg-white">
                   <div class="flex flex-col gap-3">
                       <label class="text-sm text-gray-600">Referencia Externa</label>
                       <div class="flex gap-3">
                           <NInput v-model:value="abacRef" placeholder="Ej: HR-DEPT-001" />
                           <NButton type="primary" secondary @click="updateAbac">Actualizar</NButton>
                       </div>
                       <p class="text-xs text-gray-400">Esta referencia se utiliza para evaluar políticas de acceso basadas en atributos.</p>
                   </div>
              </NeuCard>
          </div>

          <!-- Column 2: Security & Actions -->
          <div class="space-y-6">
              <NeuCard title="Seguridad" class="bg-white" icon="ShieldCheckmarkOutline">
                  <div class="flex flex-col gap-4">
                      <!-- Password Reset -->
                      <div class="p-4 rounded-xl bg-orange-50 border border-orange-100 flex flex-col gap-3">
                          <div class="flex items-center gap-2 text-orange-700 font-bold text-sm">
                              <NIcon><KeyOutline /></NIcon> Contraseña
                          </div>
                          <p class="text-xs text-orange-800/80">Envía un correo al usuario con un enlace para establecer una nueva contraseña.</p>
                          <NButton size="small" type="warning" @click="handlePasswordReset">
                              Restablecer Contraseña
                          </NButton>
                      </div>

                      <!-- MFA -->
                      <div class="p-4 rounded-xl bg-blue-50 border border-blue-100 flex flex-col gap-3">
                          <div class="flex items-center gap-2 text-blue-700 font-bold text-sm">
                              <NIcon><LockClosedOutline /></NIcon> Autenticación (MFA)
                          </div>
                          <p class="text-xs text-blue-800/80">Configura o gestiona el segundo factor de autenticación.</p>
                          <div class="flex flex-col gap-2">
                              <NButton size="small" type="info" @click="initMfa">
                                  Configurar MFA
                              </NButton>
                              <NButton size="small" type="error" ghost @click="removeMfa">
                                  <template #icon><NIcon><TrashOutline /></NIcon></template>
                                  Eliminar Factor
                              </NButton>
                          </div>
                      </div>
                  </div>
              </NeuCard>
          </div>

      </div>

      <!-- MFA Modal -->
      <NModal v-model:show="showMfaModal" transform-origin="center">
          <div class="bg-white p-6 rounded-2xl w-[400px] shadow-2xl">
              <div class="flex justify-between items-center mb-6">
                  <h3 class="text-lg font-bold text-gray-800">Configurar MFA</h3>
                  <button @click="showMfaModal = false" class="text-gray-400 hover:text-gray-600"><NIcon size="24"><TrashOutline class="rotate-45" /></NIcon></button> <!-- Using Trash icon rotated as X for simplicity or change icon -->
              </div>
              
              <NSteps :current="mfaStep" size="small" class="mb-6">
                  <NStep title="Escanear" />
                  <NStep title="Verificar" />
              </NSteps>

              <div v-if="mfaStep === 1 && mfaData" class="flex flex-col items-center gap-6 animate-in fade-in">
                  <div class="bg-white p-2 rounded-xl border-2 border-primary/20">
                      <NQrCode :value="mfaData.otp_provisioning_uri" :size="200" />
                  </div>
                  <div class="text-center space-y-2">
                      <p class="text-sm text-gray-600 font-medium">Escanea este código con tu aplicación autenticadora (Google Auth, Authy, etc).</p>
                      <div class="text-xs bg-gray-100 p-2 rounded font-mono break-all text-gray-500">
                          {{ mfaData.secret_key }}
                      </div>
                  </div>
                  <NButton type="primary" @click="mfaStep = 2" class="w-full">Siguiente</NButton>
              </div>

              <div v-if="mfaStep === 2" class="flex flex-col gap-6 animate-in fade-in">
                  <p class="text-sm text-gray-600">Ingresa el código de 6 dígitos que muestra tu aplicación.</p>
                  <NInput 
                      v-model:value="mfaCode" 
                      placeholder="000000" 
                      class="text-center text-2xl tracking-widest font-mono"
                      maxlength="6"
                  />
                  <div class="flex gap-3">
                      <NButton @click="mfaStep = 1" ghost>Atrás</NButton>
                      <NButton type="primary" @click="completeMfa" :loading="mfaLoading" :disabled="mfaCode.length !== 6" class="flex-1">Confirmar</NButton>
                  </div>
              </div>

              <div v-if="mfaLoading && !mfaData" class="py-12 flex justify-center">
                  <NSkeleton height="200px" width="200px" />
              </div>
          </div>
      </NModal>

  </div>
</template>
