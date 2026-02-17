import type { AppModule } from '@/router/modules';
import { GridOutline as DashboardIcon } from '@vicons/ionicons5';

export const DashboardModule: AppModule = {
    id: 'dashboard',
    routes: [
        {
            path: '/dashboard',
            name: 'Dashboard',
            component: () => import('@/views/DashboardView.vue'),
            meta: { requiresAuth: true },
        }
    ],
    menuItems: [
        {
            key: 'dashboard',
            label: 'Dashboard',
            route: '/dashboard',
            icon: DashboardIcon,
            order: 2
        }
    ]
};
