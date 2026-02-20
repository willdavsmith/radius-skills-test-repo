extension radius
extension radiusData
extension radiusCompute

// -------------------------------------------------------
// Parameters (injected automatically by rad CLI)
// -------------------------------------------------------

@description('The Radius Environment ID. Injected automatically by the rad CLI.')
param environment string

@description('The Radius Application ID. Injected automatically by the rad CLI.')
param application string

// -------------------------------------------------------
// Portable Resources (backed by Recipes)
// -------------------------------------------------------

resource postgres 'Radius.Data/postgreSqlDatabases@2025-08-01-preview' = {
  name: 'postgres'
  properties: {
    environment: environment
    application: application
    size: 'S'
  }
}

resource redisCache 'Radius.Data/redisCaches@2025-08-01-preview' = {
  name: 'redis'
  properties: {
    environment: environment
    application: application
    size: 'S'
  }
}

// -------------------------------------------------------
// Backend Container (Go API)
// -------------------------------------------------------

resource backend 'Radius.Compute/containers@2025-08-01-preview' = {
  name: 'backend'
  properties: {
    environment: environment
    application: application
    containers: {
      backend: {
        image: 'host.docker.internal:5001/todoapp-backend:latest'
        ports: {
          api: {
            containerPort: 8080
          }
        }
      }
    }
    connections: {
      postgres: {
        source: postgres.id
      }
      redis: {
        source: redisCache.id
      }
    }
  }
}

// -------------------------------------------------------
// Frontend Container (Node.js)
// -------------------------------------------------------

resource frontend 'Radius.Compute/containers@2025-08-01-preview' = {
  name: 'frontend'
  properties: {
    environment: environment
    application: application
    containers: {
      frontend: {
        image: 'host.docker.internal:5001/todoapp-frontend:latest'
        ports: {
          web: {
            containerPort: 3000
          }
        }
      }
    }
    connections: {
      backend: {
        source: backend.id
      }
    }
  }
}
