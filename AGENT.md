# us-app — Agent Context

> Project specification and AI assistant guidelines for **us-app**, a conversational messaging platform with a forum-style discussion format.

---

## 1. Project Overview

**us-app** is a real-time communication platform that blends the immediacy of a messenger with the threaded, discussion-based structure of a forum. Users can send messages, reply to specific messages to branch into discussions, and participate in topic-based conversations.

The core twist: instead of a flat chat stream, every message can become the root of a sub-conversation. This encourages deeper, organized discussions without losing the casual feel of a chat app.

This project was originally prototyped with Express.js and Node.js. The rewrite targets **Go** using the **Constellation** web framework.

---

## 2. Tech Stack

| Layer        | Technology                                                            |
|--------------|-----------------------------------------------------------------------|
| Language     | Go 1.27+                                                              |
| Web framework| Constellation (`github.com/RyannKim327/constellation` v1.2.1)         |
| Rendering    | Server-rendered HTML via `constellation/elements` helpers             |
| HTTP         | Go standard library (`net/http`), wrapped by Constellation            |
| Styling      | Tailwind CSS v4 browser build + `static/styles.css` (`@theme`)        |
| Persistence  | Not decided yet — standard library `database/sql`, a Go DB driver, or JSON files |
| Auth         | Not built in — implement with `net/http` + cookies/JWT (stdlib or a Go library) |
| Real-time    | Not built in — use `net/http` WebSockets or server-sent events         |

### Constellation facts to rely on

- Endpoints are declared with `constellation.Endpoint` and registered via `constellation.AddEndpoint` before `constellation.StartServer`.
- Two handler styles exist: `HandlerSetup.Web` (`func(*Request) string`) returns an HTML body; `HandlerSetup.Api` (`func(*Request, Response)`) writes the response itself. If both are set, `Api` wins.
- The framework wraps `Web` output in a full HTML page (title, meta, CSS, favicon, `<main>`), so handlers should return **body content only**, not full documents.
- There is **no** built-in auth, CORS, sessions, database, or WebSocket support. Use the standard library inside handlers. Permission labels (`Unauthenticated`, `Authenticated`, `Authorized`) are checked by `middleware`, which returns `403` by default.
- Routes are registered as exact `METHOD path` patterns and support stdlib wildcards (`/messages/{id}`, read with `r.PathValue("id")`).

---

## 3. Core Concept

### Messenger + Forum Hybrid

- **Messenger feel**: Real-time messaging, online presence indicators, simple and fast UI.
- **Forum structure**: Messages can have replies. Replies are threaded visually and logically.
- **Conversational threads**: Any message can be replied to directly, spawning a nested discussion thread.
- **Channels / Rooms**: Conversations happen inside channels (public or private).

### Key UX Principles

1. **Reply to Message**: Users can click "Reply" on any message. This creates a threaded sub-view or inline thread.
2. **Thread View**: When viewing a thread, the parent message is pinned at the top, and replies appear below in chronological order.
3. **Main Feed**: The main channel feed shows root-level messages. Threads are collapsed into a "X replies" indicator.
4. **Notifications**: Users get notified when someone replies to their message or mentions them with `@username`.

---

## 4. Features

### MVP Features

- [ ] User authentication (register, login, logout, session/JWT)
- [ ] Create and join channels (public)
- [ ] Send text messages in real-time
- [ ] Reply to a specific message (create a thread)
- [ ] View thread replies
- [ ] Basic user profile (username, avatar)
- [ ] Online/offline user status
- [ ] Message timestamps

### Post-MVP Features

- [ ] Private channels (invite-only)
- [ ] Message reactions (emoji)
- [ ] File attachments / image uploads
- [ ] Message editing and deletion
- [ ] Search messages within a channel
- [ ] Push notifications
- [ ] Typing indicators
- [ ] Direct messages (DMs)
- [ ] Message pinning
- [ ] Moderation tools (kick, ban, mute)
- [ ] Dark / light theme toggle

---

## 5. Project Structure

```text
us-app/
├── main.go                  # embed static/, register endpoints, StartServer
├── go.mod                   # module us-app
├── go.sum
├── static/
│   └── styles.css           # embedded stylesheet (Tailwind + @theme tokens)
└── src/
    ├── components/          # reusable server-side UI components (package src_components)
    │   └── header.go
    └── web/                 # page endpoints (package src_web)
        └── index.go
```

Conventions observed in the repo:

- `main.go` owns `//go:embed all:static`, reads `static/styles.css`, calls `constellation.AddEndpoint(...)`, then `constellation.StartServer(css, logo)`.
- Page endpoints live in `src/web` (import alias `src_web`), each exporting a `constellation.Endpoint`.
- Reusable markup lives in `src/components` (import alias `src_components`) as functions returning element strings.
- Components return body markup built from `constellation/elements`; they never return full HTML documents.

---

## 6. Framework Usage

### Endpoint

```go
var Index = constellation.Endpoint{
    Path:       "/",
    Method:     constellation.GET,
    Permission: constellation.Unauthenticated,
    Title:      "us-app",
    Handler: constellation.HandlerSetup{
        Web: func(r *constellation.Request) string {
            return elements.Main(constellation.WebComponent{
                Children: []any{
                    src_components.Header(),
                },
            })
        },
    },
}
```

### Components and elements

`elements` provides one helper per HTML tag (`Div`, `Header`, `Main`, `Nav`, `Section`, `Span`, `P`, `A`, `Form`, `Input`, `Button`, `Ul`, `Li`, `Table`, ...). Each takes a `WebComponent`:

```go
elements.Div(constellation.WebComponent{
    Class:      "mx-auto max-w-[1120px] p-8",
    Attributes: map[string]string{"id": "feed"},
    Children:   []any{elements.Span(constellation.WebComponent{Text: "Hello"})},
    Text:       "optional text content",
})
```

- `Text` and attribute values are HTML-escaped.
- Strings placed directly in `Children` are treated as **raw HTML** — never put untrusted input there.
- Void tags (`img`, `input`, `br`, ...) render without closing tags; attributes are sorted for stable output.

### API endpoints

Use `HandlerSetup.Api` for JSON, and write headers/status yourself:

```go
Handler: constellation.HandlerSetup{
    Api: func(r *constellation.Request, w constellation.Response) {
        w.Header().Set("Content-Type", "application/json")
        middleware.SendApi(w, map[string]any{"ok": true})
    },
},
```

Read query/form values via `r.URL.Query()`, `r.ParseForm()`/`r.FormValue`, JSON via `json.NewDecoder(r.Body)`, and path wildcards via `r.PathValue("id")`.

### Styling

- `static/styles.css` is embedded and injected into every page inside a `text/tailwindcss` style block.
- Use `WebComponent.Class` for Tailwind utilities; edit `static/styles.css` (`@theme` tokens, shared classes) for global styles.
- The browser Tailwind build is development-oriented; compile CSS for production.

### Errors, metadata, favicon

- `constellation.SetErrorPages(constellation.ErrorPages{NotFound: ..., Forbidden: ...})` with handlers from `constellation/status` for custom 404/403 pages.
- `Endpoint.Meta` adds per-page `<meta>` tags using `middleware.Metadata`.
- `StartServer(css, logo)` takes the raw SVG favicon bytes as its second argument (pass `nil` for none).

---

## 7. Routes (planned)

Base path: `/api/v1`. Register each as a Constellation endpoint (method + path), typically with `HandlerSetup.Api`.

### Auth (`/api/v1/auth`)

| Method | Endpoint              | Description                     |
|--------|-----------------------|---------------------------------|
| POST   | `/auth/register`      | Register a new user             |
| POST   | `/auth/login`         | Login and start a session       |
| POST   | `/auth/logout`        | Logout and clear the session    |
| GET    | `/auth/me`            | Get current user profile        |

### Channels (`/api/v1/channels`)

| Method | Endpoint                   | Description                  |
|--------|----------------------------|------------------------------|
| GET    | `/channels`                | List all public channels     |
| POST   | `/channels`                | Create a new channel         |
| GET    | `/channels/{id}`           | Get channel details          |
| POST   | `/channels/{id}/join`      | Join a channel               |
| POST   | `/channels/{id}/leave`     | Leave a channel              |

### Messages (`/api/v1/messages`)

| Method | Endpoint                   | Description                          |
|--------|----------------------------|--------------------------------------|
| GET    | `/messages?channelId=`     | Get root messages for a channel      |
| POST   | `/messages`                | Send a new message                   |
| GET    | `/messages/{id}/replies`   | Get replies to a message (thread)    |
| POST   | `/messages/{id}/reply`     | Reply to a specific message          |
| PATCH  | `/messages/{id}`           | Edit a message                       |
| DELETE | `/messages/{id}`           | Delete a message                     |

### Users (`/api/v1/users`)

| Method | Endpoint                   | Description                   |
|--------|----------------------------|-------------------------------|
| GET    | `/users/{id}`              | Get public user profile       |
| PATCH  | `/users/{id}`              | Update profile (avatar, etc.) |
| GET    | `/users/search?q=`         | Search users                  |

> These are planning targets, not yet implemented. Keep web page routes and `/api/v1` API routes in separate modules/packages as the app grows.

---

## 8. Data Models

Storage is undecided, so models are described logically. Map them to Go structs once a persistence layer is chosen.

### User

```json
{
  "id": "string",
  "username": "string (unique)",
  "email": "string (unique)",
  "passwordHash": "string",
  "avatar": "string (URL)",
  "status": "online | away | offline",
  "createdAt": "timestamp",
  "updatedAt": "timestamp"
}
```

### Channel

```json
{
  "id": "string",
  "name": "string (unique, slugified)",
  "description": "string",
  "isPrivate": "boolean",
  "members": ["string (User id)"],
  "createdBy": "string (User id)",
  "createdAt": "timestamp",
  "updatedAt": "timestamp"
}
```

### Message

```json
{
  "id": "string",
  "channel": "string (Channel id)",
  "sender": "string (User id)",
  "content": "string",
  "parentMessage": "string (Message id) | null",
  "replyCount": "number (default: 0)",
  "editedAt": "timestamp | null",
  "createdAt": "timestamp"
}
```

> **Note**: `parentMessage` is null for root-level messages. When populated, the message is a reply in a thread.

---

## 9. Rendering & UI Approach

- The frontend is **server-rendered Go** — there is no Vue SPA in this rewrite.
- Page endpoints (`src/web`) compose reusable components (`src/components`), which build markup with `constellation/elements`.
- Return body fragments only; Constellation supplies `<html>`, `<head>`, `<main>`, CSS, and favicon.
- For interactivity/real-time, use `fetch`/WebSocket scripts loaded in page markup, or progressive-enhancement forms that post to API endpoints. Keep heavy client state out unless a concrete need appears.
- Suggested component split as the app grows: `ChatMessage`, `ChatThread`, `ChannelList`, `ChannelItem`, `UserAvatar`, `ReplyIndicator`, `ThreadPanel` (each a Go function returning element strings).

---

## 10. Development Guidelines

### Code style

- Follow standard Go conventions: `gofmt`, `go vet ./...`, `go build ./...`.
- Keep packages small: `src/web` for endpoints, `src/components` for UI, add packages (e.g. `src/models`, `src/store`, `src/auth`) only when a real need arises.
- Do not add comments unless they clarify non-obvious behavior.
- Prefer `elements` helpers over hand-written HTML strings.

### Development loop

```bash
go run .
# or, with hot reload (install once):
go install github.com/RyannKim327/constellation/cmd/constellation@latest
constellation dev
```

Set `PORT` to change the port (default `8000`). Checks before finishing a task:

```bash
gofmt -l .
go vet ./...
go build ./...
```

### Security

- Hash passwords before storing; never log or commit secrets.
- Validate inputs on the server; escape any untrusted value that reaches `Text`, `Attributes`, metadata, or raw `Children`.
- Protect routes using Constellation permissions plus your own session/JWT middleware helpers.
- Set CORS/headers explicitly in handlers or wrapping `http.Handler`s; the framework does not add CORS.

### Real-time considerations

- WebSockets/SSE must be built on `net/http` (or a Go library) and wired alongside Constellation; there is no Socket.io equivalent built in.
- Reconnect on disconnect; optimistically render sent messages and reconcile with the server.
- Debounce typing indicators (e.g. 300ms).
- Keep root messages and thread replies clearly separated in both data and UI.

---

## 11. Open Decisions

| Decision       | Options                                                                 |
|----------------|-------------------------------------------------------------------------|
| Persistence    | JSON files (current prototype style), SQLite, PostgreSQL, MongoDB       |
| Data access    | `database/sql` + driver, an ORM, or hand-rolled repositories            |
| Auth transport | HTTP-only session cookies vs JWT bearer tokens                          |
| Real-time      | WebSockets vs server-sent events vs polling                             |
| Deployment     | Single Go binary with embedded static assets (supported by `embed.FS`)  |

---

## 12. Environment Variables

```env
# Server
PORT=8000
```

Add database/auth secrets here as they are introduced (e.g. `DATABASE_URL`, `JWT_SECRET`, `SESSION_KEY`). Never commit real secrets.

---

## 13. AI Assistant Instructions

When working on **us-app**:

1. Always respect the messenger + forum hybrid concept. Every feature should reinforce threaded, conversational discussion.
2. Build with **Go + Constellation**: declare `constellation.Endpoint`s, use `elements` helpers, and return body fragments from web handlers.
3. Do not reintroduce Express, Vue, Socket.io, Mongoose, Pinia, or other stack items from the old prototype unless the user explicitly asks.
4. Prefer server-rendered pages; add client-side scripts only where real-time or rich interaction requires them.
5. Keep clear separation between root messages (channel feed) and thread replies, and always support `parentMessage`.
6. Persistence, auth, and real-time are **not** provided by the framework — use the standard library or ask before adding dependencies.
7. Run `gofmt`, `go vet ./...`, and `go build ./...` after changes.

---

*Document version: 2.0*
*Last updated: 2026-12-02*
