# ScaleURL Version Flow

This document explains how the project can evolve from a very small scratch-built URL shortener into the current version of ScaleURL.

Each stage includes:

- minimum tech stack
- suggested file structure
- architecture flow
- short explanation of why that version exists

---

## Version 0: Smallest Possible URL Shortener

### Goal

Build the core idea first: accept a long URL, generate a short code, and redirect it.

### Minimum Tech Stack

- Go
- Standard library `net/http`
- In-memory map for storage

### Suggested File Structure

```text
scaleurl/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handlers/
│   │   ├── links.go
│   │   └── redirect.go
│   └── utils/
│       └── code.go
└── go.mod
```

### Architecture Flow

```mermaid
flowchart TD
    A[Client] --> B[Go HTTP Server]
    B --> C[Shorten Handler]
    C --> D[Generate Code]
    D --> E[In-Memory Map<br/>code -> long URL]

    A --> F[Redirect Handler]
    F --> G[Lookup Code in Memory]
    G --> H[HTTP Redirect]
```

### Explanation

This is the best starting point if you want to understand the product before adding infrastructure. It is not deployable for real use because data is lost on restart, but it proves the core shortening and redirect idea with the least complexity.

---

## Version 1: Persistent MVP Backend

### Goal

Move from a toy in-memory app to a real backend that stores users and links permanently.

### Tech Stack

- Go
- Chi router
- PostgreSQL
- JWT authentication
- bcrypt password hashing
- Docker Compose for local PostgreSQL

### Suggested File Structure

```text
scaleurl/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── auth/
│   │   ├── jwt.go
│   │   └── password.go
│   ├── db/
│   │   └── db.go
│   ├── handlers/
│   │   ├── auth.go
│   │   ├── links.go
│   │   └── redirect.go
│   ├── middleware/
│   │   └── auth.go
│   ├── models/
│   │   ├── user.go
│   │   └── link.go
│   └── utils/
│       └── code.go
├── migrations/
│   ├── 001_create_users.sql
│   └── 002_create_links.sql
├── docker-compose.yml
├── .env
└── go.mod
```

### Architecture Flow

```mermaid
flowchart TD
    A[Client] --> B[Chi Router]

    B --> C[Public Routes]
    C --> D[Register/Login]
    D --> E[Password Hashing]
    E --> F[(PostgreSQL users)]
    D --> G[JWT Returned]

    B --> H[Auth Middleware]
    H --> I[Validate JWT]
    I --> J[Link Handlers]
    J --> K[Generate Code]
    K --> L[(PostgreSQL links)]

    B --> M[Redirect Route]
    M --> N[Lookup by Code]
    N --> L
    N --> O[HTTP Redirect]
```

### Explanation

This version becomes a real backend prototype. It supports permanent storage, multiple users, and authenticated link creation. At this stage the project is already portfolio-worthy because it has clear backend separation and a real database.

---

## Version 2: Performance and Analytics Upgrade

### Goal

Make the redirect path faster and add usage visibility.

### Tech Stack

- Go
- Chi router
- PostgreSQL
- Redis
- JWT authentication
- bcrypt
- Docker / Docker Compose

### Suggested File Structure

```text
scaleurl/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── auth/
│   ├── cache/
│   │   └── redis.go
│   ├── db/
│   ├── handlers/
│   │   ├── analytics.go
│   │   ├── auth.go
│   │   ├── links.go
│   │   └── redirect.go
│   ├── middleware/
│   │   ├── auth.go
│   │   └── ratelimit.go
│   ├── models/
│   │   ├── click.go
│   │   ├── link.go
│   │   └── user.go
│   └── utils/
├── migrations/
│   ├── 001_create_users.sql
│   ├── 002_create_links.sql
│   └── 003_create_clicks.sql
├── docker-compose.yml
├── Dockerfile
└── go.mod
```

### Architecture Flow

```mermaid
flowchart TD
    A[Client] --> B[Redirect Route]
    B --> C[Redis Lookup]
    C -->|Cache Hit| D[Redirect Immediately]
    C -->|Cache Miss| E[(PostgreSQL Lookup)]
    E --> F[Check Active / Expiry]
    F --> G[Warm Redis Cache]
    G --> H[Async Click Logging]
    H --> I[(PostgreSQL clicks)]
    G --> J[HTTP Redirect]

    A --> K[Protected Analytics Route]
    K --> L[Auth Middleware]
    L --> M[Aggregate Queries]
    M --> N[(PostgreSQL analytics)]

    A --> O[Protected Shorten Route]
    O --> P[Rate Limit Middleware]
    P --> Q[Create Link]
```

### Explanation

This version introduces scalability-oriented patterns. Redis reduces load on the hottest route, rate limiting protects the API, and async click logging keeps redirects responsive. This is where the project starts to look like a production-style backend rather than just a CRUD app.

---

## Version 3: Current Hardened Version

### Goal

Keep the same core product while making the backend safer to deploy, easier to verify, and easier to explain.

### Current Tech Stack

- Go 1.25
- Chi router
- PostgreSQL
- Redis
- JWT authentication
- bcrypt
- Docker / Docker Compose
- GitHub Actions CI
- Go unit tests

### Current File Structure

```text
scaleurl/
├── .github/
│   └── workflows/
│       └── ci.yml
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── auth/
│   │   ├── jwt.go
│   │   ├── jwt_test.go
│   │   ├── password.go
│   │   └── password_test.go
│   ├── cache/
│   │   └── redis.go
│   ├── db/
│   │   └── db.go
│   ├── handlers/
│   │   ├── analytics.go
│   │   ├── auth.go
│   │   ├── http.go
│   │   ├── http_test.go
│   │   ├── links.go
│   │   ├── redirect.go
│   │   ├── system.go
│   │   └── system_test.go
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── ratelimit.go
│   │   └── ratelimit_test.go
│   ├── models/
│   │   ├── click.go
│   │   ├── link.go
│   │   └── user.go
│   └── utils/
│       ├── code.go
│       └── code_test.go
├── migrations/
│   ├── 001_create_users.sql
│   ├── 002_create_links.sql
│   └── 003_create_clicks.sql
├── .dockerignore
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── README.md
├── ARCHITECTURE.md
├── task.md
└── version_flow.md
```

### Architecture Flow

```mermaid
flowchart TD
    A[Client] --> B[Chi Router]
    B --> C[Request ID / Real IP / Timeout / Recovery]
    C --> D[System Routes<br/>/health /ready]
    C --> E[Public Auth Routes]
    C --> F[Public Redirect Route]
    C --> G[Protected API Routes]

    G --> H[JWT Auth Middleware]
    H --> I[Rate Limit Middleware]
    I --> J[Handlers]

    F --> K[Redis Cache Lookup]
    K -->|Miss| L[(PostgreSQL Fallback)]
    K -->|Hit| M[Expiry / Active Checks]
    L --> M
    M --> N[Async Click Logging + Counter Update]
    N --> O[(PostgreSQL clicks / links)]
    M --> P[Redirect Response]

    Q[Docker Multi-Stage Build] --> R[CI: gofmt, go vet, go test, docker build]
    R --> S[Graceful Shutdown<br/>close HTTP server, Redis, DB]
```

### Explanation

This is the current version of the project. It is still best described as a production-style MVP rather than a fully enterprise-ready system, but it is strong in four ways:

- the product flow is complete
- the codebase is modular and readable
- the hot path is optimized with caching and async writes
- the repo now includes tests, CI, health/readiness checks, and shutdown behavior

This version is good enough to host as a demo backend, strong enough for a portfolio project, and structured well for future upgrades like real migration tooling, background workers, deeper analytics, and a frontend client.

---

## Final Evolution Summary

### Version 0

Learn the idea.

### Version 1

Make it a real backend with persistence and auth.

### Version 2

Improve performance and add analytics.

### Version 3

Harden the service for deployment, testing, and clearer scalability.

That is the path from a scratch-built learning project to the current ScaleURL codebase.

---

## What Each Version Teaches

### Version 0 teaches

- how URL shortening works at the most basic level
- how HTTP handlers receive requests and return responses
- how redirect logic works
- why in-memory storage is useful for learning but weak for real systems

### Version 1 teaches

- how to structure a real backend project in Go
- how to connect an application to PostgreSQL
- how authentication works with bcrypt and JWT
- how to move from a toy app to a persistent multi-user service

### Version 2 teaches

- why hot-path reads need caching
- how Redis improves redirect performance
- why rate limiting matters for abuse protection
- how analytics can be added without slowing the main user flow too much

### Version 3 teaches

- how to harden a backend for deployment
- why health checks, readiness checks, and graceful shutdown matter
- how tests and CI improve confidence in changes
- how a prototype can evolve into a production-style MVP with better operational discipline
