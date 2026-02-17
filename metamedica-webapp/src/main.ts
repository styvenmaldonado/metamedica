import { createApp } from 'vue';
import { createPinia } from 'pinia';
import App from './App.vue';
import router from './router/index';
import { useAuthStore } from './stores/auth';
// @ts-ignore
import VueVirtualScroller from 'vue-virtual-scroller';
import 'vue-virtual-scroller/dist/vue-virtual-scroller.css';
import './assets/main.css';

const app = createApp(App);
const pinia = createPinia();

app.use(pinia);
app.use(VueVirtualScroller);

// Perform the synchronous, optimistic load from cache before the router starts.
const authStore = useAuthStore();
authStore.optimisticLoadFromCache();

app.use(router);

app.mount('#app');
