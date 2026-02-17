import type { AppModule } from '@/router/modules';

export const NotificationsModule: AppModule = {
    id: 'notifications',
    routes: [
        {
            path: '/settings/notifications',
            name: 'NotificationSettings',
            component: () => import('@/views/NotificationSettingsView.vue'),
            meta: { requiresAuth: true },
        }
    ],
    menuItems: []
};
