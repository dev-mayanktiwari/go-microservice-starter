# Go Microservices Boilerplate

A production-ready, cloud-native microservices architecture built with Go, following Clean Architecture and Domain-Driven Design principles.

## Architecture Overview

This system consists of:
- **3 gRPC Microservices**: User, Product, Order services
- **GraphQL API Gateway**: Aggregates data from microservices
- **Next.js Frontend**: Modern React-based UI
- **PostgreSQL Databases**: One per microservice
- **Docker**: Containerized services
- **Kubernetes**: Production deployment manifests

## Quick Start

### Prerequisites
- Go 1.21+
- Docker & Docker Compose
- Node.js 18+
- Protocol Buffers compiler (optional, for development)

### 1. Clone and Setup
```bash
git clone <repository>
cd go-microservice
```

### 2. Start Everything Locally
```bash
make run-local
```

This single command will:
- Build all Docker images
- Start PostgreSQL databases
- Launch all microservices
- Start the GraphQL gateway
- Run the Next.js frontend

### 3. Access the Application
- **Frontend**: http://localhost:3000
- **GraphQL Playground**: http://localhost:8080
- **API Gateway**: http://localhost:8080/query

## Architecture Decisions

### Service-First Folder Structure

I chose a **service-first** architecture over layer-first for the following reasons:

```
services/
├── user-service/       # Complete domain boundary
├── product-service/    # Self-contained service
└── order-service/      # Independent deployment unit
```

**Why Service-First?**
1. **High Cohesion**: Each service contains all its layers (API, business logic, data access)
2. **Low Coupling**: Services can be developed, tested, and deployed independently
3. **Team Ownership**: Clear service boundaries allow teams to own entire domains
4. **Scalability**: Individual services can be scaled based on their specific needs

### Technology Choices

#### gRPC for Internal Communication
- **High Performance**: Binary protocol with HTTP/2
- **Type Safety**: Protocol buffers provide strong contracts
- **Code Generation**: Automatic client/server code generation
- **Streaming**: Built-in support for streaming RPCs

#### GraphQL for External API
- **Single Entry Point**: Simplifies client development
- **Flexible Queries**: Clients request exactly what they need
- **Schema Stitching**: Combines multiple microservices seamlessly
- **Real-time**: Built-in subscription support

#### PostgreSQL per Service
- **Data Isolation**: Each service owns its data
- **Independent Evolution**: Schema changes don't affect other services
- **Fault Isolation**: Database issues are contained to single services
- **Compliance**: Easier to implement data regulations per domain

### Clean Architecture Implementation

Each microservice follows Clean Architecture:

```
internal/
├── models/        # Entities (domain models)
├── repository/    # Data access interface
├── service/       # Business logic (use cases)
├── server/        # Infrastructure (gRPC server)
└── config/        # Configuration management
```

**Benefits:**
- **Testability**: Easy to mock dependencies
- **Flexibility**: Can swap implementations without changing business logic
- **Maintainability**: Clear separation of concerns
- **Independence**: Core business logic has no external dependencies

### Configuration Strategy

All configuration is injected via environment variables using Viper:
- **12-Factor App Compliance**: Configuration in environment
- **Container-Friendly**: Easy to configure in Docker/Kubernetes
- **Development/Production Parity**: Same configuration mechanism everywhere

### Containerization Strategy

Multi-stage Docker builds for all Go services:
```dockerfile
FROM golang:1.21-alpine AS builder
# Build stage - includes dev tools

FROM alpine:latest
# Runtime stage - minimal production image
```

**Advantages:**
- **Security**: Minimal attack surface with alpine base
- **Size**: Small production images
- **Performance**: Fast startup times
- **Caching**: Optimized layer caching

## Development Workflow

### Daily Development
```bash
make dev          # Proto generation + build + tidy
make run-local    # Start everything locally
make stop-local   # Stop local environment
```

### Code Quality
```bash
make lint         # Run linting on all services
make test         # Run all tests
make tidy         # Clean up Go modules
```

### Production Deployment
```bash
make docker-build # Build production images
make k8s-deploy   # Deploy to Kubernetes
```

## Service Details

### User Service (Port 50051)
- **Domain**: User management
- **Database**: user_db (PostgreSQL)
- **Operations**: CRUD operations for users
- **Models**: User entity with email uniqueness

### Product Service (Port 50052)
- **Domain**: Product catalog
- **Database**: product_db (PostgreSQL)  
- **Operations**: Product management, inventory tracking
- **Models**: Product entity with categories and stock

### Order Service (Port 50053)
- **Domain**: Order processing
- **Database**: order_db (PostgreSQL)
- **Operations**: Order lifecycle management
- **Models**: Order and OrderItem entities

### GraphQL Gateway (Port 8080)
- **Purpose**: Public API aggregation
- **Features**: Query optimization, authentication point
- **Schema**: Unified view of all microservices
- **Implementation**: gqlgen with resolvers

## Database Design

Each service has its own PostgreSQL instance:
- **User DB** (Port 5432): User profiles and authentication
- **Product DB** (Port 5433): Product catalog and inventory
- **Order DB** (Port 5434): Orders and order items

**Design Principles:**
- No shared databases between services
- Foreign keys only within service boundaries
- Event-driven communication for cross-service data needs
- GORM for ORM with auto-migrations

## Production Considerations

### Monitoring & Observability
- Health checks on all services
- Structured logging with correlation IDs
- Metrics endpoints for Prometheus
- Distributed tracing ready (OpenTelemetry)

### Security
- No hardcoded secrets
- Minimal container images
- Network segmentation in Kubernetes
- Input validation at API boundaries

### Scalability
- Horizontal scaling via Kubernetes
- Database connection pooling
- Graceful shutdown handling
- Resource limits and requests defined

### Deployment
- Rolling updates with zero downtime
- Database migrations as init containers
- Configuration via ConfigMaps/Secrets
- Ingress with TLS termination

## Testing Strategy

Each service includes:
- **Unit Tests**: Business logic testing
- **Integration Tests**: Database integration
- **Contract Tests**: gRPC interface validation
- **E2E Tests**: Full workflow validation

Run tests:
```bash
make test  # All services
cd services/user-service && go test ./...  # Specific service
```

## Extending the System

### Adding a New Service
1. Create service directory under `services/`
2. Define protobuf in `protos/`
3. Implement Clean Architecture structure
4. Add Docker and Kubernetes manifests
5. Update Makefile and docker-compose.yml

### Adding New Endpoints
1. Update protobuf definition
2. Run `make proto-gen`
3. Implement business logic in service layer
4. Add resolver in GraphQL gateway
5. Update frontend queries

## Performance Characteristics

- **gRPC Services**: ~10ms response time
- **GraphQL Gateway**: <50ms aggregation time  
- **Database**: Connection pooled for efficiency
- **Frontend**: Static generation + client-side hydration

## Troubleshooting

### Common Issues

1. **Port Conflicts**: Ensure ports 3000, 8080, 5432-5434, 50051-50053 are free
2. **Docker Memory**: Increase Docker memory if containers fail to start
3. **Proto Generation**: Install protoc and protoc-gen-go tools
4. **Database Connections**: Check database health with `docker-compose logs`

### Debugging
```bash
# Check service logs
docker-compose logs user-service

# Check service health
curl http://localhost:8080/

# Database connection test
docker-compose exec user-db psql -U postgres -d user_db
```

## Contributing

1. Follow Clean Architecture patterns
2. Write tests for new functionality
3. Update documentation
4. Run `make lint` before committing
5. Use conventional commit messages

## License

MIT License - see LICENSE file for details.

---

This boilerplate provides a solid foundation for building scalable, maintainable microservices. The architecture decisions prioritize developer experience, operational simplicity, and production readiness while maintaining flexibility for future growth.