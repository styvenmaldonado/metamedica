<script setup lang="ts">
import { computed } from 'vue';
import { NIcon } from 'naive-ui';
import { 
  CheckmarkCircle, 
  InformationCircleOutline,
  CodeSlashOutline,
  ShieldCheckmarkOutline
} from '@vicons/ionicons5';

const props = defineProps<{
  modelValue?: string;
}>();

const emit = defineEmits(['update:modelValue']);

const value = computed({
  get: () => props.modelValue || '',
  set: (val) => emit('update:modelValue', val)
});

// Presets configuration
const presets = [
  {
    label: 'Básico',
    value: '^(?=.*[A-Za-z])(?=.*\\d)[A-Za-z\\d]{8,}$',
    desc: 'Letras y números, mín. 8 caracteres'
  },
  {
    label: 'Estándar',
    value: '^(?=.*[a-z])(?=.*[A-Z])(?=.*\\d)[a-zA-Z\\d]{8,}$',
    desc: 'Mayúsculas, minúsculas y números'
  },
  {
    label: 'Alto',
    value: '^(?=.*[a-z])(?=.*[A-Z])(?=.*\\d)(?=.*[@$!%*?&])[A-Za-z\\d@$!%*?&]{10,}$',
    desc: 'Incluye caracteres especiales, mín. 10'
  }
];

const applyPreset = (presetValue: string) => {
  value.value = presetValue;
};

// Simple visualizer logic
const rules = computed(() => {
  const val = value.value || '';
  return [
    { label: '8+ Caracteres', active: val.includes('{8,') || val.includes('{10,') },
    { label: 'Números', active: val.includes('(?=.*\\d)') },
    { label: 'Mayúsculas', active: val.includes('(?=.*[A-Z])') },
    { label: 'Especiales', active: val.includes('(?=.*[@$!%*?&])') }
  ];
});

// Check if current value matches a preset to highlight the button
const activePreset = computed(() => {
  return presets.find(p => p.value === value.value)?.label;
});
</script>

<template>
  <div class="flex flex-col gap-3">
    <!-- Presets -->
    <div class="flex gap-2 overflow-x-auto pb-1">
      <button 
        v-for="preset in presets" 
        :key="preset.label"
        @click="applyPreset(preset.value)"
        class="flex flex-col px-3 py-2 rounded-xl border text-left transition-all hover:bg-gray-50/50"
        :class="activePreset === preset.label 
          ? 'bg-primary/5 border-primary text-primary shadow-sm' 
          : 'bg-white border-gray-200 text-gray-600 hover:border-gray-300'"
      >
        <span class="text-xs font-bold flex items-center gap-1">
          {{ preset.label }}
          <NIcon v-if="activePreset === preset.label"><CheckmarkCircle /></NIcon>
        </span>
        <span class="text-[10px] opacity-80 whitespace-nowrap">{{ preset.desc }}</span>
      </button>
    </div>

    <!-- Active Rules Visualizer -->
    <div class="flex items-center gap-2 flex-wrap">
       <span class="text-[10px] font-bold text-gray-400 uppercase tracking-wide">Reglas Detectadas:</span>
       <div 
          v-for="rule in rules" 
          :key="rule.label"
          class="px-2 py-0.5 rounded-full text-[10px] font-medium border transition-colors flex items-center gap-1"
          :class="rule.active 
            ? 'bg-green-50 text-green-700 border-green-200' 
            : 'bg-gray-50 text-gray-400 border-gray-100 opacity-50'"
       >
          <NIcon size="10" v-if="rule.active"><ShieldCheckmarkOutline /></NIcon>
          {{ rule.label }}
       </div>
    </div>

    <!-- Raw Input -->
    <div class="relative group">
        <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-gray-400">
             <NIcon size="14"><CodeSlashOutline /></NIcon>
        </div>
        <div class="flex items-center bg-gray-50 p-1.5 rounded-xl border border-gray-200 focus-within:ring-2 focus-within:ring-primary/20 focus-within:border-primary/50 transition-all duration-200">
             <input 
                v-model="value" 
                type="text"
                class="w-full pl-8 pr-3 py-1.5 bg-transparent outline-none text-gray-600 font-mono text-xs placeholder-gray-400"
                placeholder="Introducir expresión regular personalizada..."
             />
        </div>
        <div class="mt-1 flex gap-1 items-start">
             <NIcon class="text-gray-400 mt-0.5" size="12"><InformationCircleOutline /></NIcon>
             <span class="text-[10px] text-gray-400 leading-tight">
               Puedes editar la expresión regular manualmente si necesitas reglas específicas no cubiertas por los presets.
             </span>
        </div>
    </div>
  </div>
</template>
