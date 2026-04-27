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

    subgraph R[Routing Layer]
        direction LR
        B --> C
        B --> D
        C[Public Routes]
        D[Protected Routes]
    end

    subgraph H[Handler Layer]
        direction LR
        C --> G[Auth Handlers<br/>register / login]
        C --> H1[Redirect Handler<br/>GET /:code]
        D --> E[Auth Middleware<br/>JWT validation]
        E --> I[Link Handlers<br/>list / delete]
        E --> K[Analytics Handler]
        E --> F[Rate Limit Middleware<br/>POST /api/shorten]
        F --> J[Shorten Handler]
        H1 --> L[Async Click Logging]
    end

    subgraph S[Storage Layer]
        M[(PostgreSQL)]
        N[(Redis Cache)]
        O[(users)]
        P[(links)]
        Q[(clicks)]
        R1[(cached short links)]
    end

    G --> M
    J --> M
    I --> M
    K --> M

    H1 --> N
    H1 --> M
    J --> N
    L --> M

    M --> O
    M --> P
    M --> Q
    N --> R1
```
