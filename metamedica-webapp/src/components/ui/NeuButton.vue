<script setup lang="ts">
defineProps<{
    variant?: 'primary' | 'secondary' | 'danger' | 'ghost'; // 'default' is implicit
    loading?: boolean;
    disabled?: boolean;
    icon?: any;
}>();
</script>

<template>
  <button 
    class="flex items-center justify-center gap-2 transition-all disabled:opacity-50 disabled:cursor-not-allowed transform active:scale-95"
    :class="[
        variant === 'primary' ? 'neu-btn-primary' : 'neu-btn',
        variant === 'danger' ? 'text-red-500' : ''
    ]"
    :disabled="disabled || loading"
  >
      <span v-if="loading" class="animate-spin rounded-full h-4 w-4 border-2 border-current border-t-transparent"></span>
      <slot name="icon" v-if="!loading && icon"></slot>
      <slot v-if="!loading"></slot>
      <span v-else>Loading...</span>
  </button>
</template>
