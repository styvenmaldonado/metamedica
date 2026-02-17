<script setup lang="ts">
import { h, computed } from 'vue';
import { NMenu, NIcon } from 'naive-ui';
import { RouterLink, useRoute } from 'vue-router';
import { 
  Medkit
} from '@vicons/ionicons5';
import { useAuthStore } from '@/stores/auth';
import { getRegisteredMenuItems, type ModuleMenuItem } from '@/router/modules';

const props = defineProps<{
    collapsed: boolean;
}>();

const emit = defineEmits(['update:collapsed', 'logout']);
const route = useRoute();
const authStore = useAuthStore();

function renderIcon(icon: any) {
  return () => h(NIcon, null, { default: () => h(icon) });
}

// Transform Registry Items to Naive UI Menu Options
const transformMenuItem = (item: ModuleMenuItem): any => {
    return {
        label: () => item.route 
            ? h(RouterLink, { to: item.route }, { default: () => item.label })
            : item.label,
        key: item.key,
        // If icon is provided, render it. 
        icon: item.icon ? renderIcon(item.icon) : undefined,
    };
};

const menuOptions = computed(() => {
    const allItems = getRegisteredMenuItems();
    
    // Filter items based on roles (if defined)
    const allowedItems = allItems.filter(item => {
        if (!item.roles || item.roles.length === 0) return true; // Public item
        return authStore.checkRole(item.roles);
    });

    const featureItems = allowedItems.map(transformMenuItem);
    
    // Static Items (Profile/Logout) or Dividers can still be added here 
    // OR they can be their own "AuthModule" if we want 100% purity.
    // For now, appending them manually is a good hybrid.
    
    return [
        ...featureItems,
        // Profile and Logout moved to Top Navbar Dropdown
    ];
});

const activeKey = computed(() => {
    if (route.path === '/') return 'home';
    if (route.path.startsWith('/dashboard')) return 'dashboard';
    if (route.path.startsWith('/clients')) return 'clients';
    if (route.path.startsWith('/settings')) return 'notifications-settings';
    return null;
});

const handleUpdateValue = (key: string) => {
    if (key === 'logout') {
        authStore.logout();
    }
};

</script>

<template>
  <div class="flex flex-col h-full bg-white border-r border-gray-100">
      <div 
        class="h-16 flex items-center px-5 border-b border-gray-100 transition-all duration-300 overflow-hidden whitespace-nowrap"
        :class="{ 'justify-center px-0': collapsed }"
      >
          <NIcon size="32" class="text-primary mr-2.5 transition-all" :class="{ 'mr-0': collapsed }">
              <Medkit />
          </NIcon>
          <span v-if="!collapsed" class="text-xl font-bold text-blue-600">Metamedica</span>
      </div>

      <div class="flex-1 overflow-y-auto">
          <NMenu
            :collapsed="collapsed"
            :collapsed-width="64"
            :collapsed-icon-size="22"
            :options="menuOptions"
            :value="activeKey"
            @update:value="handleUpdateValue"
          />
      </div>
  </div>
</template>

<style scoped>
/* No custom CSS needed, handled by Tailwind */
</style>
