```typescript
<script setup lang="ts">
import { watch, ref, h } from 'vue';
import { useNotification, NButton } from 'naive-ui';
import { useNotificationStore } from '@/stores/notifications';
import { useErrorStore } from '@/stores/error';
import type { Notification } from '@/services/notificationsApi';

const notification = useNotification();
const store = useNotificationStore();
const errorStore = useErrorStore();

// Watch for Global Errors
watch(() => errorStore.lastError, (err) => {
    if (err) {
        notification.error({
            content: err.message,
            duration: 5000,
            keepAliveOnHover: true
        });
        errorStore.clearError(); // Consume the error
    }
});

// Used to checks for duplicates to avoid spamming the user
const lastProcessedId = ref<string>('');

// Watch for new notifications
watch(() => store.items[0], (newVal: Notification | undefined) => {
  if (!newVal) return;

  // Robustness: Ensure we are dealing with a valid Notification object
  // (Even though TypeScript says yes, runtime might say no)
  if (!newVal.id || !newVal.content) return;
  
  // Prevent duplicate toasts
  if (newVal.id === lastProcessedId.value) return;
  lastProcessedId.value = newVal.id;

  // Only show for UNREAD
  if (newVal.status !== 'UNREAD') return;

  // Data Model Access with Fallbacks
  const title = newVal.content.title || 'Notification';
  const body = newVal.content.body || '';
  const type = newVal.type || 'SYSTEM';

  const renderAction = () => {
    return h(
      NButton,
      {
        text: true,
        type: 'primary',
        onClick: () => {
             store.markAsRead(newVal.id);
        }
      },
      { default: () => 'Mark as Read' }
    );
  };

  const commonOptions = {
    content: title,
    meta: body, // Naive UI Toast supports 'meta' for secondary text
    keepAliveOnHover: true,
    action: renderAction
  };

  // Adjust Toast type/duration based on Data Model Priority
  switch (newVal.priority) {
    case 3: // High Priority
      notification.error({
        ...commonOptions,
        duration: 0, // Persistent until closed
        title: `[${type}] ${title}` // Optional: Prepend type for high prio? Or just keep clean.
      });
      break;
    
    case 2: // Medium Priority
      notification.warning({
        ...commonOptions,
        duration: 7000,
      });
      break;

    case 1: // Low Priority
    default:
      notification.info({
        ...commonOptions,
        duration: 4000,
      });
      break;
  }
});
</script>

<template>
  <!-- This component is renderless/logic-only -->
  <div style="display: none;"></div>
</template>
