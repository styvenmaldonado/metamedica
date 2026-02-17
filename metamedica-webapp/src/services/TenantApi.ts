import api from '@/services/api';

// --- Interfaces ---

export interface TenantSecurityConfig {
    token_ttl_seconds: number;
    mfa_enforcement_status: 'OFF' | 'OPTIONAL' | 'REQUIRED';
    password_complexity_regex: string;
}

export interface TenantFhirConfig {
    fhir_base_url: string;
}

export interface Tenant {
    id: string;
    doc_type: string;
    name: string;
    is_active: boolean;
    security_config: TenantSecurityConfig;
    fhir_config: TenantFhirConfig;
    client_ids_registered: string[];
    updated_at: string;
}

// Request Payloads

export interface CreateTenantRequest {
    name: string;
    is_active: boolean;
    security_config: TenantSecurityConfig;
    fhir_config: TenantFhirConfig;
}

export interface UpdateTenantPolicyRequest {
    name?: string;
    fhir_base_url?: string;
    token_ttl_seconds?: number;
    password_complexity_regex?: string;
    mfa_enforcement_status?: 'OFF' | 'OPTIONAL' | 'REQUIRED';
}

export interface ChangeTenantStatusRequest {
    is_active: boolean;
}

// --- API Service ---

export const TenantApi = {
    // 2.1. List Tenants (Assuming list endpoint exists or mocking it for now)
    async listTenants(): Promise<Tenant[]> {
        try {
            const response = await api.get<Tenant[]>('/v1/tenants', { baseURL: '' });
            return response.data;
        } catch (e) {
            console.warn("List tenants failed or not implemented, returning empty list mock.");
            return [];
        }
    },

    // 2.1. Provision (Create)
    async createTenant(payload: CreateTenantRequest): Promise<Tenant> {
        const response = await api.post<Tenant>('/v1/tenants', payload, { baseURL: '' });
        return response.data;
    },

    // 2.2. Get Detail
    async getTenant(id: string): Promise<Tenant> {
        const response = await api.get<Tenant>(`/v1/tenants/${id}`, { baseURL: '' });
        return response.data;
    },

    // 2.3. Delete
    async deleteTenant(id: string): Promise<void> {
        await api.delete(`/v1/tenants/${id}`, { baseURL: '' });
    },

    // 2.4. Update Policy
    async updatePolicy(id: string, payload: UpdateTenantPolicyRequest): Promise<void> {
        await api.patch(`/v1/tenants/${id}/policy`, payload, { baseURL: '' });
    },

    // 2.5. Change Status
    async changeStatus(id: string, isActive: boolean): Promise<void> {
        const payload: ChangeTenantStatusRequest = { is_active: isActive };
        await api.put(`/v1/tenants/${id}/status`, payload, { baseURL: '' });
    }
};
