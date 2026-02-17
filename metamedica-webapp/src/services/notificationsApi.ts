import api from './api';

export interface Notification {
    id: string;
    type: string; // 'APPOINTMENT', 'SYSTEM', etc.
    status: 'UNREAD' | 'READ';
    priority: 1 | 2 | 3; // 1: Low, 2: Medium, 3: High
    timestamp: string;
    content: {
        title: string;
        body: string;
        image_url?: string;
        link?: string;
        // Extended fields for navigation (Protocol 1.C)
        resource_id?: string;
        resource_type?: string;
    };
    metadata?: Record<string, string>;
    actions?: Array<{
        id: string;
        label: string;
        method?: 'GET' | 'POST' | 'PUT' | 'DELETE' | 'PATCH';
        url?: string;
        style?: 'default' | 'primary' | 'info' | 'success' | 'warning' | 'error';
    }>;
}

export interface WebSocketNotificationPayload {
    user_id: string;
    notification_id: string;
    resource_id?: string | null;
    resource_type?: string | null;
    group_id?: string | null;
    type: string;
    priority: number;
    channels: string[];
    content: {
        title: string;
        body: string;
        image_url?: string;
        link?: string;
    };
    metadata?: Record<string, any>;
}

export interface NotificationListResponse {
    items: Notification[];
    nextToken?: string;
}

export const notificationsApi = {
    async list(limit = 10, nextToken?: string, status?: 'UNREAD' | 'READ'): Promise<NotificationListResponse> {
        const params: any = { limit };
        if (nextToken) params.nextToken = nextToken;
        // Backend key is 'next', not 'nextToken', per guide. But let's check guide again.
        // Guide: "next: (Opcional) Token de paginación". "Respuesta: next_token".
        // Let's stick to simple mapping.
        if (nextToken) params.next = nextToken;
        if (status) params.status = status;

        const response = await api.get('/v1/notifications', {
            params,
            baseURL: import.meta.env.VITE_NOTIFICATIONS_API_URL
        });

        // Map backend response
        return {
            items: response.data.items,
            nextToken: response.data.next_token
        };
    },

    async countUnread(): Promise<number> {
        const response = await api.get('/v1/notifications/unread/count', {
            baseURL: import.meta.env.VITE_NOTIFICATIONS_API_URL
        });
        return response.data.count || 0;
    },

    async markAsRead(id: string): Promise<void> {
        await api.put(`/v1/notifications/${id}/read`, {}, {
            baseURL: import.meta.env.VITE_NOTIFICATIONS_API_URL
        });
    },

    async markAllAsRead(): Promise<void> {
        await api.patch('/v1/notifications/read-all', {}, {
            baseURL: import.meta.env.VITE_NOTIFICATIONS_API_URL
        });
    },

    async archive(id: string): Promise<void> {
        await api.delete(`/v1/notifications/${id}`, {
            baseURL: import.meta.env.VITE_NOTIFICATIONS_API_URL
        });
    },

    async subscribeToPush(subscription: PushSubscription): Promise<void> {
        await api.post('/v1/notifications/push/subscribe', subscription, {
            baseURL: import.meta.env.VITE_NOTIFICATIONS_API_URL
        });
    }
};
