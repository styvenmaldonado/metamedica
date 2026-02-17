import { defineStore } from 'pinia';
import { ref, watch } from 'vue';
import { notificationsApi, type Notification } from '../services/notificationsApi';

export const useNotificationStore = defineStore('notifications', () => {
    const items = ref<Notification[]>([]);
    const unreadCount = ref(0);
    const userId = ref<string | undefined>(undefined);
    const isConnected = ref(false);
    const nextToken = ref<string | undefined>(undefined);
    const loading = ref(false); // For pagination loading state

    // Reconciliation State
    const isHydrating = ref(false);

    // Persistence Logic
    const loadFromStorage = () => {
        try {
            const stored = localStorage.getItem('metamedica_notifications');
            if (stored) {
                const data = JSON.parse(stored);
                items.value = data.items || [];
                unreadCount.value = data.unreadCount || 0;
                userId.value = data.userId;
            }
        } catch (e) {
            console.warn('Failed to load notifications from storage', e);
        }
    };

    const saveToStorage = () => {
        try {
            localStorage.setItem('metamedica_notifications', JSON.stringify({
                items: items.value.slice(0, 50), // Persist only top 50
                unreadCount: unreadCount.value,
                userId: userId.value
            }));
        } catch (e) {
            console.warn('Failed to save notifications to storage', e);
        }
    };

    // Watch for changes to persist
    watch([items, unreadCount, userId], () => {
        saveToStorage();
    }, { deep: true });

    // Atomic State Mutators (used by Controller)
    const setUserId = (id: string) => {
        userId.value = id;
    };

    const setConnected = (connected: boolean) => {
        isConnected.value = connected;
    };

    const handleReadEvent = (id: string) => {
        const item = items.value.find(n => n.id === id);
        if (item && item.status === 'UNREAD') {
            item.status = 'READ';
            unreadCount.value = Math.max(0, unreadCount.value - 1);
        }
    };

    const handleArchiveEvent = (id: string) => {
        const index = items.value.findIndex(n => n.id === id);
        if (index !== -1) {
            const item = items.value[index];
            if (item && item.status === 'UNREAD') {
                unreadCount.value = Math.max(0, unreadCount.value - 1);
            }
            items.value.splice(index, 1);
        }
    };

    const handleAllReadEvent = () => {
        items.value.forEach(n => n.status = 'READ');
        unreadCount.value = 0;
    };

    const addNotification = (newNotification: Notification): boolean => {
        // Avoid duplicate if it was already fetched during hydration
        if (items.value.some(n => n.id === newNotification.id)) {
            return false;
        }

        unreadCount.value++;
        items.value.unshift(newNotification);
        return true;
    };

    // API Actions
    const fetchNotifications = async (reset = false) => {
        if (!userId.value) return;
        if (loading.value) return;
        loading.value = true;

        if (reset) {
            nextToken.value = undefined;
        }

        if (!reset && !nextToken.value) {
            return;
        }

        try {
            // Updated call: no userId param
            const response = await notificationsApi.list(10, nextToken.value);

            if (reset) {
                items.value = response.items;
            } else {
                items.value.push(...response.items);
            }

            nextToken.value = response.nextToken;
        } catch (error) {
            console.error('Failed to fetch notifications:', error);
        } finally {
            loading.value = false;
        }
    };

    const fetchUnreadCount = async () => {
        if (!userId.value) return;
        try {
            const count = await notificationsApi.countUnread();
            unreadCount.value = count;
        } catch (error) {
            console.error('Failed to fetch unread count:', error);
        }
    };

    // Hydration & Sync
    let syncTimeout: ReturnType<typeof setTimeout> | null = null;
    const debouncedSync = () => {
        if (syncTimeout) clearTimeout(syncTimeout);
        syncTimeout = setTimeout(() => {
            console.log('Syncing unread count with server...');
            fetchUnreadCount();
        }, 500); // Optimized from 2000ms to 500ms
    };

    const triggerUnreadSync = () => {
        debouncedSync();
    };

    const hydrate = async (_background = true) => {
        if (!userId.value) return;
        isHydrating.value = true;
        console.log('Hydrating notifications...');
        try {
            await Promise.all([
                fetchNotifications(true),
                fetchUnreadCount()
            ]);
        } finally {
            isHydrating.value = false;
        }
        console.log('Hydration complete');
    };

    // User Actions
    const markAsRead = async (id: string, locallyOnly = false) => {
        const notification = items.value.find(n => n.id === id);
        if (notification && notification.status === 'UNREAD') {
            notification.status = 'READ';
            unreadCount.value = Math.max(0, unreadCount.value - 1);

            if (!locallyOnly && userId.value) {
                try {
                    await notificationsApi.markAsRead(id);
                } catch (error) {
                    console.error('Failed to mark as read:', error);
                }
            }
        }
    };

    const markAllAsRead = async () => {
        if (!userId.value) return;
        if (unreadCount.value === 0) return;

        const previousUnread = unreadCount.value;

        // Optimistic update
        items.value.forEach(n => n.status = 'READ');
        unreadCount.value = 0;

        try {
            await notificationsApi.markAllAsRead();
        } catch (error) {
            console.error('Failed to mark all as read:', error);
            unreadCount.value = previousUnread; // Revert
        }
    };

    const archive = async (id: string) => {
        const index = items.value.findIndex(n => n.id === id);
        if (index !== -1) {
            const item = items.value[index];
            if (!item) return;

            const wasUnread = item.status === 'UNREAD';

            // Optimistic removal
            items.value.splice(index, 1);
            if (wasUnread) {
                unreadCount.value = Math.max(0, unreadCount.value - 1);
            }

            if (userId.value) {
                try {
                    await notificationsApi.archive(id);
                } catch (error) {
                    console.error('Failed to archive:', error);
                }
            }
        }
    };

    return {
        items,
        unreadCount,
        isConnected,
        nextToken,
        loading,
        userId,
        // Methods
        loadFromStorage,
        hydrate,
        setUserId,
        setConnected,
        handleReadEvent,
        handleArchiveEvent,
        handleAllReadEvent,
        addNotification,
        triggerUnreadSync,
        fetchNotifications,
        fetchUnreadCount,
        markAsRead,
        markAllAsRead,
        archive
    };
});
