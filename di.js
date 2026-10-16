flowchart TD

node_clients(("External clients<br/>HTTP clients"))
node_server{{"Server entry point<br/>Executable<br/>[main.go]"}}
node_handlers["HTTP handlers<br/>Request handlers"]
node_auth["Authentication<br/>Auth service"]
node_middleware["Request middleware<br/>HTTP middleware"]
node_db[("PostgreSQL boundary<br/>Database adapter")]
node_cache[("Redis boundary<br/>Cache adapter")]
node_models["Domain structures<br/>Data models"]
node_utils["Short-code generator"]
node_migrations["Database schema<br/>SQL migrations"]
node_postgres[("PostgreSQL<br/>External database")]
node_redis[("Redis<br/>External cache")]

node_clients -->|"calls"| node_server
node_server -->|"routes"| node_handlers
node_server -->|"assembles"| node_middleware
node_middleware -->|"guards"| node_handlers
node_handlers -->|"authenticates"| node_auth
node_middleware -->|"validates JWT"| node_auth
node_middleware -->|"rate-limits"| node_cache
node_handlers -->|"queries and stores"| node_db
node_handlers -->|"reads and warms"| node_cache
node_handlers -->|"uses"| node_models
node_handlers -->|"generates codes"| node_utils
node_server -->|"initializes"| node_db
node_server -->|"initializes"| node_cache
node_db -->|"runs"| node_migrations
node_db -->|"connects to"| node_postgres
node_cache -->|"connects to"| node_redis

click node_server "https://github.com/sandstrompl/url-shortner/blob/main/cmd/server/main.go"
click node_handlers "https://github.com/sandstrompl/url-shortner/tree/main/internal/handlers"
click node_auth "https://github.com/sandstrompl/url-shortner/tree/main/internal/auth"
click node_middleware "https://github.com/sandstrompl/url-shortner/tree/main/internal/middleware"
click node_db "https://github.com/sandstrompl/url-shortner/tree/main/internal/db"
click node_cache "https://github.com/sandstrompl/url-shortner/tree/main/internal/cache"
click node_models "https://github.com/sandstrompl/url-shortner/tree/main/internal/models"
click node_utils "https://github.com/sandstrompl/url-shortner/tree/main/internal/utils"
click node_migrations "https://github.com/sandstrompl/url-shortner/tree/main/migrations"

classDef toneNeutral fill:#f8fafc,stroke:#334155,stroke-width:1.5px,color:#0f172a
classDef toneBlue fill:#dbeafe,stroke:#2563eb,stroke-width:1.5px,color:#172554
classDef toneAmber fill:#fef3c7,stroke:#d97706,stroke-width:1.5px,color:#78350f
classDef toneMint fill:#dcfce7,stroke:#16a34a,stroke-width:1.5px,color:#14532d
classDef toneRose fill:#ffe4e6,stroke:#e11d48,stroke-width:1.5px,color:#881337
classDef toneIndigo fill:#e0e7ff,stroke:#4f46e5,stroke-width:1.5px,color:#312e81
classDef toneTeal fill:#ccfbf1,stroke:#0f766e,stroke-width:1.5px,color:#134e4a
class node_clients,node_server,node_handlers,node_auth,node_middleware,node_db,node_cache,node_models,node_utils,node_migrations,node_postgres,node_redis toneNeutral
