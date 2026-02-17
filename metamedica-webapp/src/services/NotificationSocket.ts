type MessageHandler = (data: any) => void;
type StatusHandler = (isConnected: boolean) => void;

export class NotificationSocket {
    private static instance: NotificationSocket;
    private ws: WebSocket | null = null;
    private url: string;
    private reconnectAttempts = 0;
    private maxReconnectAttempts = 5;
    private baseReconnectDelay = 1000;
    private messageHandlers: Set<MessageHandler> = new Set();
    private statusHandlers: Set<StatusHandler> = new Set();
    private isExplicitClose = false;

    private constructor() {
        this.url = import.meta.env.VITE_WS_URL as string;
    }

    static getInstance(): NotificationSocket {
        if (!NotificationSocket.instance) {
            NotificationSocket.instance = new NotificationSocket();
        }
        return NotificationSocket.instance;
    }

    connect(token: string) {
        if (this.ws?.readyState === WebSocket.OPEN || this.ws?.readyState === WebSocket.CONNECTING) return;

        this.isExplicitClose = false;
        // Protocol 1.B: Token as URL param
        const fullUrl = `${this.url}?token=${token}`;
        console.log(`NotificationSocket: Connecting to ${this.url}`); // Don't log full URL with token

        try {
            this.ws = new WebSocket(fullUrl);

            this.ws.onopen = () => {
                console.log('NotificationSocket: Connected');
                this.reconnectAttempts = 0;
                this.notifyStatus(true);
            };

            this.ws.onmessage = (event) => {
                try {
                    const data = JSON.parse(event.data);
                    this.notifyMessage(data);
                } catch (e) {
                    console.error('NotificationSocket: Failed to parse message', e);
                }
            };

            this.ws.onclose = (event) => {
                console.log(`NotificationSocket: Disconnected (Code: ${event.code})`);
                this.notifyStatus(false);

                // 1008 Policy Violation usually means Auth failed.
                if (event.code === 1008) {
                    console.error('NotificationSocket: Auth failed. Stopping reconnect.');
                    return;
                }

                if (!this.isExplicitClose) {
                    this.handleReconnect(token);
                }
            };

            this.ws.onerror = (error) => {
                console.error('NotificationSocket: Error', error);
            };

        } catch (e) {
            console.error('NotificationSocket: Connection failed', e);
            this.handleReconnect(token);
        }
    }

    disconnect() {
        this.isExplicitClose = true;
        if (this.ws) {
            this.ws.close();
            this.ws = null;
        }
    }

    onMessage(handler: MessageHandler) {
        this.messageHandlers.add(handler);
        return () => this.messageHandlers.delete(handler);
    }

    onStatusChange(handler: StatusHandler) {
        this.statusHandlers.add(handler);
        return () => this.statusHandlers.delete(handler);
    }

    private notifyMessage(data: any) {
        this.messageHandlers.forEach(handler => handler(data));
    }

    private notifyStatus(isConnected: boolean) {
        this.statusHandlers.forEach(handler => handler(isConnected));
    }

    private handleReconnect(token: string) {
        if (this.reconnectAttempts >= this.maxReconnectAttempts) {
            console.warn('NotificationSocket: Max reconnect attempts reached');
            return;
        }

        const delay = this.baseReconnectDelay * Math.pow(2, this.reconnectAttempts);
        console.log(`NotificationSocket: Reconnecting in ${delay}ms...`);

        setTimeout(() => {
            this.reconnectAttempts++;
            this.connect(token);
        }, delay);
    }
}

export const notificationSocket = NotificationSocket.getInstance();
