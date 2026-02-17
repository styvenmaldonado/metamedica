<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { useNotificationStore } from '@/stores/notifications';
import { useNotificationGrouping } from '@/composables/useNotificationGrouping';
import { useServiceWorker } from '@/composables/useServiceWorker';
import NotificationBadge from './NotificationBadge.vue';
import NotificationItem from './NotificationItem.vue';
import NotificationGroup from './NotificationGroup.vue';
import { NPopover, NTabs, NTabPane, NList, NListItem, NButton, NEmpty } from 'naive-ui';

import { useNotification } from 'naive-ui';
import { useNotificationAction } from '@/composables/useNotificationAction';

const store = useNotificationStore();
const router = useRouter();
const notification = useNotification();
const { handleNotificationClick } = useNotificationAction();
const { isSupported, isSubscribed, subscribeToPush } = useServiceWorker();

const isOpen = ref(false);

const notifications = computed(() => store.items);
const unreadNotifications = computed(() => store.items.filter(n => n.status === 'UNREAD'));

// --- Smart Grouping Integration ---
const { groupedNotifications: allGrouped } = useNotificationGrouping(notifications);
const { groupedNotifications: unreadGrouped } = useNotificationGrouping(unreadNotifications);

const handleFetchNotifications = async (reset = false) => {
    try {
        await store.fetchNotifications(reset);
    } catch (e) {
        notification.error({
            content: 'Failed to load notifications',
            meta: 'Please try again later',
            duration: 3000
        });
    }
};

onMounted(() => {
  store.fetchUnreadCount();
});

const handleUpdateShow = (show: boolean) => {
    isOpen.value = show;
    if (show) {
        // Auto-mark all as read specific to user request
        store.markAllAsRead(); 
        
        if (store.items.length === 0) {
            handleFetchNotifications();
        }
    }
};

const handleItemClick = (item: any) => {
    handleNotificationClick(item);
    isOpen.value = false;
};

const handleEnablePush = async () => {
    await subscribeToPush();
    if (isSubscribed.value) {
        notification.success({
            content: 'Push Notifications Enabled',
            duration: 3000
        });
    }
};
</script>

<template>
  <NPopover 
    trigger="click" 
    placement="bottom-end" 
    :show="isOpen"
    @update:show="handleUpdateShow"
    style="width: 380px; padding: 0;"
  >
    <template #trigger>
      <div>
         <NotificationBadge />
      </div>
    </template>
    
      <div class="header">
         <div class="header-left">
             <h3>Notifications</h3>
             <NButton text size="tiny" @click="router.push('/settings/notifications')">
                Settings
             </NButton>
         </div>
      </div>

      <NTabs type="line" animated justify-content="space-evenly">
        <NTabPane name="all" tab="All">
            <div class="list-container">
                <NList hoverable clickable v-if="allGrouped.length > 0">
                    <NListItem 
                        v-for="item in allGrouped" 
                        :key="item.id"
                        style="padding: 0;"
                    >
                        <!-- Group Render -->
                        <NotificationGroup 
                            v-if="'isGroup' in item"
                            :group="item"
                            @click="handleItemClick"
                        />
                        <!-- Single Item Render -->
                        <NotificationItem 
                            v-else
                            :notification="item" 
                            @click="handleNotificationClick(item)"
                        />
                    </NListItem>
                </NList>
                <div class="load-more" v-if="store.nextToken">
                    <NButton size="tiny" secondary block @click="handleFetchNotifications(false)" :loading="store.loading">
                        Load More
                    </NButton>
                </div>
                <div v-else-if="allGrouped.length === 0" class="empty-state">
                    <NEmpty description="No notifications" />
                </div>
            </div>
        </NTabPane>
        <NTabPane name="unread" tab="Unread">
             <div class="list-container">
                <NList hoverable clickable v-if="unreadGrouped.length > 0">
                    <NListItem 
                        v-for="item in unreadGrouped" 
                        :key="item.id"
                        style="padding: 0;"
                    >
                        <!-- Group Render -->
                        <NotificationGroup 
                            v-if="'isGroup' in item"
                            :group="item"
                            @click="handleItemClick"
                        />
                        <!-- Single Item Render -->
                        <NotificationItem 
                            v-else
                            :notification="item" 
                            @click="handleItemClick(item)"
                        />
                    </NListItem>
                </NList>
                <div v-else class="empty-state">
                    <NEmpty description="No unread notifications" />
                </div>
            </div>
        </NTabPane>
      </NTabs>

      <div class="footer">
         <div class="footer-actions">
             <NButton 
                v-if="isSupported && !isSubscribed" 
                text 
                type="primary" 
                size="small"
                @click="handleEnablePush"
             >
                Enable Push
             </NButton>
             <NButton text @click="() => { router.push('/notifications'); isOpen = false; }">
                View All
             </NButton>
         </div>
      </div>

  </NPopover>
</template>

<style scoped>
.header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid #f3f4f6;
}

.header-left {
    display: flex;
    align-items: center;
    gap: 8px;
}

.header h3 {
    margin: 0;
    font-size: 1rem;
}

.list-container {
    max-height: 400px;
    overflow-y: auto;
}

.empty-state {
    padding: 32px 0;
    display: flex;
    justify-content: center;
}

.load-more {
    padding: 12px;
    display: flex;
    justify-content: center;
}

.footer {
    padding: 12px;
    border-top: 1px solid #f3f4f6;
    background-color: #f9fafb;
}

.footer-actions {
    display: flex;
    justify-content: space-between;
    align-items: center;
}
</style>
