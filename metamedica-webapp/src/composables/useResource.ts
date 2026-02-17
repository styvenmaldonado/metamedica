import { ref, shallowRef } from 'vue';
import { useMessage } from 'naive-ui';

export interface UseResourceOptions {
    /** Auto-execute the fetcher on creation? */
    immediate?: boolean;
    /** Show error toast automatically? Default: true */
    showError?: boolean;
    /** Initial data value */
    initialValue?: any;
}

export function useResource<T>(
    fetcher: (...args: any[]) => Promise<T>,
    options: UseResourceOptions = {}
) {
    const {
        immediate = false,
        showError = true,
        initialValue = null
    } = options;

    // Use shallowRef for potentially large data structures to avoid deep reactivity overhead if not needed
    const data = shallowRef<T | null>(initialValue);
    const loading = ref(false);
    const error = ref<Error | null>(null);

    // We can't always perform useMessage inside the composable if it is called outside setup, 
    // but typically useResource is used inside setup.
    let message: any = null;
    try {
        message = useMessage();
    } catch (e) {
        // Fallback or ignore if outside component context
    }

    const execute = async (...args: any[]) => {
        loading.value = true;
        error.value = null;

        try {
            const result = await fetcher(...args);
            data.value = result;
            return result;
        } catch (err: any) {
            error.value = err;
            if (showError && message) {
                message.error(err.message || 'Error en la operación');
            } else if (showError) {
                console.error("useResource Error (no message provider):", err);
            }
            throw err;
        } finally {
            loading.value = false;
        }
    };

    if (immediate) {
        execute();
    }

    return {
        data,
        loading,
        error,
        execute
    };
}
