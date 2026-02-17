import api from '@/services/api';
import type { User } from '@/types/api/search';

// Use strict DTOs for requests/responses

export interface CreateUserRequest {
    email: string;
    first_name: string;
    last_name: string;
    tenant_id: string;
    // Status is 'active' by default (PENDING_SETUP)
}

export interface UpdateUserProfileRequest {
    first_name?: string;
    last_name?: string;
}

export interface ChangeUserStatusRequest {
    is_enabled: boolean;
}

// Helper to get auth-aware absolute path
const getUrl = (path: string) => `${window.location.origin}${path}`;

export const UserApi = {
    async getUser(id: string): Promise<User> {
        const response = await api.get<User>(getUrl(`/v1/users/${id}`));
        return response.data;
    },

    async createUser(payload: CreateUserRequest): Promise<User> {
        const response = await api.post<User>(getUrl('/v1/users'), payload);
        return response.data;
    },

    async updateUser(id: string, payload: UpdateUserProfileRequest): Promise<void> {
        await api.put(getUrl(`/v1/users/${id}`), payload);
    },

    async deleteUser(id: string): Promise<void> {
        await api.delete(getUrl(`/v1/users/${id}`));
    },

    async changeStatus(id: string, isEnabled: boolean): Promise<void> {
        const payload: ChangeUserStatusRequest = { is_enabled: isEnabled };
        await api.put(getUrl(`/v1/users/${id}/status`), payload);
    },

    // MFA Methods
    async initiateMfaEnrollment(id: string): Promise<EnrollMfaResponse> {
        const response = await api.post<EnrollMfaResponse>(getUrl(`/v1/users/${id}/mfa/initiate-enrollment`));
        return response.data;
    },

    async completeMfaEnrollment(id: string, type: string, verification_code: string): Promise<void> {
        await api.post(getUrl(`/v1/users/${id}/mfa/complete-enrollment`), {
            type,
            verification_code
        });
    },

    async removeMfaFactor(id: string, type: string): Promise<void> {
        await api.delete(getUrl(`/v1/users/${id}/mfa/factors/${type}`));
    },

    // Password Reset
    async requestPasswordReset(email: string, tenant_id: string): Promise<void> {
        await api.post(getUrl('/v1/password/reset/request'), {
            email,
            tenant_id
        });
    },

    // ABAC
    async updateAbacRef(id: string, reference: string): Promise<void> {
        await api.put(getUrl(`/v1/users/${id}/abac-ref`), { reference });
    }
};

export interface EnrollMfaResponse {
    type: string;
    secret_key: string;
    qr_code_image_url: string;
    otp_provisioning_uri: string;
}
