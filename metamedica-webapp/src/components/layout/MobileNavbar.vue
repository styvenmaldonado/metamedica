<script setup lang="ts">
import { defineAsyncComponent } from 'vue';
import { NIcon } from 'naive-ui';
import { MenuOutline, Medkit } from '@vicons/ionicons5';
import UserDropdown from '@/components/layout/UserDropdown.vue';

const NotificationCenter = defineAsyncComponent(() => 
  import('@/components/notifications/NotificationCenter.vue')
);

// Emits for Drawer toggle
const emit = defineEmits(['toggle-menu']);

</script>

<template>
  <div class="h-16 flex items-center justify-between px-4 bg-white border-b border-gray-100 lg:hidden sticky top-0 z-40 shadow-sm">
      <!-- Left: Hamburger + Logo -->
      <div class="flex items-center gap-3">
          <button 
              @click="$emit('toggle-menu')" 
              class="p-2 -ml-2 rounded-lg text-gray-500 hover:bg-gray-100 active:bg-gray-200 transition-colors"
          >
              <NIcon size="24"><MenuOutline /></NIcon>
          </button>
          
          <div class="flex items-center gap-2 text-primary">
              <NIcon size="24"><Medkit /></NIcon>
              <span class="font-bold text-lg text-blue-600">Metamedica</span>
          </div>
      </div>

      <!-- Right: Actions -->
      <div class="flex items-center gap-3">
          <NotificationCenter />
          <UserDropdown />
      </div>
  </div>
</template>
