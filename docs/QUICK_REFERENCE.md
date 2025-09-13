# 🚀 Quick Reference Card

## Essential Commands

```bash
# 🏃 Quick Start
make run-local          # Start everything with Docker
make stop-local         # Stop everything

# 🔧 Development
make build              # Build all services
make dev                # Setup dev environment
make tidy               # Clean dependencies
./test-local.sh         # Test without Docker

# 🔄 Code Generation
make proto-gen          # Generate gRPC code from .proto files

# 🧪 Testing
make test               # Run all tests
make lint               # Run linters
```

## Service Ports

| Service | Port | Protocol | URL |
|---------|------|----------|-----|
| Gateway | 8080 | HTTP/GraphQL | http://localhost:8080 |
| User Service | 50051 | gRPC | localhost:50051 |
| Product Service | 50052 | gRPC | localhost:50052 |
| Order Service | 50053 | gRPC | localhost:50053 |
| Frontend | 3000 | HTTP | http://localhost:3000 |
| User DB | 5432 | PostgreSQL | localhost:5432 |
| Product DB | 5433 | PostgreSQL | localhost:5433 |
| Order DB | 5434 | PostgreSQL | localhost:5434 |

## File Changes Checklist

### Adding a New Field
1. `protos/[service]/[service].proto` - Protocol definition
2. `make proto-gen` - Regenerate code
3. `services/[service]/internal/models/` - Database model
4. `services/[service]/internal/service/` - Business logic
5. `services/gateway/schema.graphql` - GraphQL schema
6. `services/gateway/graph/schema.resolvers.go` - GraphQL resolvers
7. `frontend/src/graphql/queries.ts` - Frontend queries
8. `frontend/src/components/` - UI components

### Adding a New Endpoint
1. `protos/[service]/[service].proto` - Add RPC method
2. `make proto-gen` - Regenerate
3. `services/[service]/internal/repository/` - Database access
4. `services/[service]/internal/service/` - Implement method
5. `services/gateway/schema.graphql` - Add GraphQL field
6. `services/gateway/graph/schema.resolvers.go` - Implement resolver

## Common Code Snippets

### Protocol Buffer Field Types
```protobuf
string name = 1;                    // Text
uint32 id = 2;                     // Number
bool active = 3;                   // Boolean
repeated string tags = 4;          // Array
google.protobuf.Timestamp date = 5; // Date/Time
```

### GORM Model Tags
```go
type User struct {
    ID    uint   `gorm:"primaryKey"`           // Primary key
    Name  string `gorm:"not null"`             // Required
    Email string `gorm:"unique;not null"`      // Unique + required
    Phone string `gorm:"default:'pending'"`    // Default value
    Age   int    `gorm:"check:age > 0"`       // Validation
}
```

### GraphQL Schema Types
```graphql
type User {
  id: ID!           # Required ID
  name: String!     # Required string
  age: Int          # Optional integer
  active: Boolean!  # Required boolean
  tags: [String!]!  # Required array of required strings
}
```

## Error Debugging

### Service Won't Start
```bash
# Check port conflicts
lsof -i :8080

# Check logs
docker-compose logs [service-name]

# Check dependencies
make tidy
```

### Database Connection Issues
```bash
# Check database status
docker-compose ps
docker-compose logs user-db

# Connect manually
docker-compose exec user-db psql -U postgres -d user_db
```

### gRPC Connection Errors
```bash
# Test gRPC service
grpcurl -plaintext localhost:50051 list

# Check service health
curl http://localhost:50051
```

## GraphQL Testing

### Playground Queries
```graphql
# Get all users
query {
  users {
    id
    name
    email
    status
  }
}

# Create user
mutation {
  createUser(input: {
    name: "John Doe"
    email: "john@example.com"
    phone: "+1234567890"
    status: "active"
  }) {
    id
    name
    email
  }
}

# Get user by ID
query {
  user(id: "1") {
    id
    name
    email
  }
}
```

## Directory Navigation

```bash
# Quick navigation
cd services/user-service      # User service
cd services/gateway          # GraphQL gateway  
cd frontend                  # React app
cd protos                    # Protocol definitions
cd k8s                       # Kubernetes configs

# Service internals
cd services/user-service/internal/
├── config/      # Configuration
├── models/      # Database models
├── repository/  # Data access
├── service/     # Business logic
└── server/      # gRPC server
```

## Environment Variables

### User Service
```bash
USER_SERVICE_PORT=50051
USER_SERVICE_DB_HOST=localhost
USER_SERVICE_DB_USER=postgres
USER_SERVICE_DB_PASSWORD=postgres
USER_SERVICE_DB_NAME=user_db
```

### Gateway
```bash
PORT=8080
USER_SERVICE_ADDR=localhost:50051
PRODUCT_SERVICE_ADDR=localhost:50052
ORDER_SERVICE_ADDR=localhost:50053
```

## Docker Commands

```bash
# Individual service
docker build -t user-service ./services/user-service

# All services
make docker-build

# Run with compose
docker-compose up -d
docker-compose down
docker-compose logs -f [service]

# Database access
docker-compose exec user-db psql -U postgres -d user_db
```

## Kubernetes Commands

```bash
# Deploy all
make k8s-deploy

# Individual deployment
kubectl apply -f k8s/user-service/

# Check status
kubectl get pods
kubectl get services
kubectl logs deployment/user-service

# Clean up
make k8s-delete
```

## Emergency Fixes

### Reset Everything
```bash
make clean
make docker-build
make run-local
```

### Fix Dependencies
```bash
make tidy
go mod download
```

### Regenerate Code
```bash
make proto-gen
```

### Check Service Health
```bash
# All services
make run-local
curl http://localhost:8080/     # Gateway
curl http://localhost:3000/     # Frontend

# Individual testing
./test-local.sh
```

---

**💡 Pro Tip**: Keep this reference open while developing. Most operations are just variations of these patterns!

**🔥 Hot Keys**:
- `make run-local` - Your best friend for full stack testing
- `make build` - Quick compile check
- `./test-local.sh` - Fast local verification