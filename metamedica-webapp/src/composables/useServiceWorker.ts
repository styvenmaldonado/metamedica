import { ref } from 'vue';
import { notificationsApi } from '@/services/notificationsApi';

export function useServiceWorker() {
    const isSupported = 'serviceWorker' in navigator && 'PushManager' in window;
    const isSubscribed = ref(false);
    const permissionStatus = ref<NotificationPermission>(
        typeof Notification !== 'undefined' ? Notification.permission : 'default'
    );
    const vapidKey = import.meta.env.VITE_VAPID_PUBLIC_KEY;

    const urlBase64ToUint8Array = (base64String: string) => {
        const padding = '='.repeat((4 - base64String.length % 4) % 4);
        const base64 = (base64String + padding)
            .replace(/-/g, '+')
            .replace(/_/g, '/');
        const rawData = window.atob(base64);
        const outputArray = new Uint8Array(rawData.length);
        for (let i = 0; i < rawData.length; ++i) {
            outputArray[i] = rawData.charCodeAt(i);
        }
        return outputArray;
    };

    const register = async () => {
        if (!isSupported) {
            console.log('Service Worker or Push not supported');
            return;
        }

        try {
            const registration = await navigator.serviceWorker.register('/sw.js');
            console.log('Service Worker Registered:', registration);

            // Check existing subscription
            const subscription = await registration.pushManager.getSubscription();
            if (subscription) {
                isSubscribed.value = true;
            }
        } catch (error) {
            console.error('Service Worker Registration Failed:', error);
        }
    };

    const subscribeToPush = async () => {
        if (!isSupported) return;
        if (!vapidKey || vapidKey.includes('REPLACE')) {
            console.warn('VAPID Key not configured');
            return;
        }

        try {
            const registration = await navigator.serviceWorker.ready;

            // Request Permission first
            const permission = await Notification.requestPermission();
            permissionStatus.value = permission;

            if (permission !== 'granted') {
                console.warn('Notification permission denied');
                return;
            }

            const subscription = await registration.pushManager.subscribe({
                userVisibleOnly: true,
                applicationServerKey: urlBase64ToUint8Array(vapidKey)
            });

            console.log('Push Subscription:', subscription);

            // Send to Backend
            await notificationsApi.subscribeToPush(subscription);
            isSubscribed.value = true;

        } catch (error) {
            console.error('Failed to subscribe to push:', error);
        }
    };

    return {
        isSupported,
        isSubscribed,
        permissionStatus,
        register,
        subscribeToPush
    };
}
