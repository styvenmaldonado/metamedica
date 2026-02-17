import { defineStore } from 'pinia';
import { ref } from 'vue';

export interface NotificationPreferences {
    email_digest: boolean;
    push_notifications: boolean;
    appointment_reminders: boolean;
    system_alerts: boolean;
    marketing_emails: boolean;
}

export const useNotificationSettingsStore = defineStore('notificationSettings', () => {
    // State
    // Initialize with default or loaded? Ideally null until loaded.
    const settings = ref<NotificationPreferences | null>(null);
    const loading = ref(false);

    // Actions
    async function fetchSettings() {
        if (settings.value) return settings.value; // Return cached

        loading.value = true;
        try {
            // Mock API delay
            await new Promise(resolve => setTimeout(resolve, 800));

            // Mock Data (replace with API call)
            settings.value = {
                email_digest: true,
                push_notifications: true,
                appointment_reminders: true,
                system_alerts: true,
                marketing_emails: false
            };
            return settings.value;
        } finally {
            loading.value = false;
        }
    }

    async function updateSettings(newSettings: NotificationPreferences) {
        loading.value = true;
        try {
            // Mock API delay
            await new Promise(resolve => setTimeout(resolve, 1000));

            // Update state
            settings.value = { ...newSettings };
        } finally {
            loading.value = false;
        }
    }

    return {
        settings,
        loading,
        fetchSettings,
        updateSettings
    };
});
