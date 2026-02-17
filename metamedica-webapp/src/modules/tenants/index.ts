import type { AppModule } from '@/router/modules';
import TenantListView from './views/TenantListView.vue';
import TenantCreateView from './views/TenantCreateView.vue';
import TenantDetailView from './views/TenantDetailView.vue';
import { BusinessOutline as TenantIcon } from '@vicons/ionicons5';

export const TenantsModule: AppModule = {
    id: 'tenants',
    routes: [
        {
            path: '/tenants',
            name: 'TenantList',
            component: TenantListView,
            meta: { requiresAuth: true, roles: ['tenant:read'] }, // Add admin role check later
        },
        {
            path: '/tenants/create',
            name: 'TenantCreate',
            component: TenantCreateView,
            meta: { requiresAuth: true, roles: ['tenant:create'] },
        },
        {
            path: '/tenants/:id',
            component: TenantDetailView,
            meta: { requiresAuth: true, roles: ['tenant:read'] },
            children: [
                {
                    path: '',
                    redirect: to => ({ name: 'TenantGeneral', params: { id: to.params.id } })
                },
                {
                    path: 'general',
                    name: 'TenantGeneral',
                    component: () => import('./views/tabs/TenantGeneralTab.vue'),
                    meta: { title: 'General' }
                },
                {
                    path: 'users',
                    name: 'TenantUsers',
                    component: () => import('./views/tabs/TenantUsersTab.vue'),
                    meta: { title: 'Usuarios' }
                },
                {
                    path: 'roles',
                    name: 'TenantRoles',
                    component: () => import('./views/tabs/TenantRolesTab.vue'),
                    meta: { title: 'Roles' }
                },
                {
                    path: 'groups',
                    name: 'TenantGroups',
                    component: () => import('./views/tabs/TenantGroupsTab.vue'),
                    meta: { title: 'Grupos' }
                },
                {
                    path: 'clients',
                    name: 'TenantClients',
                    component: () => import('./views/tabs/TenantClientsTab.vue'),
                    meta: { title: 'Clientes' }
                }
            ]
        }
    ],
    menuItems: [
        {
            key: 'tenants',
            label: 'Tenants',
            route: '/tenants',
            icon: TenantIcon,
            order: 20, // Below Dashboard
            roles: ['tenant:read']
        }
    ]
};
