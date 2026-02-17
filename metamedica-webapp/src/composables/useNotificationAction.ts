import { useRouter } from 'vue-router';
import { useNotificationStore } from '@/stores/notifications';
import { type Notification } from '@/services/notificationsApi';

export const useNotificationAction = () => {
    const router = useRouter();
    const store = useNotificationStore();

    const handleNotificationClick = async (notification: Notification) => {
        // 1. Mark as read if needed
        if (notification.status === 'UNREAD') {
            await store.markAsRead(notification.id);
        }

        // 2. Handle Deep Linking
        if (notification.content.link) {
            if (notification.content.link.startsWith('/')) {
                router.push(notification.content.link);
            } else {
                window.open(notification.content.link, '_blank');
            }
        } else if (notification.content.resource_type === 'APPOINTMENT' && notification.content.resource_id) {
            // Default resource mapping overrides
            router.push(`/appointments/${notification.content.resource_id}`);
        } else if (notification.content.resource_type === 'INVOICE' && notification.content.resource_id) {
            router.push(`/invoices/${notification.content.resource_id}`);
        }
    };

    const handleActionClick = async (action: any, notificationId: string) => {
        console.log('Action clicked:', action);
        // Implement action logic (GET/POST) here if needed
        // For now, assume action implies read
        await store.markAsRead(notificationId);
    };

    return {
        handleNotificationClick,
        handleActionClick
    };
};
