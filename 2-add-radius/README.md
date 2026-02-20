# Todo App — Cloud Native with Radius

A cloud-native todo list application built with a **Node.js frontend**, **Go backend**, **Redis** caching, and **PostgreSQL** storage, deployed using [Radius](https://radapp.io/).

## Architecture

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   Frontend   │────▶│   Backend    │────▶│  PostgreSQL   │
│  (Node.js)   │     │    (Go)      │────▶│   (Recipe)    │
│  port: 3000  │     │  port: 8080  │     └──────────────┘
└──────────────┘     └──────┬───────┘
                            │
                            ▼
                     ┌──────────────┐
                     │    Redis     │
                     │   (Recipe)   │
                     └──────────────┘
```

- **Frontend**: Express.js server serving a static HTML/JS UI and proxying `/api` requests to the backend.
- **Backend**: Go REST API with CRUD endpoints. Uses PostgreSQL for persistence and Redis for read caching.
- **PostgreSQL & Redis**: Portable Radius resources backed by Recipes — no cloud-specific config in application code.

## Prerequisites

- [Radius CLI](https://docs.radapp.io/getting-started/) installed and initialized (`rad init`)
- A Kubernetes cluster with Radius installed (`rad initialize`)

## Environment Setup

Register the `Radius.Data/postgreSqlDatabases` resource type from [resource-types-contrib](https://github.com/radius-project/resource-types-contrib) and set up recipes:

```bash
# Create workspace (if not already set)
rad workspace create kubernetes default --group default --environment default

# Register the contrib resource type
curl -sLO https://raw.githubusercontent.com/radius-project/resource-types-contrib/main/Data/postgreSqlDatabases/postgreSqlDatabases.yaml
rad resource-type create --from-file postgreSqlDatabases.yaml

# Register the Kubernetes recipe for PostgreSQL
curl -sLO https://raw.githubusercontent.com/radius-project/resource-types-contrib/main/Data/postgreSqlDatabases/recipes/kubernetes/bicep/kubernetes-postgresql.bicep
rad bicep publish --file kubernetes-postgresql.bicep --target br:localhost:5001/recipes/postgresql-kubernetes:latest --plain-http
rad recipe register default \
  --resource-type Radius.Data/postgreSqlDatabases \
  --template-kind bicep \
  --template-path "localhost:5001/recipes/postgresql-kubernetes:latest" \
  --plain-http \
  -e default -g default

# Register Redis recipe (custom resource type + Kubernetes recipe)
rad bicep publish --file kubernetes-redis.bicep --target br:localhost:5001/recipes/redis-kubernetes:latest --plain-http
rad recipe register default \
  --resource-type Radius.Data/redisCaches \
  --template-kind bicep \
  --template-path "localhost:5001/recipes/redis-kubernetes:latest" \
  --plain-http \
  -e default -g default
```

For production (Azure), swap recipes per the platform constitution:
- `Applications.Datastores/sqlDatabases` → Azure Database for PostgreSQL Terraform recipe
- `Applications.Datastores/redisCaches` → Azure Cache for Redis Terraform recipe

## Quick Start

### Local Development

```bash
rad run app.bicep
```

This builds containers locally, deploys them with the portable resources, and port-forwards the gateway.

### Deploy to an Environment

```bash
rad deploy app.bicep
```

### Verify

```bash
# Check application status
rad app graph -a todoapp

# List resources
rad resource list containers -a todoapp

# List registered recipes
rad recipe list -e default -g default
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/todos` | List all todos |
| `POST` | `/api/todos` | Create a todo |
| `PUT` | `/api/todos/:id` | Update a todo |
| `DELETE` | `/api/todos/:id` | Delete a todo |
| `GET` | `/healthz` | Health check |

## Connection Environment Variables

Radius automatically injects these via [connections](https://docs.radapp.io/guides/author-apps/containers/overview/#connections):

**Backend container:**
- `CONNECTION_POSTGRES_HOST`, `CONNECTION_POSTGRES_PORT`, `CONNECTION_POSTGRES_DATABASE`, `CONNECTION_POSTGRES_USERNAME`, `CONNECTION_POSTGRES_PASSWORD`
- `CONNECTION_REDIS_HOST`, `CONNECTION_REDIS_PORT`, `CONNECTION_REDIS_PASSWORD`

**Frontend container:**
- `CONNECTION_BACKEND_HOST`, `CONNECTION_BACKEND_PORT`

## Project Structure

```
├── app.bicep                         # Radius application definition
├── bicepconfig.json                  # Bicep extension configuration
├── radius-data.tgz                   # Bicep extension for Radius.Data types
├── backend/
│   ├── main.go                       # Go REST API
│   ├── go.mod
│   └── Dockerfile
├── frontend/
│   ├── server.js                     # Express proxy server
│   ├── public/index.html             # Todo UI
│   ├── package.json
│   └── Dockerfile
├── Platform-Engineering-Constitution.md
└── README.md
```
