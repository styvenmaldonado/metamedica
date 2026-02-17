<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
    modelValue: string | number | null;
    label?: string;
    placeholder?: string;
    type?: string;
    disabled?: boolean;
    error?: string;
}>();

const emit = defineEmits(['update:modelValue']);

const value = computed({
    get: () => props.modelValue,
    set: (val) => emit('update:modelValue', val)
});
</script>

<template>
  <div class="flex flex-col gap-2">
      <label v-if="label" class="text-sm font-semibold text-gray-600 ml-1">{{ label }}</label>
      <input 
        v-model="value"
        :type="type || 'text'"
        :placeholder="placeholder"
        :disabled="disabled"
        class="neu-input w-full disabled:opacity-50 disabled:cursor-not-allowed"
        :class="{ 'ring-2 ring-red-400': !!error }"
      />
      <span v-if="error" class="text-xs text-red-500 ml-1">{{ error }}</span>
  </div>
</template>
