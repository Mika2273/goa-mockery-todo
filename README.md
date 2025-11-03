# 📝 Building a TODO API with Goa, SQLC, and Mockery (Step-by-Step Guide)

This guide walks you through creating a cleanly-architected TODO API using **[Goa](https://goa.design/)** (for design-driven development), **[SQLC](https://sqlc.dev/)** (for type-safe SQL), and **[Mockery](https://github.com/vektra/mockery)** (for mock generation in tests).

## Clean Architecture
This project follows Clean Architecture principles:
- Domain defines the core business logic.
- Usecase contains application logic.
- Repository defines interfaces for persistence.
- Infrastructure provides concrete implementations (PostgreSQL, MSSQL, etc.).
- Interface exposes the API through Goa handlers and cron jobs.  

## Directory Structure
```
goa-todo/
├── cmd/                                # Entry points
│   ├── api/
│   │   └── main.go                     # Start the Goa API server
│   └── worker/
│       └── main.go                     # Start a background worker (cron/tasks)
│
├── design/
│   └── design.go                       # Goa DSL specification
│
├── gen/                                # Goa generated code
│   ├── http/                           # Generated HTTP encoders/decoders
│   └── todos/                          # Generated endpoints for the Todo service
│
├── internal/
│   ├── domain/
│   │   └── todo.go                     # Todo domain entity
│   │
│   ├── infrastructure/
│   │   └── db/                         # Data access layer
│   │       ├── mssql/                  # MSSQL implementation
│   │       └── postgres/               # PostgreSQL implementation
│   │           ├── gen/                # SQLC-generated Go code
│   │           │   ├── db.go
│   │           │   ├── models.go
│   │           │   └── todo-query.sql.go
│   │           ├── migrations/         # SQL migration scripts
│   │           │   ├── 000001_create_todos.up.sql
│   │           │   └── 000001_create_todos.down.sql
│   │           ├── queries/            # SQLC source queries
│   │           │   └── todo-query.sql
│   │           └── todo_repository.go  # Concrete repository implementation
│   │
│   ├── interface/                      # System entry/exit points (handlers)
│   │   ├── cron/
│   │   │   └── todo_cron_handler.go    # Cron handler
│   │   ├── http/
│   │   │   └── todo_handler.go         # HTTP API handler
│   │   └── mocks/
│   │       └── mock_TodoRepository.go  # Mockery-generated mocks
│   │
│   ├── repository/
│   │   └── todo_repository.go          # Repository interface
│   │
│   └── usecase/
│       └── todo_usecase.go             # Application business logic
│
├── .mockery.yml                        # Mockery config
├── sqlc.yaml                           # SQLC config
└── go.mod                              # Go dependencies

```
## ⚙️ Steps to Follow

### 1. Install Dependencies

Install **goa**, **sqlc**, and **mockery** using `go install`:

```bash
go install goa.design/goa/v3/cmd/goa@latest
go install github.com/kyleconroy/sqlc/cmd/sqlc@latest
go install github.com/vektra/mockery/v3@v3.5.5
```

### 2. Initialize the Project
This command initializes your Go module.
```bash
go mod init example.com/goa-todo
```

### 3. Define the Goa Design
In the design/ directory, create design.go to define your API using Goa DSL

### 4. Generate Goa Code
Goa generates your service code under the gen/ directory, including transport and interface layers.
```bash
goa gen example.com/goa-todo/design
```
### 5. Implement the Handlers
Implement your service handlers by filling in the generated interfaces under gen/<service>/server/.

### 6. Implement the Main Application
In cmd/todo/main.go, wire everything together (server setup, routes, DB connection, etc.)

### 7. Configure SQLC
Create a sqlc.yaml file in your root directory.
Then generate Go code for SQL queries.
```bash
sqlc generate
```
### 8. Generate Mocks with Mockery
Create a .mockery.yml configuration file and run this command.
This generates mock implementations for your interfaces under internal/interface/mocks/.
```bash
mockery
```

