import type { AppModule } from '@/router/modules';


export const CoreModule: AppModule = {
    id: 'core',
    routes: [
        {
            path: '/',
            name: 'Home',
            component: () => import('@/views/HomeView.vue'),
        },
        {
            path: '/callback',
            name: 'Callback',
            component: () => import('@/views/CallbackView.vue'),
        }
    ],
    menuItems: []
};
