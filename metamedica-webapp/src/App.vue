<script setup lang="ts">
import { watch, onMounted, defineAsyncComponent, ref } from 'vue';
import { RouterView } from 'vue-router';
import { useAuthStore } from '@/stores/auth';
import { useNotificationController } from '@/composables/useNotificationController';
import { useInactivityWorker } from '@/composables/useInactivityWorker'; // Refreshed import
import { useServiceWorker } from '@/composables/useServiceWorker';
import { 
    NConfigProvider, 
    NNotificationProvider, 
    NMessageProvider,
    NDialogProvider,
    NGlobalStyle,
    NLayout,
    NLayoutSider,
    NLayoutHeader,
    NLayoutContent,
    NDrawer,
    NDrawerContent,

    type GlobalThemeOverrides
} from 'naive-ui';
import NotificationObserver from '@/components/notifications/NotificationObserver.vue';
import SidebarMenu from '@/components/layout/SidebarMenu.vue';
import UserDropdown from '@/components/layout/UserDropdown.vue';
import MobileNavbar from '@/components/layout/MobileNavbar.vue';

const NotificationCenter = defineAsyncComponent(() => 
  import('@/components/notifications/NotificationCenter.vue')
);

// Stores & Composables
const authStore = useAuthStore();
const { start: startInactivityTimer, stop: stopInactivityTimer } = useInactivityWorker();
const notificationController = useNotificationController();
const { register: registerServiceWorker } = useServiceWorker();


import { useRoute, useRouter } from 'vue-router';

// Watchers
const router = useRouter();
const route = useRoute();

watch(() => authStore.isLoggedIn, (isLoggedIn) => {
  if (isLoggedIn && authStore.accessToken && authStore.user) {
    startInactivityTimer();
    notificationController.initialize(authStore.user.id, authStore.accessToken);
  } else {
    stopInactivityTimer();
    notificationController.cleanup();
    
    if (route.meta.requiresAuth) {
        router.push('/');
    }
  }
}, { immediate: true });

onMounted(() => {
  registerServiceWorker();

  if (authStore.isLoggedIn && authStore.accessToken && authStore.user) {
     notificationController.initialize(authStore.user.id, authStore.accessToken);
  }
});

// Layout State
const collapsed = ref(true);
const showMobileMenu = ref(false);

const themeOverrides: GlobalThemeOverrides = {
  common: {
    primaryColor: '#2080f0',
    primaryColorHover: '#4098fc',
    primaryColorPressed: '#1060c9',
    primaryColorSuppl: '#4098fc',
  },
};

</script>

<template>
  <NConfigProvider :theme-overrides="themeOverrides">
    <NGlobalStyle />
    <NMessageProvider>
      <NDialogProvider>
        <NNotificationProvider>
          <!-- ... content ... -->
          <NotificationObserver />
          
          <!-- Authenticated Layout -->
          <div v-if="authStore.isLoggedIn" class="h-screen flex flex-col lg:flex-row overflow-hidden bg-gray-50">
              
              <!-- Mobile Header -->
              <MobileNavbar 
                  @toggle-menu="showMobileMenu = true" 
                  class="flex-none"
              />

              <!-- Desktop Sidebar -->
              <NLayout has-sider class="h-full flex-1">
                  <NLayoutSider
                    bordered
                    collapse-mode="width"
                    :collapsed-width="64"
                    :width="240"
                    :collapsed="collapsed"
                    show-trigger
                    breakpoint="lg"
                    @collapse="collapsed = true"
                    @expand="collapsed = false"
                    content-class="flex flex-col h-full"
                    class="!hidden lg:!block h-full"
                  >
                     <SidebarMenu :collapsed="collapsed" />
                  </NLayoutSider>

                  <NLayout class="h-full flex flex-col bg-gray-50">
                      <!-- Desktop Header -->
                      <NLayoutHeader bordered class="h-16 px-6 !hidden lg:!flex items-center justify-end bg-white flex-none">
                          <div class="flex items-center gap-4">
                              <NotificationCenter />
                              <UserDropdown />
                          </div>
                      </NLayoutHeader>
                      
                      <!-- Content Area -->
                      <NLayoutContent 
                        class="flex-1 flex flex-col relative"
                        content-style="background-color: #f9fafb; min-height: 100%;"
                        :native-scrollbar="true"
                        style="overflow-y: auto;"
                      >
                         <RouterView v-slot="{ Component }">
                            <Transition name="fade-slide" mode="out-in">
                              <div class="min-h-full p-4 md:p-6 pb-20 md:pb-6">
                                <component :is="Component" />
                              </div>
                            
                            </Transition>
                         </RouterView>
                      </NLayoutContent>
                  </NLayout>
              </NLayout>

              <!-- Mobile Drawer Navigation -->
              <NDrawer v-model:show="showMobileMenu" placement="left" :width="280">
                  <NDrawerContent body-content-style="padding: 0;">
                      <SidebarMenu :collapsed="false" @update:collapsed="showMobileMenu = false" />
                  </NDrawerContent>
              </NDrawer>
          </div>

          <!-- Unauthenticated Layout (Centered Login/Landing) -->
          <NLayout v-else class="h-screen">
              <NLayoutContent>
                 <RouterView />
              </NLayoutContent>
          </NLayout>

        </NNotificationProvider>
      </NDialogProvider>
    </NMessageProvider>
  </NConfigProvider>
</template>

<style>
/* Global Smooth Scroll */
html {
  scroll-behavior: smooth;
}
</style>

<style scoped>
/* Page Transition Styles - GPU Accelerated */
.fade-slide-enter-active,
.fade-slide-leave-active {
  transition: opacity 0.3s cubic-bezier(0.4, 0, 0.2, 1), transform 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  will-change: transform, opacity;
}

.fade-slide-enter-from {
  opacity: 0;
  transform: translate3d(-10px, 0, 0);
}

.fade-slide-leave-to {
  opacity: 0;
  transform: translate3d(10px, 0, 0);
}
</style>
