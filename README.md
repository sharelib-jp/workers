## Workers

### プロジェクト構成

```
project/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
├── internal/
│   ├── .../
│   │   ├── entity.go
│   │   ├── repository.go
│   │   ├── usecase.go
│   │   ├── postgres/
│   │   └── http/
│   └── platform/
│       ├── config/
│       ├── postgres/
│       ├── redis/
│       ├── taskqueue/
│       │   └── asynq/
│       └── logger/
├── migrations/
├── go.mod
└── compose.yaml
```
