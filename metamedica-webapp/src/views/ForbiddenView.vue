<script setup lang="ts">
import { NResult, NButton } from 'naive-ui';
import { useRouter } from 'vue-router';

const router = useRouter();

const goHome = () => {
  router.push('/');
};
</script>

<template>
  <div class="forbidden-container">
    <NResult
      status="403"
      title="403 Forbidden"
      description="No tienes permisos para acceder a esta página."
    >
      <template #footer>
        <NButton @click="goHome">Ir al Inicio</NButton>
      </template>
    </NResult>
  </div>
</template>

<style scoped>
.forbidden-container {
  height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
}
</style>
