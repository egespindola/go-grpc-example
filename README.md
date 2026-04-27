# 🔵 go-grpc-example

## 👋 Hello  

## 🎯 About this project  
Small Go example of a **gRPC** server with **SQLite** (in-memory via `modernc.org/sqlite`), **protobuf** definitions, and **gRPC reflection** for tools like [Evans](https://github.com/ktr0731/evans).

## 🚀 Requirements

- Go **1.25+** (see `go.mod`)
- `protoc` with Go plugins (`protoc-gen-go`, `protoc-gen-go-grpc`) to regenerate stubs
- Optional: [Evans](https://github.com/ktr0731/evans) for a REPL client (`make run_evans`)

## 📂 Project layout

| Path | Role |
|------|------|
| `proto/course_category.proto` | Service and message definitions |
| `internal/pb/` | Generated `*.pb.go` and `*_grpc.pb.go` |
| `internal/database/` | SQLite data access |
| `internal/service/` | gRPC service implementation |
| `cmd/grpcServer/main.go` | Server entrypoint |

## API (`CategoryService`)

Defined in `proto/course_category.proto`:

- `CreateCategory` — unary create
- `CreateCategoryStream` — client streaming create → list response
- `CreateCategoryStreamBidirectional` — bidirectional streaming
- `GetCategories` — list all
- `GetCategory` — get by id

## 💡 How-to-use (Linux)

Default listen address: **`:50051`** (see `cmd/grpcServer/main.go`).  

1. Install the protocol compiler plugins for Go:  
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```
2. Update your PATH so that the ***protoc*** compiler can find the plugins:  
```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```
3. Optional: Install Evans Client tool. It's a useful package made ni go that ease the usage of a gRPC server:  
```bash
go install github.com/ktr0731/evans@latest
```
4. Run Go gRPC server:  
```bash
make run_grpc_server #needs Makefile installed
# or
go run cmd/grpcServer/main.go
```
5. Run Evans client:  
```bash
make run_evans
# or 
evans -r repl
```
> In stream callings, use ctrl + D to finish the request
> Tip: add proto3 vscode extension: [~vscode-proto3](https://marketplace.visualstudio.com/items?itemName=zxh404.vscode-proto3)