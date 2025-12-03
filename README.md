# real-time-forum

# Project Files Structure:

```
real-time-forum/
│
├── main.go
├── go.mod
├── go.sum
│
├── frontend/
│   ├── index.html
│   ├── css/
│   │   └── style.css
│   └── js/
│       ├── app.js
│       ├── auth.js
│       ├── posts.js
│       ├── chat.js
│       ├── websocket.js
│       └── ui.js
│
├── backend/
│   ├── models/
│   │   ├── user.go
│   │   ├── post.go
│   │   ├── comment.go
│   │   ├── message.go
│   │   ├── category.go
│   │   └── session.go
│   │
│   ├── handlers/
│   │   ├── auth.go
│   │   ├── posts.go
│   │   ├── chat.go
│   │   └── websocket.go
│   │
│   ├── database/
│   │   ├── database.go
│   │   └── queries.go
│   │
│   └── websocket/
│       ├── hub.go
│       ├── client.go
│       └── messages.go
│
├── database/
│   └── forum.db
│
├── .gitignore
└── README.md
```