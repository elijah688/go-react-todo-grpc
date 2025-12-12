# Todo Notes App (Go + React + Connect/gRPC)

A full-stack Todo application using **Go (Connect/gRPC)** backend, **PostgreSQL**, and **React** frontend. Designed for local development and Docker Compose deployment.

---

## Features

- gRPC/Connect API for todos (`ListTodos`, `UpsertTodo`, `DeleteTodo`)  
- PostgreSQL database with migrations  
- React SPA frontend  
- Containerized

---

## Requirements

- nodejs: v24.11.1
- react: 19.2.0
- go:  1.25.5
- connectrpc.com/connect v1.19.1

---

# Setup


## 1️⃣ Database (Postgres)

**File:** `db/docker-compose.yaml`

```yaml
services:
  db:
    container_name: db
    image: postgres:18.1
    restart: always
    env_file:
      - .env
    tty: true
    stdin_open: true
    ports:
      - 6969:5432
```

**Environment file:** `db/.env`

```bash
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=postgres
```

**Run DB container:**

```bash
cd db
docker-compose up -d
```

---

## 2️⃣ API (Go server)

**Environment file:** `api/.env`

```bash
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
PG_PORT=6969
PG_HOST=localhost
POSTGRES_DB=postgres
SERVER_ADDRESS=0.0.0.0:8080
```

> Use `0.0.0.0` for `SERVER_ADDRESS` so the container is accessible from other containers / Nginx.

**Run API locally (dev mode):**

```bash
cd api
export $(cat .env | xargs)
go run cmd/server/main.go
```

**Generate types after proto changes:**

```bash
cd api
make gen
```

---

## 3️⃣ UI (React / Vite)

**Environment file:** `ui/.env`

```bash
VITE_API_BASE_URL=http://localhost:8080
VITE_API_PAGE_SIZE=5
```

**Run dev server:**

```bash
cd ui
npm install
npm run dev
```

**Generate types after proto changes:**

```bash
cd ui
npm run gen
```

---

## 4️⃣ Proto schema

**File:** `todo/v1/todo.proto`

```proto
syntax = "proto3";

package todo.v1;

message Todo {
  string id = 1;
  string title = 2;
  string content = 3;
  string created_at = 4;
  string updated_at = 5;
}

message ListTodosRequest {
  int32 limit = 1;
  int32 offset = 2;
}

message ListTodosResponse {
  repeated Todo todos = 1;
}

message UpsertTodoRequest {
  string id = 1;
  string title = 2;
  string content = 3;
  string created_at = 4;
  string updated_at = 5;
}

message UpsertTodoResponse {
  Todo todo = 1;
}

message DeleteTodoRequest {
  string id = 1;
}

message DeleteTodoResponse {
  bool success = 1;
}

service TodoService {
  rpc ListTodos(ListTodosRequest) returns (ListTodosResponse) {}
  rpc UpsertTodo(UpsertTodoRequest) returns (UpsertTodoResponse) {}
  rpc DeleteTodo(DeleteTodoRequest) returns (DeleteTodoResponse) {} 
}
```

> After editing this proto, **regenerate code** in the API and UI as shown above.

---

### ✅ Workflow

1. Start Postgres container.
2. Set API env and run API server.
3. Set UI env and run Vite dev server.
4. For schema changes, regenerate types in both API (`make gen`) and UI (`npm run gen`) and re-run.

## 🛠️ Build & run with Docker 🐳⚙️

### UI `nginx.conf`

The `nginx.conf` in the frontend container tells **Nginx** how to serve your **built React app** and how to forward API calls from the browser to your Go gRPC/Connect server.

The important part is the `/api/` location block:

```nginx
# gRPC / Connect API
location /api/ {
    # Strip /api prefix before forwarding to the Go API
    rewrite ^/api/(.*)$ /$1 break;

    # Forward the request to the Go API over HTTP/2 (gRPC)
    grpc_pass grpc://api:8080;

    # Standard headers for reverse proxy
    grpc_set_header Host $host;
    grpc_set_header X-Real-IP $remote_addr;
    grpc_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    grpc_set_header X-Forwarded-Proto $scheme;
}
```

1. **`rewrite ^/api/(.*)$ /$1 break;`**
   Strips the `/api` prefix from the URL path so that `/api/todo.v1.TodoService/ListTodos` becomes `/todo.v1.TodoService/ListTodos` before sending it to the Go API.

2. **`grpc_pass grpc://api:8080;`**
   Sends the request via **HTTP/2** to the Go API container named `api` inside the Docker Compose network. This is required because Connect (and gRPC in general) uses HTTP/2.

3. **`grpc_set_header ...`**
   These headers make sure the Go API sees the correct original host, client IP, and protocol. Without them, some proxies or logging could behave incorrectly.

### UI `.env.production`
Create a `.env.production` file in the UI project to provide build-time configuration for the React app. 
```bash
VITE_API_BASE_URL=/api
VITE_API_PAGE_SIZE=5
```

### Root `docker-compose.yaml`

```yaml
 api:
    ...
    env_file: 
        - ./api/.env.prod # customize this
db:
    extends:
      file: ./db/docker-compose.yaml # this will be your carried over with your db config
      service: db
```


From the **root directory**, run:

```bash
docker-compose up -d --build
```
