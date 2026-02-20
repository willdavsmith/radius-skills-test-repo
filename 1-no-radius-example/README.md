# Contoso Todo App

A cloud-native todo list application with a Node.js frontend, Go backend, Redis caching, and PostgreSQL storage.

## Architecture

```
[Browser] → [Node.js Frontend :3000] → [Go Backend API :8080] → [Redis Cache :6379]
                                                                → [PostgreSQL :5432]
```

| Component | Technology | Purpose |
|-----------|-----------|---------|
| Frontend | Node.js / Express | Serves UI, proxies API requests |
| Backend | Go / Chi | REST API with CRUD operations |
| Cache | Redis | Read-through cache (30s TTL) |
| Database | PostgreSQL | Persistent todo storage |

## Quick Start (Local Development)

### Prerequisites
- Docker & Docker Compose

### Run

```bash
docker compose up --build
```

Open [http://localhost:3000](http://localhost:3000) in your browser.

### API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/todos` | List all todos |
| POST | `/api/todos` | Create a todo (`{"title": "..."}`) |
| PUT | `/api/todos/:id` | Update a todo |
| DELETE | `/api/todos/:id` | Delete a todo |
| GET | `/healthz` | Health check |
| GET | `/readyz` | Readiness check (backend only) |

## Kubernetes Deployment

```bash
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/postgres.yaml
kubectl apply -f k8s/redis.yaml
kubectl apply -f k8s/backend.yaml
kubectl apply -f k8s/frontend.yaml
```

## Infrastructure (Terraform)

Provisions AKS, ACR, Azure Cache for Redis, and Azure Database for PostgreSQL in `westus2`.

```bash
cd infrastructure/environments/dev
terraform init
terraform plan -var="pg_admin_password=<YOUR_PASSWORD>"
terraform apply -var="pg_admin_password=<YOUR_PASSWORD>"
```

## Project Structure

```
├── backend/             # Go REST API
│   ├── main.go
│   ├── Dockerfile
│   └── go.mod
├── frontend/            # Node.js Express frontend
│   ├── server.js
│   ├── public/
│   ├── Dockerfile
│   └── package.json
├── k8s/                 # Kubernetes manifests
├── infrastructure/      # Terraform IaC
│   └── environments/dev/
├── docker-compose.yaml  # Local development
└── Platform-Engineering-Constitution.md
```

## Platform Standards

This project follows the [Contoso Platform Engineering Constitution](./Platform-Engineering-Constitution.md).
