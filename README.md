# Building a TODO API with goa (Step by Step)
0. Install goa, mockery
```bash
go install github.com/vektra/mockery/v3@v3.5.5
```
1. Init the Project
```
go mod init example.com/goa-todo 
```
2. Create Makefile(optional)
```bash
cat > Makefile <<'MK'
gen:
	goa gen example.com/goa-todo/design

test:
	go test ./...

run:
	go run ./cmd/todo

MK
```
3. Directory tree
   .
   ├─ cmd/
   │  └─ todo/           # Entry point (assembles goa-generated code)
   ├─ design/            # goa DSL (API/Transport definitions)
   ├─ gen/               # goa generated files (auto-generated, do not edit)
   ├─ internal/
   │  ├─ domain/         # Domain Rules
   │  ├─ usecase/        # Use cases (Input/Output ports)
   │  ├─ repository/     # Repository interfaces (ports)
   │  ├─ infrastructure/ # Implementations (adapters: DB, memory, etc.)
   │  └─ interface/      # Handlers (bridge to goa service implementation)
   └─ go.mod

4. Write a test for the domain(domain)
5. Red
6. Implement the domain(domain)
7. Green
8. Implement the repository interface(repository)
9. Write a test for the usecase(usecase)
10. Red
11. Implement the usecase(usecase)
12. Green
13. Write a test for the repository(infrastructure)
14. Red
15. Implement the repository(infrastructure)
16. Green
17. Write goa design file
18. Generate goa code
```bash
goa gen example.com/goa-todo/design
```
19. The generated code is located under gen/, where goa creates a handler interface in gen/<service>/server/ —
    Implement the handler(interface)
20. Implement main.go(cmd/todo)
21. Write http test
22. Green
23. Curl test
```
# create
curl -s -X POST http://localhost:8282/todos \
 -H "Content-Type: application/json" \
 -d '{"title":"buy milk"}'

# list
curl -s http://localhost:8282/todos

# rename
curl -s -X PATCH http://localhost:8282/todos/<ID> \
 -H "Content-Type: application/json" \
 -d '{"title":"buy coffee"}' -i

# complete
curl -s -X POST http://localhost:8282/todos/<ID>/complete -i

# get
curl -s http://localhost:8282/todos/<ID>

# delete
curl -s -X DELETE http://localhost:8282/todos/<ID> -i
```

