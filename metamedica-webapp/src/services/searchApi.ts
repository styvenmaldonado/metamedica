import {
    type SearchRequest,
    type SearchResponse,
    type Tenant,
    type User
} from '@/types/api/search';

// Re-export types for consumers
export type { Tenant, User, SearchRequest, SearchResponse };

// --- Internal Unified Search ---

async function unifiedSearch(manifest: SearchRequest): Promise<SearchResponse> {
    const baseURL = import.meta.env.VITE_SEARCH_API_URL || '/search-api';
    // Handle relative URLs
    const cleanBase = baseURL.replace(/\/$/, '');
    const fullPath = `${cleanBase}/search`;
    const url = new URL(fullPath, window.location.origin);

    console.log('[Search V2] Request URL:', url.toString());
    console.log('[Search V2] Request Body:', JSON.stringify(manifest, null, 2));

    // Get token dynamically
    const { useAuthStore } = await import('@/stores/auth');
    const authStore = useAuthStore();
    const token = authStore.accessToken;

    try {
        const headers: Record<string, string> = {
            'Content-Type': 'application/json',
        };
        if (token) {
            headers['Authorization'] = `Bearer ${token}`;
        }

        const response = await fetch(url.toString(), {
            method: 'POST',
            headers,
            body: JSON.stringify(manifest)
        });

        if (!response.ok) {
            const errorText = await response.text();
            throw new Error(`Error ${response.status}: ${errorText}`);
        }

        return await response.json();
    } catch (error) {
        console.error('[Search V2] Error:', error);
        throw error;
    }
}

// --- Adapters for Backward Compatibility / Specific Use Cases ---

export interface SearchOptions {
    q?: string;
    filter_by?: string; // Legacy string format
    sort_by?: string;
    page?: number;
    per_page?: number;
    scope?: { tenant_id?: string };
}

/**
 * Adapter for single resource search using v2 API.
 * Parses legacy string filters into object if possible.
 */
export async function searchTypesense<T = any>(domain: string, { q = '*', filter_by, page = 1, per_page = 20, scope }: SearchOptions): Promise<{ data: T[], total: number }> {
    const filters: Record<string, any> = {};

    if (filter_by) {
        // Simple regex to extract key:=value
        const parts = filter_by.split('&&').map(s => s.trim());
        parts.forEach(part => {
            const match = part.match(/([\w_]+):=(.+)/);
            if (match) {
                const key = match[1];
                let value: any = match[2];
                if (value === 'true') value = true;
                else if (value === 'false') value = false;
                else if (value.startsWith('[') && value.endsWith(']')) {
                    try { value = JSON.parse(value); } catch (e) { }
                }
                filters[key!] = value;
            }
        });
    }

    const request: SearchRequest = {
        global_query: q,
        scope,
        resources: [
            {
                name: domain as any,
                page,
                per_page,
                filters: Object.keys(filters).length > 0 ? filters : undefined
            }
        ]
    };

    const response = await unifiedSearch(request);

    // Unpack response: results[domain].data and total_hits
    const domainResult = response.results?.[domain];
    return {
        data: domainResult?.data || [],
        total: domainResult?.pagination?.total_hits || 0
    };
}

export interface TenantHierarchy {
    tenant: Tenant;
    users: { count: number; hits: User[] };
    roles: { count: number; hits: any[] };
    groups: { count: number; hits: any[] };
    clients: { count: number; hits: any[] };
}

export async function getTenantHierarchy(tenantId: string): Promise<TenantHierarchy> {
    const request: SearchRequest = {
        scope: { tenant_id: tenantId },
        global_query: '*',
        resources: [
            { name: 'tenants', filters: { id: tenantId }, per_page: 1 },
            { name: 'users', per_page: 5 },
            { name: 'roles', per_page: 5 },
            { name: 'groups', per_page: 5 },
            { name: 'clients', per_page: 5 }
        ]
    };

    const response = await unifiedSearch(request);

    // Map response keys
    const tenantData = response.results?.tenants?.data?.[0] || { id: tenantId, name: 'Unknown', is_active: false };
    const usersData = response.results?.users;
    const rolesData = response.results?.roles;
    const groupsData = response.results?.groups;
    const clientsData = response.results?.clients;

    return {
        tenant: tenantData as Tenant,
        users: { count: usersData?.pagination?.total_hits || 0, hits: (usersData?.data || []) as User[] },
        roles: { count: rolesData?.pagination?.total_hits || 0, hits: rolesData?.data || [] },
        groups: { count: groupsData?.pagination?.total_hits || 0, hits: groupsData?.data || [] },
        clients: { count: clientsData?.pagination?.total_hits || 0, hits: clientsData?.data || [] }
    };
}
