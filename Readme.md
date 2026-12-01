### us-app — Messenger + Forum Hybrid
#### MPOP Reverse II (Ryann Kim Sesgundo)

---

> **us-app** is a conversational messaging platform that blends the immediacy of a messenger with the threaded, discussion-based structure of a forum. Instead of a flat chat stream, every message can become the root of a sub-conversation.

This project was originally prototyped with Express.js and is being rewritten in **Go** using the **Constellation** web framework.

---

### Tech Stack

| Layer         | Technology                                                    |
|---------------|---------------------------------------------------------------|
| Language      | Go 1.27+                                                      |
| Web framework | [Constellation](https://github.com/RyannKim327/constellation) |
| Rendering     | Server-rendered HTML via `constellation/elements`             |
| HTTP          | Go standard library (`net/http`)                              |
| Styling       | Tailwind CSS v4 browser build + `static/styles.css`           |
| Persistence   | Not decided yet                                               |
| Auth          | Not built in — planned                                        |
| Real-time     | Not built in — planned                                        |

---

### Features

#### MVP (planned)

- [ ] User authentication (register, login, logout)
- [ ] Create and join channels (public)
- [ ] Send text messages in real-time
- [ ] Reply to a specific message (create a thread)
- [ ] View thread replies
- [ ] Basic user profile (username, avatar)
- [ ] Online/offline user status
- [ ] Message timestamps

#### Post-MVP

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

### Project Structure

```text
us-app/
├── main.go                  # embed static/, register endpoints, StartServer
├── go.mod
├── go.sum
├── static/
│   └── styles.css           # embedded stylesheet
└── src/
    ├── components/          # reusable server-side components
    │   └── header.go
    └── web/                 # page endpoints
        └── index.go
```

---

### Getting Started

**Requirements:** Go 1.27 or newer.

```bash
# Install dependencies
go mod download

# Run the app
go run .
```

The app serves at `http://localhost:8000` by default. Set `PORT` to change it:

```bash
PORT=3000 go run .
```

#### Hot reload

```bash
go install github.com/RyannKim327/constellation/cmd/constellation@latest
constellation dev
```

The watcher rebuilds on changes to `.go`, `.css`, and `.md` files and refreshes open browser tabs.

#### Checks

```bash
gofmt -l .
go vet ./...
go build ./...
```

---

### How It Works

Endpoints are declared and registered with Constellation:

```go
constellation.AddEndpoint(constellation.Endpoint{
    Path:       "/",
    Method:     constellation.GET,
    Permission: constellation.Unauthenticated,
    Title:      "us-app",
    Handler: constellation.HandlerSetup{
        Web: func(r *constellation.Request) string {
            return elements.Div(constellation.WebComponent{
                Children: []any{
                    src_components.Header(),
                },
            })
        },
    },
})
```

Web handlers return **body fragments**; Constellation wraps them in a full HTML page with title, meta tags, CSS, and favicon. JSON APIs use `HandlerSetup.Api` and write their own response.

See [`AGENT.md`](./AGENT.md) for the full specification, planned routes, data models, and development guidelines.

---

### Credits

1. ChatGPT — for telling me kung saan ako nagkulang
2. John Paul Caigas — for suggesting about the URL
3. Mark Kevin Manalo — for recruitments for alpha test
4. Earl Shine Sawir — for testing and some design ideas

---

### Disclaimer

> This program is developed to enhance my knowledge of web development and programming. The development is still in progress. If you find anything that can help improve the platform — especially security — contributions and ideas are welcome.
