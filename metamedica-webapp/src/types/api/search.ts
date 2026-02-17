export type ResourceName = 'tenants' | 'users' | 'roles' | 'groups' | 'clients';

export interface ResourceQuery {
    /** "tenants" | "users" | "roles" | "groups" | "clients" */
    name: ResourceName;

    /** "list" returns data, "facet" returns counts only */
    mode?: 'list' | 'facet';

    /** Overrides global_query for this resource */
    q?: string;

    /** 
     * Specific filters. Keys must match snake_case fields.
     * e.g. { "is_active": true, "role_ids": ["..."] }
     */
    filters?: Record<string, string | number | boolean | string[]>;

    /** Pagination */
    page?: number;     // Default: 1
    per_page?: number; // Default: 20

    /** Optimization: request only specific fields */
    fields?: string[];
}

export interface SearchRequest {
    /** Global search term (optional) */
    global_query?: string;

    /** Optional scope to filter entirely by a Tenant */
    scope?: {
        tenant_id?: string;
    };
    /** List of resources to search */
    resources: ResourceQuery[];
}

export interface FacetValue {
    value: string;
    count: number;
}

export interface SearchResult<T> {
    /** Array of found items */
    data: T[];

    pagination: {
        page: number;
        per_page: number;
        total_hits: number;
        total_pages: number;
    };

    /** Facets for filters (if requested) */
    facets: Record<string, FacetValue[]>;
}

export interface SearchResponse {
    meta: {
        processing_time_ms: number;
        global_query: string;
    };
    /** 
     * Map of results. Key matches 'name' sent in ResourceQuery.
     */
    results: Record<string, SearchResult<any>>;
}

// --- Domain Models (snake_case) ---

export interface Tenant {
    id: string;
    name: string;
    is_active: boolean;

    security_config?: {
        mfa_enforcement_status: 'OFF' | 'OPTIONAL' | 'REQUIRED';
        token_ttl_seconds: number;
    };

    fhir_config?: {
        fhir_base_url: string;
    };
}

export interface User {
    id: string;
    email: string;
    first_name: string;
    last_name: string;
    is_enabled: boolean;
    is_super_admin: boolean;
    is_email_verified: boolean;
    tenant_id: string;
    image?: string;
    status: string;
    mfa_enabled: boolean;
    fhir_user_reference?: string;
    primary_org_unit_reference?: string;
    role_ids?: string[];
    group_ids?: string[];
    last_login_at?: string;
    created_at: string;
    updated_at: string;
}
