import type { AppModule } from '@/router/modules';
import router from './router';

export const UsersModule: AppModule = {
  id: 'users',
  routes: router,
  menuItems: []
};
