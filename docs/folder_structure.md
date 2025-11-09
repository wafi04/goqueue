goqueue/
├── cmd/
│   ├── server/          # Queue server
│   ├── worker/          # Worker nodes
│   └── cli/             # CLI untuk manage tasks
├── internal/
│   ├── broker/          # Message broker implementation
│   ├── queue/           # Queue management
│   ├── worker/          # Worker pool & task execution
│   ├── scheduler/       # Task scheduling
│   ├── storage/         # Persistence layer
│   └── api/             # REST/gRPC API
├── pkg/
│   ├── client/          # Client library
│   └── task/            # Task definition
├── web/                 # Dashboard UI
└── docker-compose.yml