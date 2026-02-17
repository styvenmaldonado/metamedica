import { ref } from 'vue';
import { useNotificationStore } from '@/stores/notifications';
import { notificationSocket } from '@/services/NotificationSocket';
import { audioService } from '@/services/AudioService';
import type { Notification } from '@/services/notificationsApi';

export function useNotificationController() {
    const store = useNotificationStore();
    const isInitialized = ref(false);

    const handleSocketMessage = async (data: any) => {
        console.log('Controller processing event:', data);

        try {
            const eventType = data.event || 'NOTIFICATION_RECEIVED';

            // 1. Handle Status Changes (Read/Archived)
            if (eventType === 'NOTIFICATION_READ') {
                const id = data.payload?.id || data.id;
                store.handleReadEvent(id);
                return;
            }

            if (eventType === 'NOTIFICATION_ARCHIVED') {
                const id = data.payload?.id || data.id;
                store.handleArchiveEvent(id);
                return;
            }

            if (eventType === 'ALL_READ') {
                store.handleAllReadEvent();
                return;
            }

            // 2. Handle New Notification
            // Ensure data is treated as the payload structure
            const rawPayload = (data.payload || data) as any;

            // Strict Validation: CONTENT IS MANDATORY
            // Checks both the top-level object and the nested content object
            if (!rawPayload || !rawPayload.content) {
                console.warn('Controller: Ignored malformed message (missing content)', data);
                return;
            }

            // Map WebSocketPayload (snake_case) to entity Notification (camelCase)
            // Robust fallback to Defaults if optional fields are missing
            const newNotification: Notification = {
                id: rawPayload.notification_id || rawPayload.id || Date.now().toString(),
                type: rawPayload.type || 'SYSTEM',
                status: 'UNREAD',
                priority: (rawPayload.priority as 1 | 2 | 3) || 1,
                timestamp: new Date().toISOString(), // Payload doesn't provide it, generate local
                content: {
                    title: rawPayload.content.title || 'New Notification',
                    body: rawPayload.content.body || '',
                    link: rawPayload.content.link,

                    // Map top-level resource info to content for UI consumption
                    resource_id: rawPayload.resource_id || rawPayload.content.resource_id,
                    resource_type: rawPayload.resource_type || rawPayload.content.resource_type
                },
                metadata: {
                    ...(rawPayload.metadata || {}),
                    group_id: rawPayload.group_id, // Preserve group_id in metadata
                    channels: rawPayload.channels ? JSON.stringify(rawPayload.channels) : undefined
                },
                actions: rawPayload.actions
            };

            const added = store.addNotification(newNotification);

            if (added) {
                // Play Sound
                audioService.playNotification();

                // Debounced Sync (Refetch count)
                store.triggerUnreadSync();
            }

        } catch (e) {
            console.error('Controller: Error processing message', e);
        }
    };

    // Unsubscribe functions
    let unsubscribeMessage: (() => void) | null = null;
    let unsubscribeStatus: (() => void) | null = null;
    let unsubscribeFocus: (() => void) | null = null;

    const initialize = (userId: string, token: string) => {
        if (isInitialized.value) return;

        // 1. Setup Store User
        store.setUserId(userId);

        // 2. Load Local Data
        store.loadFromStorage();

        // 3. Connect Socket (Capture unsubscribe)
        unsubscribeStatus = notificationSocket.onStatusChange((connected) => {
            store.setConnected(connected);
            if (connected) {
                store.hydrate();
            }
        });

        unsubscribeMessage = notificationSocket.onMessage(handleSocketMessage);

        notificationSocket.connect(token);

        // 4. Initial Hydration
        store.hydrate();

        // 5. Window Focus Revalidation
        // Check if handler already exists (though closure capturing makes this tricky, cleanup is safer)
        const handleFocusValidaton = () => store.hydrate(true);
        window.addEventListener('focus', handleFocusValidaton);

        // Save cleanup reference
        unsubscribeFocus = () => window.removeEventListener('focus', handleFocusValidaton);

        isInitialized.value = true;
    };

    const cleanup = () => {
        // Unsubscribe listeners
        if (unsubscribeMessage) unsubscribeMessage();
        if (unsubscribeStatus) unsubscribeStatus();
        if (unsubscribeFocus) unsubscribeFocus();

        notificationSocket.disconnect();
        isInitialized.value = false;
    };

    return {
        initialize,
        cleanup
    };
}
