<template>
  <div class="card">
    <p>Processing login, please wait...</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useAuthStore } from '@/stores/auth';

const route = useRoute();
const router = useRouter();
const authStore = useAuthStore();

onMounted(async () => {
  const code = route.query.code as string;
  const state = route.query.state as string;

  if (!code || !state) {
    console.error('Authentication callback is missing "code" or "state" query parameters.');
    router.push({ name: 'Home' });
    return;
  }

  const success = await authStore.handleAuthCallback(code, state);
  
  if (success) {
    router.push({ name: 'Dashboard' });
  } else {
    // Show error on screen for debugging
    // router.push({ name: 'Home' });
    const errorH1 = document.createElement('h1');
    errorH1.textContent = 'Error en autenticación. Revisa la consola.';
    document.querySelector('.card')?.appendChild(errorH1);
  }
});
</script>

<style scoped>
p {
  text-align: center;
  font-weight: 600;
  padding: 2rem;
}
</style>
