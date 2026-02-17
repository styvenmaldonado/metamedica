<script setup lang="ts">
import { computed, onMounted } from 'vue';
import { useNotificationStore } from '@/stores/notifications';
import NotificationItem from '@/components/notifications/NotificationItem.vue';
import { useRouter } from 'vue-router';
import { 
    NPageHeader, 
    NButton, 
    NEmpty, 
    NH2,
    NDivider
} from 'naive-ui';
import { type Notification } from '@/services/notificationsApi';
import { useNotificationAction } from '@/composables/useNotificationAction';

const store = useNotificationStore();
const router = useRouter();
const { handleNotificationClick } = useNotificationAction();

onMounted(() => {
    // Ensure we have some data
    if (store.items.length === 0) {
        store.fetchNotifications(true);
    }
});

const handleBack = () => {
    router.back();
};

const handleReadAll = () => {
    store.markAllAsRead();
};

// --- Flattened Data for Virtual Scroller ---
// Type definition for flat items
type FlatItem = 
  | { type: 'header', id: string, label: string }
  | { type: 'notification', id: string, data: Notification };

const flatItems = computed<FlatItem[]>(() => {
    const today = new Date();
    const yesterday = new Date(today);
    yesterday.setDate(yesterday.getDate() - 1);

    const groups: Record<string, Notification[]> = {
        'Today': [],
        'Yesterday': [],
        'This Week': [],
        'Older': []
    };

    store.items.forEach(notification => {
        const date = new Date(notification.timestamp);
        
        if (isSameDay(date, today)) {
            groups['Today']!.push(notification);
        } else if (isSameDay(date, yesterday)) {
            groups['Yesterday']!.push(notification);
        } else if (isThisWeek(date)) {
            groups['This Week']!.push(notification);
        } else {
            groups['Older']!.push(notification);
        }
    });

    const result: FlatItem[] = [];

    Object.entries(groups).forEach(([label, items]) => {
        if (items.length > 0) {
            // Add Header
            result.push({
                type: 'header',
                id: `header-${label}`,
                label: label
            });
            // Add Items
            items.forEach(item => {
                result.push({
                    type: 'notification',
                    id: item.id,
                    data: item
                });
            });
        }
    });

    return result;
});

const isSameDay = (d1: Date, d2: Date) => {
    return d1.getFullYear() === d2.getFullYear() &&
           d1.getMonth() === d2.getMonth() &&
           d1.getDate() === d2.getDate();
};

const isThisWeek = (date: Date) => {
    const today = new Date();
    const oneWeekAgo = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 7);
    return date > oneWeekAgo;
};

// Check if there are no items to show empty state
const isEmpty = computed(() => store.items.length === 0);

</script>

<template>
    <div class="notifications-page">
        <div class="container">
            <NPageHeader @back="handleBack">
                <template #title>
                    <NH2 style="margin: 0">Notifications</NH2>
                </template>
                <template #extra>
                    <NButton 
                        secondary 
                        type="primary" 
                        @click="handleReadAll" 
                        :disabled="store.unreadCount === 0"
                    >
                        Mark all as read
                    </NButton>
                </template>
            </NPageHeader>

            <div class="content">
                <div v-if="isEmpty && !store.loading" class="empty-screen">
                    <NEmpty description="You have no notifications yet" size="large"/>
                </div>

                <div v-else class="scroller-wrapper">
                    <DynamicScroller
                        :items="flatItems"
                        :min-item-size="80" 
                        class="scroller"
                        key-field="id"
                        v-slot="{ item, index, active }"
                    >
                        <DynamicScrollerItem
                            :item="item"
                            :active="active"
                            :size-dependencies="[
                                item.type === 'notification' ? item.data.content.body : item.label,
                                item.type === 'notification' ? item.data.actions : null
                            ]"
                            :data-index="index"
                        >
                            <div class="item-wrapper">
                                <NDivider 
                                    v-if="item.type === 'header'" 
                                    title-placement="left" 
                                    class="group-divider"
                                >
                                    {{ item.label }}
                                </NDivider>

                                <div v-else class="notification-row">
                                    <NotificationItem 
                                        :notification="item.data" 
                                        @click="handleNotificationClick(item.data)"
                                    />
                                </div>
                            </div>
                        </DynamicScrollerItem>
                    </DynamicScroller>

                    <div class="load-more-container">
                        <NButton 
                            v-if="store.nextToken" 
                            :loading="store.loading"
                            @click="store.fetchNotifications()"
                            secondary
                            block
                        >
                            Load Older Notifications
                        </NButton>
                        <div v-else-if="!isEmpty" class="end-message">
                            No more notifications
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped>
.notifications-page {
    padding: 24px;
    background-color: #f9fafb;
    height: 100vh; /* Fixed height for scroller parent */
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
}

.container {
    max-width: 800px;
    margin: 0 auto;
    background: white;
    padding: 32px;
    border-radius: 12px;
    box-shadow: 0 1px 3px rgba(0,0,0,0.1);
    display: flex;
    flex-direction: column;
    height: 100%; /* Fill page */
}

.content {
    margin-top: 24px;
    flex: 1;
    overflow: hidden; /* Hide overflow to let scroller handle it */
    position: relative;
    display: flex;
    flex-direction: column;
}

.scroller-wrapper {
    height: 100%;
    display: flex;
    flex-direction: column;
}

.scroller {
    height: 100%;
    padding-bottom: 24px;
}

.item-wrapper {
    padding-bottom: 8px; 
}

.notification-row {
    border: 1px solid #eee;
    border-radius: 8px;
    background: white;
    overflow: hidden;
}

.group-divider {
    font-size: 0.9rem;
    color: #6b7280;
    margin: 16px 0 8px 0 !important;
}

.empty-screen {
    padding: 64px 0;
    display: flex;
    justify-content: center;
}

.load-more-container {
    padding: 12px 0;
    text-align: center;
    /* Normally you put this INSIDE the scroller as the last item, 
       but for simplicity keeping it sticky at bottom or below is fine.
       Ideally with virtual scroll, "infinite scroll" trigger is better than a button.
       For now, button is safe. */
}

.end-message {
    color: #9ca3af;
    font-size: 0.875rem;
    padding: 8px;
}
</style>
