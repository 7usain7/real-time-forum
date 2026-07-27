# Real-Time Forum

Go backend with vanilla JavaScript frontend. Features: session-based auth, posts with categories/comments/votes, and WebSocket chat.

## How the App Works

### 1. Login and Signup Authentication

**Registration:**

```
- Frontend: POST
- checks input constraints
- database verifies username/email availability
- uses bcrypt to hash password
- database inserts user into SQLite database
- Returns 400 for validation errors, 409 for duplicates, 303 redirect on success
```

**Login:**

```
- Frontend: POST /login with username/email + password
- Accepts both JSON and form data
- Database query checks username OR email (case-insensitive)
- verifies bcrypt hash
- creates UUID session
- database stores session with 24h expiration
- Sets HTTP-only session_id cookie
```

### 2. Posts Creation and Post Fetching and Sorting

**Creating Posts:**

```
- Frontend: POST with JSON body
- Validates authentication
- Validates title (max 128), content (max 512), categories (min 1)
```

**Fetching Posts:**

```
- Frontend: GET
- Query joins posts, users, categories, comments, votes tables
- Supports filters: category_id, created_by (user), voted_by (user)
- Returns JSON array with post + metadata (author, categories, vote_count, comment_count)
```

**Voting:**

```
- Frontend: POST
- Checks if user already voted: UPDATE if exists, INSERT if new
- Database stores vote in votes table (user_id, post_id, vote_type)
- One vote per user per post enforced by database constraint
```

**Comments:**

```
- Frontend: POST with post_id + content
- Validates content length (max 512 characters)
- database inserts with user_id, post_id, timestamp
- Returns 400 for validation errors, 200 with comment data on success
```

### 3. Direct Message Chats

**WebSocket Setup:**

```
- Frontend: Connect to ws://localhost:7777/ws
- Backend validates session_id cookie before upgrade
- ws.Upgrader.Upgrade() switches from HTTP to WebSocket protocol
- websocket.NewClient() creates client instance with user_id
```

**Sending Messages:**

```
- Frontend: wsClient.sendMessage(receiver_id, content)
- WebSocket message type: "chat_message"
- Backend validates message length ≤ 8192 characters
- Database inserts into messages table
```

**Receiving Messages:**

```
- WebSocket continuously reads messages via conn.ReadMessage()
- Frontend wsClient.on('chat_message') handler updates UI
```

**Conversation List:**

```
- Frontend: GET
- hub.IsUserOnline(user_id) checks if user has active WebSocket
- Returns JSON array sorted by last message timestamp
- Frontend renders with online/offline indicator
```

**Read Receipts:**

```
- Frontend: marks messages as read when opening chat
- WebSocket message type: "mark_read"
- Database runs UPDATE messages
- Clears unread badge in conversation list
```

**Typing Indicator:**

```
- Frontend: Hase input event listener
- Debounced with 700ms timeout
- WebSocket forwards to receiver
- Frontend shows "typing..." for 10 seconds max
- Auto-hides when message received
```

**Online Status:**

```
- hub.Register adds user to clients map, broadcasts "user_status"
- hub.unregister removes user from map, broadcasts is_online=false
- All connected clients receive status updates
- Frontend updates status indicator dot (green/gray)
```

## How To Run:

- cd to project home directory then in terminal run:
- `go run .`

## Project Files Structure:

```
real-time-forum/
│
├── main.go
├── go.mod
├── go.sum
├── Dockerfile
├── error.log
├── README.md
├── .gitignore
│
├── backend/
│   │
│   ├── config/
│   │   └── config.go
│   │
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
│   │   ├── comments.go
│   │   ├── votes.go
│   │   ├── chat.go
│   │   ├── websocket.go
│   │   ├── filter.go
│   │   ├── validation.go
│   │   └── render.go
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
├── frontend/
│   │
│   ├── index.html
│   │
│   ├── css/
│   │   └── style.css
│   │
│   ├── js/
│   │   ├── app.js
│   │   ├── index.js
│   │   ├── auth.js
│   │   ├── chat.js
│   │   ├── post.js
│   │   ├── profile.js
│   │   ├── sidebar.js
│   │   ├── ui.js
│   │   └── websocket.js
│   │
│   └── static/
│       ├── favicon.ico
│       ├── like.png
│       └── dislike.png
│
├── database/
│   ├── forum.db
│   ├── forum.db-shm
│   └── forum.db-wal

```

## License

This project is proprietary. The code is publicly visible for portfolio and viewing purposes only. No unauthorized copying, modification, or distribution is permitted. See [LICENSE](LICENSE) for details.
