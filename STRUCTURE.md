# CyberOwl Cloud Monorepo: Structure Report

**Location:** `/data/workspace/cyberowl-cloud`
**Git Status:** Initialized & Committed (POC).

## 📂 Root
- **`go.work`**: The workspace file connecting all modules.
- **`Taskfile.yml`**: Build orchestrator (run `task build`).
- **`tools/`**: Helper scripts.
    - `gen-proto.sh`: Regenerates Go code from `.proto` files using local tools.

## 📚 Libraries (`libs/`)
Shared code used by multiple services.
- **`libs/protos/`**: The Source of Truth for APIs.
    - `greeter/greeter.proto`: Defines the `SayHello` RPC and `/v1/hello` HTTP path.
    - `*.pb.go`: Generated Go code (Server, Client, Gateway).
- **`libs/utils/`**: Common Go utilities.
    - `pkg/logger/`: A simple standard logger wrapper.

## 🚢 Services (`services/`)
Independent microservices (Go Modules).
- **`services/greeter/`** (The Server)
    - **Role:** Exposes API via gRPC (9091) and HTTP (8090).
    - **Tech:** Uses `grpc-gateway` to multiplex HTTP requests to the gRPC handler.
    - **Main:** `cmd/main.go`.
- **`services/caller/`** (The Client)
    - **Role:** Consumes the Greeter API.
    - **Tech:** Uses the generated `GreeterServiceClient` to talk over gRPC.
    - **Main:** `cmd/main.go` (Exposes HTTP :8091).

## 🔗 The Dependency Graph
```mermaid
graph TD
    Caller(Caller Service) -->|gRPC| Protos(libs/protos)
    Greeter(Greeter Service) -->|Impl| Protos(libs/protos)
    Caller -->|Uses| Utils(libs/utils)
    Greeter -->|Uses| Utils(libs/utils)
    
    User -->|HTTP GET /call| Caller
    User -->|HTTP GET /v1/hello| Greeter
    Caller -->|gRPC SayHello| Greeter
```

## 🚀 How to Run
```bash
# 1. Start Greeter (Server)
./bin/greeter

# 2. Start Caller (Client)
./bin/caller

# 3. Test
curl http://localhost:8091/call?name=Bryan
```
