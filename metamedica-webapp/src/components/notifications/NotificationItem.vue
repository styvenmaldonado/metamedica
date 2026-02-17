<script setup lang="ts">
import { computed } from 'vue';
import type { Notification } from '@/services/notificationsApi';
import { useNotificationStore } from '@/stores/notifications';
import { NThing, NTag, NButton, NSpace } from 'naive-ui';

const props = defineProps<{
  notification: Notification;
}>();

const store = useNotificationStore();

const isUnread = computed(() => props.notification.status === 'UNREAD');

const priorityType = computed(() => {
  switch (props.notification.priority) {
    case 3: return 'error';
    case 2: return 'warning';
    default: return 'default';
  }
});

const handleMarkAsRead = (e: Event) => {
  e.stopPropagation();
  store.markAsRead(props.notification.id);
};

const handleArchive = (e: Event) => {
  e.stopPropagation();
  store.archive(props.notification.id);
};

const handleActionClick = (action: any) => {
    console.log('Action clicked:', action);
    // Here we would typically make an API call based on action.method and action.url
    // e.g. api[action.method.toLowerCase()](action.url)
    // For now just logging and maybe marking as read
    store.markAsRead(props.notification.id);
};
</script>

<template>
  <div 
    class="notification-item-wrapper" 
    :class="{ 'unread': isUnread }"
    role="button"
    tabindex="0"
    :aria-label="`Notification: ${notification.content.title}. ${isUnread ? 'Unread' : 'Read'}`"
    @click="handleActionClick"  
    @keyup.enter="handleActionClick" 
    @keydown.space.prevent="handleActionClick"
  >
    <NThing content-indented>
      <template #avatar>
        <div class="priority-dot" :class="priorityType"></div>
      </template>
      
      <template #header>
        <span class="title">{{ notification.content.title }}</span>
      </template>

      <template #header-extra>
        <NTag size="small" :type="priorityType" v-if="notification.priority > 1">
           {{ notification.priority === 3 ? 'High' : 'Medium' }}
        </NTag>
      </template>
      
      <template #description>
         <div class="description-text">
            {{ notification.content.body }}
         </div>
      </template>
      
      <template #footer>
        <NSpace justify="space-between" align="center">
          <span class="time-ago">
             {{ new Date(notification.timestamp).toLocaleString() }}
          </span>
          
          <NSpace size="small">
             <!-- Dynamic Actions -->
             <NButton
                v-for="action in notification.actions"
                :key="action.id"
                size="tiny"
                :type="action.style || 'default'"
                @click.stop="handleActionClick(action)"
             >
                {{ action.label }}
             </NButton>

             <NButton 
               v-if="isUnread" 
               size="tiny" 
               secondary 
               type="primary" 
               aria-label="Mark as read"
               @click="handleMarkAsRead"
             >
               Read
             </NButton>
             <NButton 
               size="tiny" 
               quaternary 
               type="error" 
               aria-label="Archive notification"
               @click="handleArchive"
             >
               Archive
             </NButton>
          </NSpace>
        </NSpace>
      </template>
    </NThing>
  </div>
</template>

<style scoped>
.notification-item-wrapper {
  padding: 12px 16px;
  border-bottom: 1px solid #f3f4f6;
  cursor: pointer;
  transition: background-color 0.2s;
}

.notification-item-wrapper:hover {
  background-color: #f9fafb;
}

.notification-item-wrapper.unread {
  background-color: #f0f9ff;
}

.priority-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-top: 6px;
  background-color: #e5e7eb;
}

.priority-dot.error { background-color: #ef4444; }
.priority-dot.warning { background-color: #f59e0b; }
.priority-dot.default { background-color: #10b981; }

.title {
    font-weight: 600;
}

.description-text {
    font-size: 0.9rem;
    color: #4b5563;
    display: -webkit-box;
    line-clamp: 2;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
}

.time-ago {
    font-size: 0.75rem;
    color: #9ca3af;
}
</style>
