# real-time-forum

## Structure

real-time-forum/
│
├── main.go                 # Entry point, server setup, routing
├── go.mod
├── go.sum
│
├── frontend/
│   ├── index.html          # Single HTML file
│   ├── css/
│   │   └── style.css       # Main stylesheet
│   └── js/
│       ├── app.js          # Main application logic
│       ├── auth.js         # Authentication handling
│       ├── posts.js        # Posts and comments logic
│       ├── chat.js         # Private messages and chat
│       ├── websocket.js    # WebSocket connection management
│       └── ui.js           # UI manipulation and page switching
│
├── backend/
│   ├── models/
│   │   ├── user.go         # User model with validation methods
│   │   ├── post.go         # Post model
│   │   ├── comment.go      # Comment model
│   │   ├── message.go      # Private message model
│   │   ├── category.go     # Category model
│   │   └── session.go      # Session model
│   │
│   ├── handlers/
│   │   ├── auth.go         # Registration, login, logout handlers
│   │   ├── posts.go        # Post and comment HTTP handlers
│   │   ├── chat.go         # Private message HTTP handlers
│   │   └── websocket.go    # WebSocket HTTP handler
│   │
│   ├── database/
│   │   ├── database.go     # Database connection and setup
│   │   └── queries.go      # All SQL queries and migrations
│   │
│   └── websocket/
│       ├── hub.go          # WebSocket hub management
│       ├── client.go       # Client connection
│       └── messages.go     # WebSocket message handling
│
├── database/
│   └── forum.db           # SQLite database file (gitignored)
│
├── .gitignore
└── README.md