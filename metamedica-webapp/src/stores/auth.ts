import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import api from '@/services/api';
import router from '@/router';

/**
 * Define the structure of the user object.
 */
interface User {
  id: string;
  name: string;
  email: string;
  first_name?: string;
  last_name?: string;
  roles: string[];
  access_token?: string;
  // Add other user properties as needed
}

const CACHE_KEY = 'user_session';

// Helper to read from sessionStorage
const readFromCache = (): User | null => {
  const cachedUser = sessionStorage.getItem(CACHE_KEY);
  if (cachedUser) {
    try {
      return JSON.parse(cachedUser);
    } catch (e) {
      // If parsing fails, the cache is corrupt, remove it.
      sessionStorage.removeItem(CACHE_KEY);
      return null;
    }
  }
  return null;
};

// Helper to write to sessionStorage
// Updated: Access Token is now in-memory only.
const writeToCache = (user: User | null) => {
  if (user) {
    sessionStorage.setItem(CACHE_KEY, JSON.stringify(user));
  } else {
    sessionStorage.removeItem(CACHE_KEY);
  }
};

export const useAuthStore = defineStore('auth', () => {
  // STATE
  // STATE
  const user = ref<User | null>(null);
  const accessToken = ref<string | null>(null); // In-memory storage only
  const isAuthLoading = ref(false); // True only during active session verification
  const sessionVerified = ref(false); // True once the initial session check is complete

  // GETTERS
  const isLoggedIn = computed(() => !!user.value);

  // ACTIONS

  /**
   * Synchronously loads user from cache. To be called once on app startup.
   * This provides an instant optimistic UI update.
   */
  function optimisticLoadFromCache() {
    const cachedUser = readFromCache();
    if (cachedUser) {
      user.value = cachedUser;
    }
  }

  /**
   * Promise to track active session verification to prevent duplicate requests.
   */
  let verifyPromise: Promise<void> | null = null;

  // Pre-emptive Refresh Constants
  const EXPIRY_KEY = 'session_expiry_hint';
  const TOKEN_LIFESPAN_MS = 15 * 60 * 1000; // 15 Minutes conservative estimate

  const updateExpiryHint = () => {
    localStorage.setItem(EXPIRY_KEY, (Date.now() + TOKEN_LIFESPAN_MS).toString());
  };

  interface IntrospectionResponse {
    active: boolean;
    scope?: string;
    client_id?: string;
    username?: string;
    exp?: number;
    roles?: string[]; // Custom extension just in case
  }

  function getToken(): string | null {
    // 1. Try In-Memory first (Highest priority & Security)
    if (accessToken.value) return accessToken.value;

    // 2. Fallback: Try 'access_token' cookie 
    // If the cookie is HttpOnly, we can't read it here.
    let value = `; ${document.cookie}`;
    let parts = value.split(`; access_token=`);
    if (parts.length === 2) return parts.pop()?.split(';').shift() || null;

    return null;
  }

  async function introspectToken() {
    try {
      const token = getToken();

      if (!token) {
        console.warn('[Auth] No token found for introspection. Roles may be incomplete.');
        return;
      }

      // Prepare Form Data URL Encoded
      const params = new URLSearchParams();
      params.append('token', token);
      params.append('token_type_hint', 'access_token');

      const introResponse = await api.post<IntrospectionResponse>('/v1/introspect', params, {
        baseURL: '', // Override global baseURL (/api) to correctly hit /v1/introspect
        headers: {
          'Content-Type': 'application/x-www-form-urlencoded'
        }
      });

      const data = introResponse.data;
      console.log('[Auth] Introspection Response:', data);

      if (data.active && user.value) {
        // Strategy: Use 'roles' if present, otherwise parse 'scope'
        let newRoles: string[] = [];

        if (data.roles) {
          newRoles = data.roles;
        } else if (data.scope) {
          // Assume scopes are space-separated strings that can act as roles
          // e.g. "super_admin read write"
          newRoles = data.scope.split(' ');
        }

        if (newRoles.length > 0) {
          user.value.roles = newRoles;
          writeToCache(user.value);
          console.log('[Auth] Roles updated from introspection:', newRoles);
        }
      } else if (!data.active) {
        console.warn('[Auth] Token introspection says inactive.');
      }
    } catch (error) {
      console.warn('[Auth] Introspection check failed', error);
    }
  }

  /**
   * Verifies the session with the backend. This is the single source of truth.
   * Handles concurrency: multiple calls return the same promise.
   */
  async function verifySession() {
    // If already verified, do nothing.
    if (sessionVerified.value) return;

    // If a verification is already in progress, return that promise.
    if (verifyPromise) return verifyPromise;

    isAuthLoading.value = true;

    verifyPromise = (async () => {
      try {
        // PRE-EMPTIVE REFRESH CHECK
        // If we don't have an access token in memory (e.g. page reload), we MUST try to refresh
        // to get a new one from the httpOnly cookie.
        if (!accessToken.value) {
          console.log('[Auth] No access token in memory. Attempting to refresh...');
          try {
            await refreshTokenAction();
          } catch {
            // If refresh fails, we continue. /session/me might fail or we might be logged out.
          }
        }

        const expiry = parseInt(localStorage.getItem(EXPIRY_KEY) || '0');
        if (expiry > 0 && Date.now() > expiry) {
          console.log('[Auth] Token likely expired (Hint). Pre-emptively refreshing...');
          try {
            await refreshTokenAction();
            // Note: refreshTokenAction updates the expiry on success
          } catch (ignored) {
            // If refresh fails, we continue to /session/me which will fail naturally or might work if hint was wrong.
          }
        }

        // Note: verifySession calls /api/v1/session/me.
        // If VITE_API_BASE_URL is /api, and axios baseURL is set to that,
        // then api.get('/v1/session/me') results in /api/v1/session/me.
        // But the previous code had api.get('/api/v1/session/me').
        // Combined with baseURL /api, this results in /api/api/v1/session/me.
        // Result: 404 (or 400 if server is confused).
        // FIX: Remove /api prefix here.
        const response = await api.get<User>('/v1/session/me');
        user.value = response.data;

        // Populate roles via introspection
        await introspectToken();

        writeToCache(user.value);
        updateExpiryHint(); // Session confirmed valid
      } catch (error) {
        // If the check fails for any reason, we are not logged in.
        user.value = null;
        writeToCache(null);
        localStorage.removeItem(EXPIRY_KEY);
      } finally {
        isAuthLoading.value = false;
        sessionVerified.value = true;
        verifyPromise = null;
      }
    })();

    return verifyPromise;
  }

  // --- PKCE Helpers ---
  function base64UrlEncode(str: ArrayBuffer | Uint8Array): string {
    return btoa(String.fromCharCode(...new Uint8Array(str)))
      .replace(/\+/g, '-')
      .replace(/\//g, '_')
      .replace(/=+$/, '');
  }

  async function generateCodeVerifier(): Promise<string> {
    const array = new Uint8Array(32);
    window.crypto.getRandomValues(array);
    return base64UrlEncode(array);
  }

  async function generateCodeChallenge(verifier: string): Promise<string> {
    const encoder = new TextEncoder();
    const data = encoder.encode(verifier);
    const digest = await window.crypto.subtle.digest('SHA-256', data);
    return base64UrlEncode(digest);
  }

  function generateState(): string {
    const array = new Uint8Array(16);
    window.crypto.getRandomValues(array);
    return base64UrlEncode(array);
  }

  // --- ACTIONS ---

  // Updated Login with PKCE
  const login = async () => {
    const state = generateState();
    const verifier = await generateCodeVerifier();
    const challenge = await generateCodeChallenge(verifier);

    // Store state and verifier for callback validation
    console.log('[Auth] Generating Login State:', state);
    sessionStorage.setItem('pkce_state', state);
    sessionStorage.setItem('pkce_verifier', verifier);

    // Construct Login URL
    // Use VITE_AUTH_URL from .env which should point to /authorize
    const authUrl = import.meta.env.VITE_AUTH_URL || '/authorize';

    // Construct absolute URL for window.location.assign
    // If it's relative (starts with /), prepend origin.
    const loginEndpoint = authUrl.startsWith('http')
      ? authUrl
      : `${window.location.origin}${authUrl}`;

    const loginUrl = new URL(loginEndpoint);
    loginUrl.searchParams.append('response_type', 'code');
    loginUrl.searchParams.append('client_id', import.meta.env.VITE_CLIENT_ID);
    loginUrl.searchParams.append('redirect_uri', import.meta.env.VITE_REDIRECT_URI);
    loginUrl.searchParams.append('scope', 'openid profile email offline_access');
    loginUrl.searchParams.append('state', state);
    loginUrl.searchParams.append('code_challenge', challenge);
    loginUrl.searchParams.append('code_challenge_method', 'S256');

    window.location.assign(loginUrl.toString());
  };

  async function handleAuthCallback(code: string, state: string): Promise<boolean> {
    isAuthLoading.value = true;
    try {
      // 1. Validate State
      const storedState = sessionStorage.getItem('pkce_state');
      const storedVerifier = sessionStorage.getItem('pkce_verifier');

      console.log('[Auth] Validating Callback State');
      console.log('[Auth] Received State:', state);
      console.log('[Auth] Stored State:', storedState);

      sessionStorage.removeItem('pkce_state');
      sessionStorage.removeItem('pkce_verifier');

      if (!storedState || state !== storedState) {
        throw new Error(`Invalid state parameter (CSRF protection). Received: ${state}, Stored: ${storedState}`);
      }

      if (!storedVerifier) {
        throw new Error('No PKCE verifier found');
      }

      // 2. Exchange Code for Tokens
      const formData = new URLSearchParams();
      formData.append('grant_type', 'authorization_code');
      formData.append('code', code);
      formData.append('code_verifier', storedVerifier);
      formData.append('client_id', import.meta.env.VITE_CLIENT_ID);
      formData.append('redirect_uri', import.meta.env.VITE_REDIRECT_URI);

      const tokenUrl = import.meta.env.VITE_TOKEN_URL || '/v1/token';
      const response = await api.post<{ access_token: string; active: boolean }>(tokenUrl, formData, {
        baseURL: '', // Override global baseURL (/api) to avoid double prefix
        headers: { 'Content-Type': 'application/x-www-form-urlencoded' }
      });

      console.log('[Auth] Token exchange successful', response.data);

      // 3. Process Response
      if (response.data.access_token) {
        accessToken.value = response.data.access_token;
      }

      // 4. Update User Profile
      console.log('[Auth] Fetching user profile...');
      const userData = await api.get<User>('/v1/session/me');
      user.value = userData.data;
      console.log('[Auth] User profile fetched', user.value);

      await introspectToken(); // Populate roles

      writeToCache(user.value);
      updateExpiryHint();
      sessionVerified.value = true;
      return true;

    } catch (error: any) {
      console.error('Error during auth callback:', error);
      if (error.response) {
        console.error('Response data:', error.response.data);
        console.error('Response status:', error.response.status);
      }
      user.value = null;
      writeToCache(null);
      localStorage.removeItem(EXPIRY_KEY);
      return false;
    } finally {
      isAuthLoading.value = false;
    }
  }

  const logout = async () => {
    user.value = null;
    accessToken.value = null;
    writeToCache(null);
    localStorage.removeItem(EXPIRY_KEY);

    try {
      // Revoke Refresh Token
      // Note: We don't have the refresh token string in JS (it's httpOnly), 
      // but if the endpoint reads the cookie, it works.
      // If it requires token in body, we can't send it unless we have it.
      // Guide says: "Cierre de Sesión Seguro. Llamar siempre a /v1/revoke"
      // If we only have access_token, we can revoke access_token? Or refresh_token?
      // Usually revocation is for the refresh token. 
      // If we can't read it, we rely on the backend to read the cookie.
      // Let's try sending access_token if possible, or just call it.

      // If strictly following standard revocation, we send `token`.
      // If we have access_token, send that.
      if (accessToken.value) {
        const params = new URLSearchParams();
        params.append('token', accessToken.value);
        // params.append('token_type_hint', 'access_token');
        await api.post('/v1/revoke', params, {
          headers: { 'Content-Type': 'application/x-www-form-urlencoded' }
        });
      }
    } catch (error) {
      console.error('Error during revocation', error);
    } finally {
      router.push('/');
    }
  };

  async function refreshTokenAction(): Promise<boolean> {
    try {
      // Refresh Token using Cookie
      const formData = new URLSearchParams();
      formData.append('grant_type', 'refresh_token');
      // "client_id" might be required depending on strictness
      formData.append('client_id', import.meta.env.VITE_CLIENT_ID);

      // Note: We do NOT append 'refresh_token' here because it's in the HttpOnly cookie.
      // The backend MUST be configured to look in the cookie for the grant if missing in body,
      // OR this call will fail if the backend strictly expects it in body.
      // However, the guide says: "Almacenamiento: Estrictamente en Cookie HttpOnly".
      // This implies the backend reads it from there.

      const tokenUrl = import.meta.env.VITE_TOKEN_URL || '/v1/token';
      const response = await api.post<{ access_token?: string }>(tokenUrl, formData, {
        baseURL: '', // Override global baseURL (/api)
        headers: { 'Content-Type': 'application/x-www-form-urlencoded' }
      });

      if (response.data.access_token) {
        accessToken.value = response.data.access_token;
        updateExpiryHint();
        return true;
      }
      return false;
    } catch (error) {
      console.error('Failed to refresh token.', error);
      user.value = null;
      writeToCache(null);
      localStorage.removeItem(EXPIRY_KEY);
      return false;
    }
  }

  function checkRole(requiredRoles: string[]): boolean {
    if (!user.value || !user.value.roles) return false;
    return requiredRoles.some(role => user.value!.roles.includes(role));
  }

  return {
    user,
    accessToken,
    isAuthLoading,
    sessionVerified,
    isLoggedIn,
    optimisticLoadFromCache,
    verifySession,
    login,
    logout,
    handleAuthCallback,
    refreshTokenAction,
    checkRole,
    introspectToken,
  };
});