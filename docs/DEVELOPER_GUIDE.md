# Developer Guide: Go Microservices Project

This guide will teach you how to operate, understand, and modify this microservices project.

## 📁 Project Structure Overview

```
go-microservice/
├── services/              # Service-first architecture
│   ├── gateway/          # GraphQL API Gateway (Port 8080)
│   ├── user-service/     # User domain service (Port 50051)
│   ├── product-service/  # Product domain service (Port 50052)
│   └── order-service/    # Order domain service (Port 50053)
├── frontend/             # Next.js React application (Port 3000)
├── protos/              # Protocol Buffer definitions
├── k8s/                 # Kubernetes deployment manifests
├── docker-compose.yml   # Local development orchestration
└── Makefile            # Development automation
```

## 🔄 How Data Flows Through The System

### Request Flow:
1. **Frontend (Next.js)** → GraphQL query → **Gateway**
2. **Gateway** → gRPC calls → **Microservices**
3. **Microservices** → PostgreSQL → Data retrieval
4. **Microservices** → gRPC response → **Gateway**
5. **Gateway** → GraphQL response → **Frontend**

### Example: Creating a User
```
Frontend Form → GraphQL Mutation → Gateway → User Service gRPC → PostgreSQL
```

## 🛠️ Development Workflow

### Daily Development Commands

```bash
# Start everything locally (with databases)
make run-local

# Stop everything
make stop-local

# Build all services
make build

# Run tests
make test

# Clean up and tidy dependencies
make tidy

# Check what you can do
make help
```

## 🎯 How Each Service Works

### 1. User Service (`services/user-service/`)

**Purpose**: Manages user data and authentication

**Structure**:
```
user-service/
├── main.go              # Entry point
├── internal/
│   ├── config/         # Configuration management
│   ├── models/         # User data structures (GORM)
│   ├── repository/     # Database access layer
│   ├── service/        # Business logic (gRPC handlers)
│   └── server/         # gRPC server setup
└── proto/              # Generated protobuf code
```

**Key Files to Modify**:
- `internal/models/user.go` - Change user data structure
- `internal/service/user.go` - Modify business logic
- `internal/repository/user.go` - Update database queries

### 2. Product Service (`services/product-service/`)

**Purpose**: Manages product catalog and inventory

**Similar structure to user service**

### 3. Order Service (`services/order-service/`)

**Purpose**: Handles order processing and management

**Similar structure to user service**

### 4. Gateway (`services/gateway/`)

**Purpose**: GraphQL API that aggregates data from microservices

**Structure**:
```
gateway/
├── main.go
├── schema.graphql       # GraphQL schema definition
├── graph/
│   ├── resolver.go      # Resolver setup
│   └── schema.resolvers.go  # GraphQL resolvers
└── internal/clients/    # gRPC client connections
```

### 5. Frontend (`frontend/`)

**Purpose**: React/Next.js user interface

**Structure**:
```
frontend/
├── src/
│   ├── pages/          # Next.js pages
│   ├── components/     # React components
│   ├── lib/            # Apollo GraphQL setup
│   └── graphql/        # GraphQL queries
```

## 🔧 Common Development Tasks

### Adding a New Field to User

1. **Update Protocol Buffer** (`protos/user/user.proto`):
```protobuf
message User {
    uint32 id = 1;
    string name = 2;
    string email = 3;
    string phone = 4;
    string address = 5;  // NEW FIELD
    // ...
}
```

2. **Regenerate Proto Code**:
```bash
make proto-gen
```

3. **Update Database Model** (`services/user-service/internal/models/user.go`):
```go
type User struct {
    ID      uint   `gorm:"primaryKey"`
    Name    string `gorm:"not null"`
    Email   string `gorm:"unique;not null"`
    Phone   string
    Address string  // NEW FIELD
    // ...
}
```

4. **Update Service Logic** (`services/user-service/internal/service/user.go`):
```go
// Update CreateUser, UpdateUser methods to handle new field
```

5. **Update GraphQL Schema** (`services/gateway/schema.graphql`):
```graphql
type User {
  id: ID!
  name: String!
  email: String!
  phone: String!
  address: String!  # NEW FIELD
  # ...
}
```

6. **Update Frontend Queries** (`frontend/src/graphql/queries.ts`):
```typescript
export const GET_USERS = gql`
  query GetUsers {
    users {
      id
      name
      email
      phone
      address  // NEW FIELD
    }
  }
`
```

### Adding a New Microservice

1. **Create Service Directory**:
```bash
mkdir services/notification-service
```

2. **Copy Structure** from existing service:
```bash
cp -r services/user-service/* services/notification-service/
```

3. **Update Configurations**:
- Change module name in `go.mod`
- Update ports and service names
- Modify database configurations

4. **Define Protocol Buffer** (`protos/notification/notification.proto`)

5. **Update Docker Compose** (`docker-compose.yml`):
```yaml
notification-service:
  build:
    context: ./services/notification-service
  ports:
    - "50054:50054"
  # ...
```

6. **Add to Makefile** build targets

### Modifying the Database

**Auto Migration** (Recommended for development):
```go
// In server/grpc.go
db.AutoMigrate(&models.User{}, &models.NewModel{})
```

**Manual Migration** (For production):
```bash
# Create migration files
# Apply with database migration tool
```

## 🐞 Debugging and Troubleshooting

### Check Service Health

```bash
# Check if service is running
curl http://localhost:8080/  # Gateway
curl http://localhost:50051  # User Service (gRPC)

# Check logs
docker-compose logs user-service
docker-compose logs gateway
```

### Common Issues

1. **Port Conflicts**:
```bash
# Find process using port
lsof -i :8080
kill -9 <PID>
```

2. **Database Connection Issues**:
```bash
# Check database status
docker-compose logs user-db
```

3. **gRPC Connection Errors**:
- Verify service addresses in gateway clients
- Check firewall/network settings
- Ensure services start in correct order

### Development Tips

**Hot Reloading**:
```bash
# Use air for Go hot reload
go install github.com/cosmtrek/air@latest
cd services/user-service && air

# Frontend hot reload
cd frontend && npm run dev
```

**Database Inspection**:
```bash
# Connect to database
docker-compose exec user-db psql -U postgres -d user_db
```

## 📊 Understanding the Architecture

### Why Service-First Structure?
- Each service is **completely independent**
- Teams can work on different services without conflicts
- Services can be **deployed independently**
- Clear **domain boundaries**

### Why gRPC Internally?
- **High performance** binary protocol
- **Type safety** with protocol buffers
- **Code generation** in multiple languages
- **Streaming support** for real-time features

### Why GraphQL Externally?
- **Single endpoint** for clients
- **Flexible queries** - clients request exactly what they need
- **Real-time subscriptions** support
- **Schema stitching** combines multiple services

### Database per Service Pattern
- **Data isolation** - no shared databases
- **Independent scaling** per service
- **Technology diversity** - each service can use different databases
- **Fault isolation** - database issues don't cascade

## 🔄 Development Lifecycle

### 1. Planning Phase
- Define service boundaries
- Design API contracts (protobuf)
- Plan database schemas

### 2. Development Phase
```bash
# Create feature branch
git checkout -b feature/new-feature

# Make changes
# Test locally
make run-local

# Build and test
make build
make test
```

### 3. Testing Phase
```bash
# Run local tests
./test-local.sh

# Integration testing with Docker
make run-local
# Test with Postman/GraphQL Playground
```

### 4. Deployment Phase
```bash
# Build Docker images
make docker-build

# Deploy to Kubernetes
make k8s-deploy
```

## 📝 Configuration Management

### Environment Variables

**User Service**:
```bash
USER_SERVICE_PORT=50051
USER_SERVICE_DB_HOST=localhost
USER_SERVICE_DB_USER=postgres
# etc...
```

**Gateway**:
```bash
PORT=8080
USER_SERVICE_ADDR=user-service:50051
PRODUCT_SERVICE_ADDR=product-service:50052
```

### Configuration Files

**Viper Config** (automatic environment binding):
```go
viper.SetDefault("server.port", "50051")
viper.BindEnv("server.port", "USER_SERVICE_PORT")
```

## 🚀 Advanced Topics

### Adding Authentication
1. Create JWT middleware in gateway
2. Add user authentication service
3. Protect GraphQL resolvers
4. Update frontend with auth context

### Adding Caching
1. Redis for session storage
2. In-memory caching in services
3. GraphQL query caching

### Adding Monitoring
1. Prometheus metrics
2. Jaeger tracing
3. ELK stack for logging

### Scaling Services
1. Horizontal scaling with Kubernetes
2. Database read replicas
3. Load balancing strategies
4. Service mesh (Istio)

## 📚 Key Commands Reference

```bash
# Development
make dev              # Setup development environment
make run-local        # Start with Docker Compose
make stop-local       # Stop Docker Compose

# Building
make build           # Build all services
make docker-build    # Build Docker images
make proto-gen       # Generate protobuf code

# Maintenance
make tidy           # Clean dependencies
make lint           # Run linting
make test           # Run tests
make clean          # Clean up artifacts

# Deployment
make k8s-deploy     # Deploy to Kubernetes
make k8s-delete     # Delete from Kubernetes
```

This architecture gives you **maximum flexibility** for growth while maintaining **clear boundaries** between services. Each service can evolve independently, use different technologies, and scale based on its specific needs.

Start with small changes and gradually work up to larger modifications as you become comfortable with the structure!