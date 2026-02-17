import { computed, type Ref } from 'vue';
import type { Notification } from '@/services/notificationsApi';

export interface NotificationGroup {
    id: string; // Virtual ID for the group
    isGroup: true;
    items: Notification[];
    latestTimestamp: string;
    resourceType: string;
    resourceId: string;
}

export type NotificationItemOrGroup = Notification | NotificationGroup;

export function useNotificationGrouping(notifications: Ref<Notification[]>) {

    const groupedNotifications = computed<NotificationItemOrGroup[]>(() => {
        const groups: Record<string, Notification[]> = {};
        const result: NotificationItemOrGroup[] = [];
        const processedIds = new Set<string>();

        // 1. Identify potential groups
        notifications.value.forEach(notification => {
            const { resource_type, resource_id } = notification.content;

            if (resource_type && resource_id) {
                const key = `${resource_type}:${resource_id}`;
                if (!groups[key]) {
                    groups[key] = [];
                }
                groups[key].push(notification);
            }
        });

        // 2. Build the result list preserving order (based on latest item)
        notifications.value.forEach(notification => {
            if (processedIds.has(notification.id)) return;

            const { resource_type, resource_id } = notification.content;

            if (resource_type && resource_id) {
                const key = `${resource_type}:${resource_id}`;
                const groupItems = groups[key];

                if (groupItems && groupItems.length > 1) {
                    // It's a group!
                    // Check if we already added this group to the result
                    const alreadyAdded = result.some(item =>
                        (item as NotificationGroup).isGroup &&
                        (item as NotificationGroup).resourceType === resource_type &&
                        (item as NotificationGroup).resourceId === resource_id
                    );

                    if (!alreadyAdded) {
                        const latestItem = groupItems[0];
                        if (latestItem) {
                            result.push({
                                id: `group-${key}`,
                                isGroup: true,
                                items: groupItems,
                                latestTimestamp: latestItem.timestamp,
                                resourceType: resource_type,
                                resourceId: resource_id
                            });
                        }
                    }

                    // Mark all items in this group as processed
                    groupItems.forEach(item => processedIds.add(item.id));
                } else {
                    // Single item with resource info, treat as normal
                    result.push(notification);
                    processedIds.add(notification.id);
                }
            } else {
                // No resource info, treat as normal
                result.push(notification);
                processedIds.add(notification.id);
            }
        });

        return result;
    });

    return {
        groupedNotifications
    };
}
