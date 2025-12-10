class WebSocketClient {
    constructor() {
        this.ws = null;
        this.reconnectAttempts = 0;
        this.maxReconnectAttempts = 5;
        this.reconnectDelay = 1000;
        this.messageHandlers = new Map();
    }

    connect() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/ws`;
        
        this.ws = new WebSocket(wsUrl);

        this.ws.onopen = () => {
            this.reconnectAttempts = 0;
            this.onConnectionChange(true);
        };

        this.ws.onmessage = (event) => {
            try {
                const messages = event.data.split('\n').filter(m => m.trim());
                messages.forEach(msgStr => {
                    const message = JSON.parse(msgStr);
                    this.handleMessage(message);
                });
            } catch (error) {
                console.error('Error parsing message:', error);
            }
        };

        this.ws.onerror = (error) => {
            console.error('WebSocket error:', error);
        };

        this.ws.onclose = () => {
            this.onConnectionChange(false);
            this.attemptReconnect();
        };
    }

    attemptReconnect() {
        if (this.reconnectAttempts < this.maxReconnectAttempts) {
            this.reconnectAttempts++;
            const delay = this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1);
            setTimeout(() => this.connect(), delay);
        } else {
            console.error('Max reconnection attempts reached');
        }
    }

    send(message) {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            const msgString = JSON.stringify(message);
            this.ws.send(msgString);
        } else {
            console.error('WebSocket is not connected. ReadyState:', this.ws?.readyState);
        }
    }

    sendMessage(receiverId, content) {
        const message = {
            type: 'chat_message',
            receiver_id: receiverId,
            content: content,
            timestamp: new Date().toISOString()
        };
        this.send(message);
    }

    sendTypingIndicator(receiverId) {
        this.send({
            type: 'typing',
            receiver_id: receiverId
        });
    }

    markMessagesAsRead(senderId) {
        this.send({
            type: 'mark_read',
            sender_id: senderId,
            receiver_id: null // Will be set on server from session
        });
    }

    on(messageType, handler) {
        if (!this.messageHandlers.has(messageType)) {
            this.messageHandlers.set(messageType, []);
        }
        this.messageHandlers.get(messageType).push(handler);
    }

    off(messageType, handler) {
        if (this.messageHandlers.has(messageType)) {
            const handlers = this.messageHandlers.get(messageType);
            const index = handlers.indexOf(handler);
            if (index > -1) {
                handlers.splice(index, 1);
            }
        }
    }

    handleMessage(message) {
        const handlers = this.messageHandlers.get(message.type);
        if (handlers) {
            handlers.forEach(handler => handler(message));
        } else {
            console.warn('No handlers registered for message type:', message.type);
        }
    }

    onConnectionChange(isConnected) {
        const handlers = this.messageHandlers.get('connection_change');
        if (handlers) {
            handlers.forEach(handler => handler(isConnected));
        }
    }

    disconnect() {
        if (this.ws) {
            this.ws.close();
            this.ws = null;
        }
    }

    isConnected() {
        return this.ws && this.ws.readyState === WebSocket.OPEN;
    }
}

// Export singleton instance
const wsClient = new WebSocketClient();