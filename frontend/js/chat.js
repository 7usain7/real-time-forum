class ChatManager {
    constructor() {
        this.conversations = [];
        this.filteredConversations = [];
        this.currentChatUser = null;
        this.messages = [];
        this.messageOffset = 0;
        this.isLoadingMore = false;
        this.hasMoreMessages = true;
        this.typingTimeout = null;
        this.isInitialized = false;
    }

    async initialize() {
        if (this.isInitialized) return;
        
        this.setupWebSocketHandlers();
        this.initializeEventListeners();
        
        // Connect WebSocket
        wsClient.connect();
        
        // Load conversations
        await this.loadConversations();
        this.filteredConversations = this.conversations;
        
        this.isInitialized = true;
    }

    setupWebSocketHandlers() {
        
        wsClient.on('chat_message', (message) => {
            this.handleIncomingMessage(message);
        });

        wsClient.on('message_sent', (message) => {
            this.handleMessageSent(message);
        });

        wsClient.on('typing', (message) => {
            this.handleTypingIndicator(message);
        });

        wsClient.on('user_status', (message) => {
            this.handleUserStatusChange(message.data);
        });

        wsClient.on('connection_change', (isConnected) => {
            this.updateConnectionStatus(isConnected);
        });
        
    }

    async loadConversations() {
        try {
            const response = await fetch('/api/conversations');
            
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }
            
            this.conversations = await response.json();
            this.renderConversations(this.conversations);
        } catch (error) {
            console.error('Error loading conversations:', error);
            this.showError('Failed to load conversations');
        }
    }

    renderConversations(conversations) {
        const container = document.getElementById('conversations-list');
        if (!container) {
            console.error('conversations-list element not found!');
            return;
        }

        if (conversations) {
            if (conversations.length === 0) {
                container.innerHTML = `
                    <div class="no-users-message">
                        <h4>No conversations yet</h4>
                        <p>Start chatting with other users!</p>
                    </div>
                `;
                return;
            } else {
                container.innerHTML = conversations.map(conv => `
                    <div class="user-item ${this.currentChatUser && conv.user_id === this.currentChatUser.user_id ? 'active' : ''}
                                          ${conv.unread_count > 0 ? 'unread' : ''}" 
                        data-user-id="${conv.user_id}"
                        onclick="chatManager.openChat(${conv.user_id}, '${this.escapeHtml(conv.username)}')">
                        <div class="user-avatar">
                            <div class="status-indicator ${conv.is_online ? 'online' : 'offline'}"></div>
                            <span class="avatar-text">${conv.username.charAt(0).toUpperCase()}</span>
                        </div>
                        <div class="user-info">
                            <div class="user-info-header">
                                <span class="user-name">${this.escapeHtml(conv.username)}</span>
                                <span class="last-message-time">${this.formatTime(conv.last_message_at)}</span>
                            </div>
                            <div class="user-preview">
                                <span class="last-message">${this.escapeHtml(conv.last_message) || 'No messages yet'}</span>
                                ${conv.unread_count > 0 ? `<span class="unread-badge">${conv.unread_count}</span>` : ''}
                            </div>
                        </div>
                    </div>
                `).join('');
            }
        }   
    }

    async openChat(userId, username) {
        
        this.currentChatUser = { user_id: userId, username: username };
        this.messages = [];
        this.messageOffset = 0;
        this.hasMoreMessages = true;

        // Hide empty state, show active chat
        const emptyState = document.getElementById('chat-empty-state');
        const activeContent = document.getElementById('chat-active-content');
        
        if (emptyState) emptyState.style.display = 'none';
        if (activeContent) activeContent.style.display = 'flex';

        // Update chat header
        const headerName = document.getElementById('chat-header-name');
        const headerAvatar = document.getElementById('chat-header-avatar');
        const headerStatus = document.getElementById('chat-header-status');
        const sendBtn = document.getElementById('send-button');
        
        if (headerName) headerName.textContent = username;
        if (headerAvatar) headerAvatar.textContent = username.charAt(0).toUpperCase();
        if (headerStatus) {
        const user = this.conversations.find(conv => conv.user_id === userId);
        
            if (user) {
                if (!user.is_online) {
                    headerStatus.classList.add('offline');
                    headerStatus.textContent = "Offline";
                    sendBtn.disabled = true;
                } else {
                    headerStatus.classList.remove('offline');
                    headerStatus.textContent = "Online";
                    sendBtn.disabled = false;
                }
            }
        }

        // Add mobile active class
        const chatContainer = document.querySelector('.chat-container');
        if (chatContainer) chatContainer.classList.add('chat-active');

        // Mark messages as read
        wsClient.markMessagesAsRead(userId);

        // Load messages
        await this.loadMessages();
        
        // Update conversation list
        this.renderConversations(this.filteredConversations);
        this.loadConversations();
    }

    async loadMessages(isLoadingMore = false) {
        if (!this.currentChatUser || this.isLoadingMore || (!this.hasMoreMessages && isLoadingMore)) {
            return;
        }

        this.isLoadingMore = true;
        
        try {
            const response = await fetch(
                `/api/messages?user_id=${this.currentChatUser.user_id}&offset=${this.messageOffset}`
            );
            
            if (!response.ok) throw new Error('Failed to load messages');
            
            const newMessages = await response.json();
            
            if (newMessages.length < 10) {
                this.hasMoreMessages = false;
            }

            if (isLoadingMore) {
                this.messages = [...newMessages, ...this.messages];
            } else {
                this.messages = newMessages;
            }

            this.messageOffset += newMessages.length;
            this.renderMessages(!isLoadingMore);
        } catch (error) {
            console.error('Error loading messages:', error);
        } finally {
            this.isLoadingMore = false;
        }
    }

    renderMessages(scrollToBottom = true) {
        const container = document.getElementById('messages-container');
        if (!container) {
            console.error('messages-container element not found!');
            return;
        }

        const previousScrollHeight = container.scrollHeight;

        if (this.messages.length === 0) {
            container.innerHTML = '<div class="no-users-message"><p>No messages yet. Start the conversation!</p></div>';
            return;
        }

        // Get current user ID from the first message (we need to know who "we" are)
        // Messages sent by us have sender_id = current user
        // We determine this by checking against currentChatUser
        const currentUserId = this.messages.find(m => m.receiver_id === this.currentChatUser?.user_id)?.sender_id || 
                             this.messages.find(m => m.sender_id !== this.currentChatUser?.user_id)?.receiver_id;

        container.innerHTML = this.messages.map(msg => {
            // If the sender is the current chat user, it's a message FROM them (message-other)
            // If the sender is NOT the current chat user, it's a message FROM us (message-own)
            const isOwn = msg.sender_id !== this.currentChatUser?.user_id;
            
            return `
                <div class="message ${isOwn ? 'message-own' : 'message-other'}">
                    <div class="message-content">
                        <div class="message-bubble">
                            <div class="message-header">
                                <span class="message-sender">${this.escapeHtml(msg.sender_name)}</span>
                            </div>
                            <div class="message-text">${this.escapeHtml(msg.content)}</div>
                            <div class="message-time">${this.formatMessageTime(msg.created_at)}</div>
                        </div>
                    </div>
                </div>
            `;
        }).join('');
        //                             <div class="seen">${msg.is_read}</div> for next time

        if (scrollToBottom) {
            container.scrollTop = container.scrollHeight;
        } else {
            // Maintain scroll position when loading more messages
            container.scrollTop = container.scrollHeight - previousScrollHeight;
        }
        
    }

    sendMessage() {
        const input = document.getElementById('message-input');
        const content = input.value.trim();

        if (!content || !this.currentChatUser) return;

        const user = this.conversations.find(conv => conv.user_id === this.currentChatUser.user_id);
        if (user && !user.is_online) {
            console.log("offline");
            const maxLengthEl = document.getElementById("max-length");
            if (maxLengthEl) {
                maxLengthEl.textContent = "Cannot send message. User is offline.";
                maxLengthEl.style.display = "flex";
            }

            setTimeout(() => {
                maxLengthEl.style.display = "none";
            }, 5000);
            return;
        }

        const maxLength = 8192;
        if (content.length > maxLength) {
            const maxLengthEl = document.getElementById("max-length");
            if (maxLengthEl) {
                maxLengthEl.textContent = "Maximum message length reached";
                maxLengthEl.style.display = "flex";
            }

            setTimeout(() => {
                maxLengthEl.style.display = "none";
            }, 5000);
            return;
        }

        wsClient.sendMessage(this.currentChatUser.user_id, content);
        input.value = '';
    }

    handleIncomingMessage(message) {
        
        // If message is from current chat user, add it to messages
        if (this.currentChatUser && message.sender_id === this.currentChatUser.user_id) {
            const newMessage = {
                id: message.data.id,
                sender_id: message.sender_id,
                sender_name: message.data.sender_name,
                receiver_id: message.receiver_id,
                content: message.content,
                created_at: message.timestamp,
                is_read: false
            };
            
            this.messages.push(newMessage);
            this.renderMessages(true);
            
            // Mark as read
            wsClient.markMessagesAsRead(message.sender_id);
            
            const indicator = document.getElementById('typing-indicator');
            indicator.style.display = "none";
            
            const conv = this.conversations.find(c => c.user_id === message.sender_id);
            if (conv) {
                this.openChat(conv.user_id, conv.username);
            }
        } else {
            this.loadConversations();
        }
    }

    handleMessageSent(message) {
        const maxLength = document.getElementById("max-length");
        if (message.content.length > 8192) {
            maxLength.textContent = "Maximum message length reached";
            maxLength.style.display = "flex"
            return;
        } else {
            maxLength.style.display = "none";
        }

        if (this.currentChatUser && message.sender_id) {
            const newMessage = {
                id: message.data.id,
                sender_id: message.sender_id,
                sender_name: message.data.sender_name,
                receiver_id: message.receiver_id,
                content: message.content,
                created_at: message.timestamp,
                is_read: false
            };
            
            this.messages.push(newMessage);
            this.renderMessages(true);
        }

        // Update conversations list
        this.loadConversations();
    }

    handleTypingIndicator(message) {
        if (this.currentChatUser && message.sender_id === this.currentChatUser.user_id) {
            this.showTypingIndicator();
        }
    }

    showTypingIndicator() {
        const indicator = document.getElementById('typing-indicator');
        if (indicator) {
            indicator.style.display = 'block';
            clearTimeout(this.typingTimeout);
            this.typingTimeout = setTimeout(() => {
                indicator.style.display = 'none';
            }, 5000);
        }
    }

    handleUserStatusChange(data) {
        const conv = this.conversations.find(c => c.user_id === data.user_id);
        if (conv) {
            conv.is_online = data.is_online;
            this.renderConversations(this.filteredConversations);
        }
        
        if (this.currentChatUser && this.currentChatUser.user_id === data.user_id) {
            const headerStatus = document.getElementById('chat-header-status');
            const sendBtn = document.getElementById('send-button');
            
            if (headerStatus) {
                if (data.is_online) {
                    headerStatus.classList.remove('offline');
                    headerStatus.textContent = "Online";
                    const textarea = document.getElementById('message-input');
                    if (textarea && textarea.value.length <= 8192) {
                        sendBtn.disabled = false;
                    }
                } else {
                    headerStatus.classList.add('offline');
                    headerStatus.textContent = "Offline";
                    sendBtn.disabled = true;
                }
            }
        }
    }

    initializeEventListeners() {
        // Message input
        const input = document.getElementById('message-input');
        if (input) {
            input.addEventListener('keypress', (e) => {
                if (e.key === 'Enter' && !e.shiftKey) {
                    e.preventDefault();
                    this.sendMessage();
                }
            });

            // Typing indicator with debounce
            let typingTimer;
            input.addEventListener('input', () => {
                clearTimeout(typingTimer);
                typingTimer = setTimeout(() => {
                    if (this.currentChatUser && input.value.trim()) {
                        wsClient.sendTypingIndicator(this.currentChatUser.user_id);
                    }
                }, 700);
            });
        }

        // Send button
        const sendBtn = document.getElementById('send-button');
        if (sendBtn) {
            sendBtn.addEventListener('click', () => this.sendMessage());
        }

        // Scroll to load more messages with debounce
        const messagesContainer = document.getElementById('messages-container');
        if (messagesContainer) {
            let scrollTimer;
            messagesContainer.addEventListener('scroll', () => {
                clearTimeout(scrollTimer);
                scrollTimer = setTimeout(() => {
                    if (messagesContainer.scrollTop < 100 && this.hasMoreMessages) {
                        this.loadMessages(true);
                    }
                }, 400);
            });
        }

        this.characterCount();

        // const chatContainer = document.getElementById('chat-container');
        // if (chatContainer) {
        //     chatContainer.addEventListener('click', async () =>{

        //     });
        // }
    }

    showAll() {
        this.filteredConversations = this.conversations;
        this.loadConversations();
    }

    showOnline() {
        this.filteredConversations = this.conversations.filter(convo => convo.is_online);
        this.renderConversations(this.filteredConversations);

    }

    showOffline() {
        this.filteredConversations = this.conversations.filter(convo => !convo.is_online);
        this.renderConversations(this.filteredConversations); 
    }

    updateConnectionStatus(isConnected) {
        const statusEl = document.getElementById('connection-status');
        if (statusEl) {
            if (isConnected) {
                statusEl.textContent = 'Connected';
                statusEl.className = 'connection-status connected';
            } else {
                statusEl.textContent = 'Disconnected';
                statusEl.className = 'connection-status disconnected';
            }
        }
    }

    showError(message) {
        console.error('Chat error:', message);
    }

    formatTime(timestamp) {
        const date = new Date(timestamp);
        const now = new Date();
        const diff = now - date;

        if (diff < 60000) return 'Just now';
        if (diff < 3600000) return `${Math.floor(diff / 60000)}m ago`;
        if (diff < 86400000) return `${Math.floor(diff / 3600000)}h ago`;
        
        let formattedDate = date.toLocaleDateString();
        if (formattedDate === "01/01/1970" || formattedDate === "1/1/1970") {
            return "";
        }
        return formattedDate;
    }

    formatMessageTime(timestamp) {
        const date = new Date(timestamp);
        return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    }

    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }

    characterCount(){
        const textarea = document.getElementById('message-input');
        const counter = document.getElementById('current-char-count');
        const send = document.getElementById("send-button");
        
        textarea.addEventListener('input', () => {
            counter.textContent = textarea.value.length;
            
            // Check if current user is offline
            const isUserOffline = this.currentChatUser && 
                this.conversations.find(conv => conv.user_id === this.currentChatUser.user_id && !conv.is_online);
            

            if (textarea.value.length > 8192) {
                counter.style.color = "red";
                send.disabled = true;
            } else if (textarea.value.length > 7000) {
                counter.style.color = "orange";
                send.disabled = false;
            } else {
                counter.style.color = "green";
                send.disabled = false;
            }
            
            if (isUserOffline) {
                send.disabled = true;
            }
        });

        textarea.addEventListener('keydown', (e) => {
            const isUserOffline = this.currentChatUser && 
                this.conversations.find(conv => conv.user_id === this.currentChatUser.user_id && !conv.is_online);
                
            if (e.key === 'Enter' && !e.shiftKey && (textarea.value.length > 8192 || textarea.value.trim().length === 0 || isUserOffline)) {
                e.preventDefault();
            } else if (e.key === 'Enter' && !e.shiftKey && (textarea.value.length <= 8192)) {
                counter.textContent = 0;
            }
        });

        send.addEventListener('click', () => {
            counter.textContent = 0;
            textarea.value = '';
        });
    }
}

// Initialize chat manager
const chatManager = new ChatManager();

// Helper function for mobile back button
function closeMobileChat() {
    const chatContainer = document.querySelector('.chat-container');
    if (chatContainer) {
        chatContainer.classList.remove('chat-active');
    }
}

// Initialize chat when the chat page is shown
window.initializeChatIfNeeded = function() {
    if (!chatManager.isInitialized) {
        chatManager.initialize();
    }
};
