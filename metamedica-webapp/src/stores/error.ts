import { defineStore } from 'pinia';
import { ref } from 'vue';

export interface AppError {
    id: string;
    message: string;
    status?: number;
    timestamp: number;
}

export const useErrorStore = defineStore('error', () => {
    const lastError = ref<AppError | null>(null);

    const reportError = (message: string, status?: number) => {
        lastError.value = {
            id: Date.now().toString(),
            message,
            status,
            timestamp: Date.now()
        };
        console.error(`[Global Error] ${status || 'Unknown'}: ${message}`);
    };

    const clearError = () => {
        lastError.value = null;
    };

    return {
        lastError,
        reportError,
        clearError
    };
});
