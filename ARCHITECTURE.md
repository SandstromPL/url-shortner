# ScaleURL Architecture

## Project Structure

```text
scaleurl/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point and router setup
├── internal/
│   ├── auth/                    # JWT creation/validation and password hashing
│   ├── cache/                   # Redis client and cache helpers
│   ├── db/                      # PostgreSQL connection and migration runner
│   ├── handlers/                # HTTP handlers and request validation
│   ├── middleware/              # Auth and rate-limit middleware
│   ├── models/                  # Shared API/data structs
│   └── utils/                   # Utility helpers like short-code generation
├── migrations/                  # SQL schema files
├── .github/workflows/           # CI pipeline
├── docker-compose.yml           # Local Postgres setup
├── Dockerfile                   # Multi-stage container build
├── go.mod                       # Go module definition
├── README.md
└── ARCHITECTURE.md
```

## Architecture Flow Diagram

```mermaid
flowchart TD
    A[Client] --> B[Chi Router<br/>cmd/server/main.go]

    B --> C[Public Routes]
    B --> D[Protected Routes]

    C --> E[Auth Handlers<br/>register / login]
    C --> F[Redirect Handler<br/>GET /:code]

    D --> G[Auth Middleware<br/>JWT validation]
    G --> H[Rate Limit Middleware<br/>POST /api/shorten]
    G --> I[Link Handlers<br/>shorten / list / delete]
    G --> J[Analytics Handler]

    E --> K[PostgreSQL]
    I --> K
    J --> K

    F --> L[Redis Cache]
    F --> K
    F --> M[Async Click Logging]
    M --> K

    I --> L

    K --> N[(users)]
    K --> O[(links)]
    K --> P[(clicks)]
    L --> Q[(cached short links)]
```
