# go-ddd-template

Go DDD / Clean Architecture template.

## Structure

```
.
├── cmd/
│   └── app/          # Entry point + wiring
├── internal/
│   ├── domain/       # Entities, value objects, repository interfaces, domain errors
│   │   └── user/
│   ├── application/  # Use cases (one file per use case)
│   │   └── user/
│   └── infrastructure/
│       ├── postgres/ # Repository implementations
│       └── http/
│           └── handler/ # HTTP handlers
```

## Rules

- Domain layer has **zero** external dependencies
- Use cases depend only on domain interfaces
- Infrastructure implements domain interfaces
- Handlers are thin — they decode request, call use case, encode response

## Run

```bash
go run ./cmd/app
```
