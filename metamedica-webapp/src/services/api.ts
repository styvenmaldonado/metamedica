import axios from 'axios';

// We will get the auth store dynamically inside the interceptor to break circular dependencies.

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
  withCredentials: true, // This is crucial for sending HttpOnly cookies
});

let isRefreshing = false;
// Queue of failed requests that are waiting for a new token.
let failedQueue: { resolve: (value?: unknown) => void; reject: (reason?: any) => void; }[] = [];

const processQueue = (error: Error | null) => {
  failedQueue.forEach(prom => {
    if (error) {
      prom.reject(error);
    } else {
      prom.resolve();
    }
  });
  failedQueue = [];
  failedQueue = [];
};

// Request Interceptor to add Bearer Token
api.interceptors.request.use(
  async (config) => {
    // Avoid circular dependency by importing dynamically if needed, 
    // OR assumed initialized if mainly running in components.
    // However, simplest way is to import store here if initialized.
    // Better: use the same pattern as response interceptor.

    // Note: Pinia stores are lazy. If api.ts is imported before main, ensure store is active.
    // Usually api calls happen after app mount.
    const { useAuthStore } = await import('@/stores/auth');
    const authStore = useAuthStore();

    const token = authStore.accessToken;
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor to handle expired access tokens
api.interceptors.response.use(
  (response) => {
    return response;
  },
  async (error) => {
    const originalRequest = error.config;

    // Check if the error is a 401 and we haven't already retried the request.
    // if the refresh token call itself fails with a 401.
    // It also excludes the auth callback path, as a 401 there should not trigger a refresh.
    if (
      error.response?.status === 401 &&
      !originalRequest._isAuthCheck && // Ignore initial auth check failures.
      originalRequest.url !== '/v1/token' &&
      originalRequest.url !== '/api/v1/auth/callback' &&
      !originalRequest._retry
    ) {

      // If a refresh is already in progress, queue subsequent failed requests.
      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject });
        }).then(() => {
          // When the refresh is done, retry the request. The browser will use the new cookie.
          return api(originalRequest);
        });
      }

      originalRequest._retry = true;
      isRefreshing = true;

      try {
        // Dynamically import the store to break the circular dependency loop.
        const { useAuthStore } = await import('@/stores/auth');
        const authStore = useAuthStore();
        const refreshSuccessful = await authStore.refreshTokenAction();

        if (refreshSuccessful) {
          // New tokens are in cookies, process the queue to retry waiting requests.
          processQueue(null);
          // Retry the original request that initiated the refresh.
          return api(originalRequest);
        } else {
          const refreshError = new Error("Session expired. Please log in again.");
          processQueue(refreshError);
          return Promise.reject(refreshError);
        }
      } finally {
        isRefreshing = false;
      }
    }

    return Promise.reject(error);
  }
);

// Global Error Interceptor (5xx or Network Errors)
api.interceptors.response.use(
  response => response,
  async (error) => {
    if (error.response && error.response.status >= 500) {
      // Dynamically import store
      const { useErrorStore } = await import('@/stores/error');
      const errorStore = useErrorStore();
      errorStore.reportError('Server Error: Something went wrong', error.response.status);
    } else if (error.code === 'ERR_NETWORK') {
      const { useErrorStore } = await import('@/stores/error');
      const errorStore = useErrorStore();
      errorStore.reportError('Network Error: Please check your connection');
    }
    return Promise.reject(error);
  }
);

export default api;
