import { getTenantHierarchy, type TenantHierarchy } from '@/services/searchApi';
import { useResource } from '@/composables/useResource';

export function useTenantHierarchy(tenantId: string) {
    const {
        data,
        loading,
        error,
        execute: refresh
    } = useResource<TenantHierarchy>(
        () => getTenantHierarchy(tenantId),
        {
            immediate: !!tenantId,
            showError: false // Let the consumer decide if counts failing should block/alert. Stats are often secondary.
        }
    );

    // If tenantId changes reactively, we could watch it here, but usually this composable is instantiated per ID.
    // If the consumer passes a Ref, we would watch it. Currently it accepts string.

    return {
        data,
        loading,
        error,
        refresh
    };
}
