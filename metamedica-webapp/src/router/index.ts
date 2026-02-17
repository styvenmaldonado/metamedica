import { createRouter, createWebHistory } from 'vue-router';
import { useAuthStore } from '@/stores/auth';

// --- Module Registry Import ---
import { registerModule, getRegisteredRoutes } from './modules';

// --- Feature Modules Imports ---
import { CoreModule } from '@/modules/core';
import { DashboardModule } from '@/modules/dashboard';
import { NotificationsModule } from '@/modules/notifications';
import { TenantsModule } from '@/modules/tenants';

import ForbiddenView from '@/views/ForbiddenView.vue';

import { UsersModule } from '@/modules/users';

// 1. Register Modules
registerModule(CoreModule);
registerModule(DashboardModule);
registerModule(NotificationsModule);
registerModule(TenantsModule);
registerModule(UsersModule);
// registerModule(ClientsModule); // Removed
// registerModule(RolesModule); // Removed
// registerModule(GroupsModule); // Removed

// 2. Get Dynamic Routes
const routes = [
  ...getRegisteredRoutes(),
  {
    path: '/403',
    name: 'Forbidden',
    component: ForbiddenView,
  }
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

/**
 * Navigation guard to handle authentication.
 * This is the central point for auth logic in the app.
 */
router.beforeEach(async (to, _from, next) => {
  const authStore = useAuthStore();
  const requiresAuth = to.matched.some(record => record.meta.requiresAuth);

  // 1. Optimistic Check (Stale-While-Revalidate)
  // If we have a user in memory/cache, verify in background but let specific nav proceed.
  if (authStore.isLoggedIn) {
    if (!authStore.sessionVerified) {
      // Trigger background verification
      authStore.verifySession().catch(() => {
        // If this fails, the global watcher in App.vue (or logic below) should handle logout.
        // But since we already called next(), the user might see a glimpse of the page.
        // This is acceptable for "Instant Load" UX.
      });
    }

    // Allow entry immediately
    // RBAC Check (Optimistic but Safe)
    if (to.meta.roles) {
      const requiredRoles = to.meta.roles as string[];

      // If roles are missing in cache, we MUST wait for verification/introspection
      if (!authStore.user?.roles) {
        try {
          // Force introspection specifically because general verify might skip if sessionVerified=true
          await authStore.introspectToken();
        } catch (e) {
          // If verify fails, likely generic 401 handler will catch it, or user is null.
        }
      }

      // Now check again after potential update
      if (!authStore.checkRole(requiredRoles)) {
        // 403 Forbidden - Redirect to Forbidden Page
        console.warn(`Access Denied to ${to.path}. Required: ${requiredRoles}, Has: ${authStore.user?.roles}`);
        next('/403');
        return;
      }
    }

    next();
    return;
  }

  // 2. Cold Start (No Cache)
  // We must wait for network to know if we are logged in.
  if (!authStore.sessionVerified) {
    await authStore.verifySession();
  }

  // 3. Final Gate
  if (requiresAuth && !authStore.isLoggedIn) {
    // If authentication is required and the user is not logged in,
    // initiate the login flow.
    authStore.login();
    // We don't call next() because login() will trigger a page redirect.
  } else {
    // Otherwise, allow navigation.
    next();
  }
});

export default router;
