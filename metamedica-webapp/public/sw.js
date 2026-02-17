/// <reference lib="webworker" />

self.addEventListener('push', (event) => {
    console.log('[Service Worker] Push Received.');
    console.log(`[Service Worker] Push had this data: "${event.data.text()}"`);

    let data = { title: 'New Notification', body: 'You have a new message!', url: '/' };

    try {
        const payload = event.data.json();
        data = {
            title: payload.title || 'New Notification',
            body: payload.body || 'You have a new message!',
            url: payload.url || '/'
        };
    } catch (e) {
        console.error('Error parsing push data', e);
    }

    const title = data.title;
    const options = {
        body: data.body,
        icon: '/pwa-192x192.png', // Ensure this icon exists or use a default
        badge: '/badge.png',       // Android small icon
        data: {
            url: data.url
        }
    };

    event.waitUntil(self.registration.showNotification(title, options));
});

self.addEventListener('notificationclick', (event) => {
    console.log('[Service Worker] Notification click Received.');

    event.notification.close();

    event.waitUntil(
        clients.matchAll({ type: 'window', includeUncontrolled: true }).then((windowClients) => {
            // Check if there is already a window open with this URL
            for (let i = 0; i < windowClients.length; i++) {
                const client = windowClients[i];
                if (client.url === event.notification.data.url && 'focus' in client) {
                    return client.focus();
                }
            }
            // If not, open a new window
            if (clients.openWindow) {
                return clients.openWindow(event.notification.data.url);
            }
        })
    );
});
