import type { RouteRecordRaw } from 'vue-router';

// Lazy loading the view
const UserCreateView = () => import('./views/UserCreateView.vue');

const routes: RouteRecordRaw[] = [
  {
    path: '/tenants/:tenantId/users/create',
    name: 'TenantUserCreate',
    component: UserCreateView,
    meta: {
      requiresAuth: true,
      title: 'Crear Usuario'
    }
  },
  {
    path: '/tenants/:tenantId/users/:userId',
    name: 'TenantUserDetail',
    component: () => import('./views/UserDetailView.vue'),
    meta: {
      requiresAuth: true,
      title: 'Detalle de Usuario'
    }
  },
  // Optional: Global create if we want to support it
  {
    path: '/users/create',
    name: 'GlobalUserCreate',
    component: UserCreateView,
    meta: {
      requiresAuth: true,
      title: 'Crear Usuario Global'
    }
  }
];

export default routes;
