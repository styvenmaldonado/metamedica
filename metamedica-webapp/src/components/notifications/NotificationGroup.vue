<script setup lang="ts">
import { ref, computed } from 'vue';
import type { Notification } from '@/services/notificationsApi'; // Ensure this type is exported or use prop type
import type { NotificationGroup } from '@/composables/useNotificationGrouping';
import NotificationItem from './NotificationItem.vue';
import { NButton } from 'naive-ui';
import { useNotificationStore } from '@/stores/notifications';

const props = defineProps<{
    group: NotificationGroup;
}>();

const emit = defineEmits<{
    (e: 'click', item: Notification): void;
}>();

const store = useNotificationStore();
const isExpanded = ref(false);

const unreadCount = computed(() => {
    return props.group.items.filter(n => n.status === 'UNREAD').length;
});

const groupTitle = computed(() => {
    const type = props.group.resourceType;
    const count = props.group.items.length;
    // Simple pluralization/labels
    const label = type.charAt(0) + type.slice(1).toLowerCase() + 's'; 
    return `${count} Updates for ${label}`;
});

const handleGroupClick = () => {
    // Toggle expand
    isExpanded.value = !isExpanded.value;
};

const handleMarkAllRead = async (e: Event) => {
    e.stopPropagation();
    // Mark all items in group as read
    for (const item of props.group.items) {
        if (item.status === 'UNREAD') {
            await store.markAsRead(item.id);
        }
    }
};

</script>

<template>
    <div class="notification-group" :class="{ 'has-unread': unreadCount > 0 }">
        <div class="group-header" @click="handleGroupClick">
            <div class="group-info">
                <div class="group-icon">
                    <!-- Stack Icon logic could go here -->
                    <span class="stack-indicator">{{ group.items.length }}</span>
                </div>
                <div class="group-details">
                    <span class="group-title">{{ groupTitle }}</span>
                    <span class="group-meta">
                        {{ new Date(group.latestTimestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) }}
                    </span>
                </div>
            </div>
            
            <div class="group-actions">
                <NButton 
                    v-if="unreadCount > 0" 
                    size="tiny" 
                    text 
                    type="primary" 
                    @click="handleMarkAllRead"
                >
                    Mark all read
                </NButton>
                <span class="chevron" :class="{ rotated: isExpanded }">▼</span>
            </div>
        </div>

        <div v-if="isExpanded" class="group-items">
            <div v-for="item in group.items" :key="item.id" class="grouped-item-wrapper">
                <NotificationItem 
                    :notification="item" 
                    @click="emit('click', item)" 
                />
            </div>
        </div>
    </div>
</template>

<style scoped>
.notification-group {
    border-bottom: 1px solid #f3f4f6;
    background-color: #fafafa;
}

.notification-group.has-unread {
    background-color: #f0f9ff; /* Light blue tint for unread groups */
}

.group-header {
    padding: 12px 16px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    cursor: pointer;
    user-select: none;
}

.group-header:hover {
    background-color: #e5e7eb;
}

.group-info {
    display: flex;
    align-items: center;
    gap: 12px;
}

.stack-indicator {
    background-color: #e0e0e0;
    color: #666;
    font-size: 0.75rem;
    font-weight: bold;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    border: 2px solid white;
    box-shadow: 0 1px 2px rgba(0,0,0,0.1);
}

.has-unread .stack-indicator {
    background-color: #18a058;
    color: white;
}

.group-details {
    display: flex;
    flex-direction: column;
}

.group-title {
    font-weight: 600;
    font-size: 0.9rem;
    color: #333;
}

.group-meta {
    font-size: 0.75rem;
    color: #888;
}

.group-actions {
    display: flex;
    align-items: center;
    gap: 8px;
}

.chevron {
    font-size: 0.7rem;
    color: #999;
    transition: transform 0.2s ease;
}

.chevron.rotated {
    transform: rotate(180deg);
}

.group-items {
    border-top: 1px dashed #e0e0e0;
    padding-left: 16px; /* Indent items */
    background-color: white;
}

.grouped-item-wrapper {
    border-bottom: 1px solid #f3f4f6;
}
.grouped-item-wrapper:last-child {
    border-bottom: none;
}
</style>
