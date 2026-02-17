import { ref, watch, toRaw, type Ref, nextTick } from 'vue';
import { debounce } from 'lodash-es';

interface HotFormOptions<T> {
    onSave: (data: T) => Promise<void>;
    debounceTime?: number;
    showSuccessToast?: boolean;
}

export function useHotForm<T extends object>(model: Ref<T>, options: HotFormOptions<T>) {
    const isSaving = ref(false);
    const lastSavedAt = ref<Date | null>(null);
    const isDirty = ref(false);
    const error = ref<string | null>(null);

    // Auto-save logic
    const save = async () => {
        if (isSaving.value) return;

        isSaving.value = true;
        error.value = null;
        try {
            await options.onSave(toRaw(model.value));
            lastSavedAt.value = new Date();
            isDirty.value = false;
        } catch (e: any) {
            error.value = e.message || 'Auto-save failed';
            console.error('Auto-save error', e);
        } finally {
            isSaving.value = false;
        }
    };

    const debouncedSave = debounce(save, options.debounceTime || 1000);

    // Flag to ignore updates during initialization
    const isInitializing = ref(false);

    const setInitialData = async (data: T) => {
        isInitializing.value = true;
        // Deep copy to break references and avoid reactive side effects during set
        model.value = JSON.parse(JSON.stringify(data));

        await nextTick();
        isInitializing.value = false;
        isDirty.value = false;
        error.value = null;
    };

    watch(model, () => {
        if (isInitializing.value) return;
        isDirty.value = true;
        debouncedSave();
    }, { deep: true });

    return {
        isSaving,
        lastSavedAt,
        isDirty,
        error,
        manualSave: save,
        setInitialData
    };
}
