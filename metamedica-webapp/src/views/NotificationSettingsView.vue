<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { NCard, NSwitch, NSpace, NDivider, NButton, useMessage } from 'naive-ui';
import { useNotificationSettingsStore, type NotificationPreferences } from '@/stores/notificationSettings';

const message = useMessage();
const store = useNotificationSettingsStore();

// Local model for form binding, synced with store on load
const localSettings = ref<NotificationPreferences>({
    email_digest: false,
    push_notifications: false,
    appointment_reminders: false,
    system_alerts: false,
    marketing_emails: false
});

const isSaving = computed(() => store.loading);

onMounted(async () => {
    try {
        const data = await store.fetchSettings();
        if (data) {
            localSettings.value = { ...data };
        }
    } catch (e) {
        message.error('Error loading settings');
    }
});

const handleSave = async () => {
    try {
        await store.updateSettings(localSettings.value);
        message.success('Preferences saved successfully');
    } catch (error) {
        message.error('Failed to save preferences');
    }
};
</script>

<template>
  <div class="settings-container">
    <h1>Notification Preferences</h1>
    <p class="subtitle">Manage how and when you receive notifications.</p>
    
    <NCard title="Channels">
        <NSpace vertical size="large">
            <div class="setting-item">
                <div class="setting-info">
                    <h4>Email Digest</h4>
                    <span class="description">Receive a daily summary of your unread notifications.</span>
                </div>
                <NSwitch v-model:value="localSettings.email_digest" />
            </div>
            
            <NDivider />
            
            <div class="setting-item">
                 <div class="setting-info">
                    <h4>Push Notifications</h4>
                    <span class="description">Receive real-time alerts on your device.</span>
                </div>
                <NSwitch v-model:value="localSettings.push_notifications" />
            </div>
        </NSpace>
    </NCard>

    <div class="spacer"></div>

    <NCard title="Notification Types">
         <NSpace vertical size="large">
            <div class="setting-item">
                <div class="setting-info">
                    <h4>Appointment Reminders</h4>
                    <span class="description">Get notified about upcoming appointments and changes.</span>
                </div>
                <NSwitch v-model:value="localSettings.appointment_reminders" />
            </div>

            <NDivider />

            <div class="setting-item">
                <div class="setting-info">
                    <h4>System Alerts</h4>
                    <span class="description">Important updates about system maintenance and security.</span>
                </div>
                <NSwitch v-model:value="localSettings.system_alerts" />
            </div>

             <NDivider />

            <div class="setting-item">
                <div class="setting-info">
                    <h4>Marketing & News</h4>
                    <span class="description">Stay updated with the latest news and features.</span>
                </div>
                <NSwitch v-model:value="localSettings.marketing_emails" />
            </div>
         </NSpace>
    </NCard>

    <div class="actions">
        <NButton type="primary" :loading="isSaving" @click="handleSave">
            Save Changes
        </NButton>
    </div>
  </div>
</template>

<style scoped>
.settings-container {
    max-width: 800px;
    margin: 0 auto;
    padding: 24px;
}

.subtitle {
    color: #6b7280;
    margin-bottom: 24px;
}

.spacer {
    height: 24px;
}

.setting-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
}

.setting-info h4 {
    margin: 0 0 4px 0;
    font-size: 1rem;
    font-weight: 500;
}

.description {
    color: #6b7280;
    font-size: 0.875rem;
}

.actions {
    margin-top: 32px;
    display: flex;
    justify-content: flex-end;
}
</style>
