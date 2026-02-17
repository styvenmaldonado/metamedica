// src/composables/useInactivityWorker.ts
import { useAuthStore } from '@/stores/auth';

/**
 * Creates a throttled function that only invokes `func` at most once per every `limit` milliseconds.
 * @param {Function} func The function to throttle.
 * @param {number} limit The amount of time to wait in milliseconds.
 * @returns {Function} Returns the new throttled function.
 */
function throttle(func: (...args: any[]) => void, limit: number): (...args: any[]) => void {
    let inThrottle: boolean;
    return function (this: any, ...args: any[]) {
        const context = this;
        if (!inThrottle) {
            func.apply(context, args);
            inThrottle = true;
            setTimeout(() => (inThrottle = false), limit);
        }
    };
}

// Keep worker instance and handler at the module level to ensure they are singletons.
let worker: Worker | null = null;
let activityHandler: ((event: Event) => void) | null = null;

export function useInactivityWorker() {
    const authStore = useAuthStore();

    const start = () => {
        // Prevent multiple workers.
        if (worker) return;

        // Vite specific syntax for instantiating a worker.
        worker = new Worker(new URL('../workers/inactivity.worker.js', import.meta.url), {
            type: 'module',
        });

        const throttledHandler = throttle(() => {
            if (worker) {
                worker.postMessage('RESET_TIMER');
            }
        }, 500);

        // Cast appropriately for event listener compatibility
        activityHandler = throttledHandler as unknown as (event: Event) => void;

        worker.onmessage = (event: MessageEvent) => {
            if (event.data === 'INACTIVITY_DETECTED') {
                // Execute the logout process.
                authStore.logout();
            }
        };

        window.addEventListener('mousemove', activityHandler);
        window.addEventListener('keypress', activityHandler);
        window.addEventListener('click', activityHandler);
        window.addEventListener('scroll', activityHandler);
    };

    const stop = () => {
        if (worker) {
            worker.postMessage('TERMINATE');
            worker.terminate(); // Ensure it's really dead? Or just trust the message
            worker = null;
        }
        if (activityHandler) {
            window.removeEventListener('mousemove', activityHandler);
            window.removeEventListener('keypress', activityHandler);
            window.removeEventListener('click', activityHandler);
            window.removeEventListener('scroll', activityHandler);
            activityHandler = null;
        }
    };

    return { start, stop };
}
