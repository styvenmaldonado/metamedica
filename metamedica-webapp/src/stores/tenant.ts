import { defineStore } from 'pinia';
import { ref } from 'vue';
import { TenantApi, type Tenant, type UpdateTenantPolicyRequest } from '@/services/TenantApi';
// Better practice: Store manages state, View manages UI feedback. We will return promises.

export const useTenantStore = defineStore('tenant', () => {
    // Types
    interface TenantCacheEntry {
        data: Tenant;
        timestamp: number;
    }

    // State
    const currentTenant = ref<Tenant | null>(null);
    const tenantCache = new Map<string, TenantCacheEntry>();
    const loading = ref(false);
    const error = ref<string | null>(null);

    // Cache TTL: 5 minutes
    const CACHE_TTL = 5 * 60 * 1000;

    // Actions
    function invalidate(id: string) {
        tenantCache.delete(id);
    }

    async function fetchTenant(id: string, force = false) {
        // Check cache
        if (!force && tenantCache.has(id)) {
            const cached = tenantCache.get(id)!;
            if (Date.now() - cached.timestamp < CACHE_TTL) {
                currentTenant.value = cached.data;
                return cached.data;
            }
        }

        loading.value = true;
        error.value = null;
        try {
            const data = await TenantApi.getTenant(id);
            currentTenant.value = data;
            // Update cache
            tenantCache.set(id, { data, timestamp: Date.now() });
            return data;
        } catch (e: any) {
            error.value = e.message || 'Error fetching tenant';
            // Alert removed: Caller must handle UI feedback
            throw e;
        } finally {
            loading.value = false;
        }
    }

    // Optimistic Update for Policy
    async function updatePolicy(id: string, policy: UpdateTenantPolicyRequest) {
        // We can't easily optimistic update policy without partial merging logic, 
        // but we can update the cache AFTER success immediately.
        await TenantApi.updatePolicy(id, policy);

        // Refetch or patch local state? 
        // Since updatePolicy might not return the full tenant, safest is to refetch or manually patch if we know the fields.
        // Assuming API might not return full object, let's just invalidate cache or refetch.
        // For performance, let's patch local state if currentTenant matches.
        if (currentTenant.value?.id === id) {
            // Optimistic/Manual patch of known fields
            currentTenant.value = {
                ...currentTenant.value,
                name: policy.name || currentTenant.value.name,
                fhir_config: {
                    ...currentTenant.value.fhir_config,
                    fhir_base_url: policy.fhir_base_url || currentTenant.value.fhir_config.fhir_base_url
                },
                security_config: {
                    ...currentTenant.value.security_config,
                    mfa_enforcement_status: policy.mfa_enforcement_status || currentTenant.value.security_config.mfa_enforcement_status,
                    token_ttl_seconds: policy.token_ttl_seconds ?? currentTenant.value.security_config.token_ttl_seconds,
                    password_complexity_regex: policy.password_complexity_regex || currentTenant.value.security_config.password_complexity_regex
                }
            };
            // Update cache entry too
            tenantCache.set(id, { data: currentTenant.value, timestamp: Date.now() });
        }
    }

    // Optimistic Update for Status
    async function toggleStatus(id: string, currentStatus: boolean) {
        // Optimistic update
        const previousStatus = currentStatus;
        const newStatus = !currentStatus;

        // Apply immediately to UI
        if (currentTenant.value?.id === id) {
            currentTenant.value.is_active = newStatus;
        }

        try {
            await TenantApi.changeStatus(id, newStatus);
            // Update cache
            if (tenantCache.has(id)) {
                const cached = tenantCache.get(id)!;
                cached.data.is_active = newStatus;
                tenantCache.set(id, cached);
            }
        } catch (e) {
            // Revert on error
            if (currentTenant.value?.id === id) {
                currentTenant.value.is_active = previousStatus;
            }
            throw e;
        }
    }

    return {
        currentTenant,
        loading,
        error,
        fetchTenant,
        updatePolicy,
        toggleStatus,
        invalidate
    };
});
