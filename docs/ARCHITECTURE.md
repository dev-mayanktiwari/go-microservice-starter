# 🏗️ Architecture Deep Dive

## Visual System Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                          FRONTEND LAYER                         │
│  ┌─────────────────┐    ┌─────────────────┐    ┌──────────────┐ │
│  │   Next.js App   │    │  React Components │   │ Apollo Client │ │
│  │   Port: 3000    │────│   User Interface  │───│ GraphQL Cache │ │
│  └─────────────────┘    └─────────────────┘    └──────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                    │ HTTP/GraphQL
                                    │ Port 8080
┌─────────────────────────────────────────────────────────────────┐
│                         API GATEWAY LAYER                       │
│  ┌─────────────────┐    ┌─────────────────┐    ┌──────────────┐ │
│  │  GraphQL Server │────│   Resolvers     │────│ gRPC Clients │ │
│  │   (gqlgen)      │    │ Schema Stitching│    │   Aggregator │ │
│  └─────────────────┘    └─────────────────┘    └──────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                    │ gRPC
                     ┌──────────────┼──────────────┐
                     │              │              │
                     │              │              │
                  Port 50051    Port 50052    Port 50053
┌─────────────────────────────────────────────────────────────────┐
│                      MICROSERVICES LAYER                        │
│ ┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐    │
│ │  USER SERVICE   │ │ PRODUCT SERVICE │ │ ORDER SERVICE   │    │
│ │                 │ │                 │ │                 │    │
│ │ ┌─────────────┐ │ │ ┌─────────────┐ │ │ ┌─────────────┐ │    │
│ │ │gRPC Server  │ │ │ │gRPC Server  │ │ │ │gRPC Server  │ │    │
│ │ └─────────────┘ │ │ └─────────────┘ │ │ └─────────────┘ │    │
│ │ ┌─────────────┐ │ │ ┌─────────────┐ │ │ ┌─────────────┐ │    │
│ │ │Business     │ │ │ │Business     │ │ │ │Business     │ │    │
│ │ │Logic        │ │ │ │Logic        │ │ │ │Logic        │ │    │
│ │ └─────────────┘ │ │ └─────────────┘ │ │ └─────────────┘ │    │
│ │ ┌─────────────┐ │ │ ┌─────────────┐ │ │ ┌─────────────┐ │    │
│ │ │Repository   │ │ │ │Repository   │ │ │ │Repository   │ │    │
│ │ │(GORM)       │ │ │ │(GORM)       │ │ │ │(GORM)       │ │    │
│ │ └─────────────┘ │ │ └─────────────┘ │ │ └─────────────┘ │    │
│ └─────────────────┘ └─────────────────┘ └─────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
                     │              │              │
                  Port 5432     Port 5433     Port 5434
┌─────────────────────────────────────────────────────────────────┐
│                        DATABASE LAYER                           │
│ ┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐    │
│ │   PostgreSQL    │ │   PostgreSQL    │ │   PostgreSQL    │    │
│ │    user_db      │ │   product_db    │ │    order_db     │    │
│ │                 │ │                 │ │                 │    │
│ │  ┌───────────┐  │ │  ┌───────────┐  │ │  ┌───────────┐  │    │
│ │  │   users   │  │ │  │ products  │  │ │  │  orders   │  │    │
│ │  │   table   │  │ │  │   table   │  │ │  │   table   │  │    │
│ │  └───────────┘  │ │  └───────────┘  │ │  └───────────┘  │    │
│ └─────────────────┘ └─────────────────┘ └─────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
```

## Request Flow Examples

### 1. User Registration Flow

```
Frontend Component
    │ 1. User fills form
    │ 2. Calls GraphQL mutation
    ▼
GraphQL Gateway
    │ 3. Receives CreateUser mutation
    │ 4. Validates input
    │ 5. Calls User Service via gRPC
    ▼
User Service
    │ 6. Validates business rules
    │ 7. Checks email uniqueness
    │ 8. Calls repository layer
    ▼
Database (PostgreSQL)
    │ 9. Inserts user record
    │ 10. Returns created user
    ▲
User Service
    │ 11. Converts to protobuf
    │ 12. Returns gRPC response
    ▲
GraphQL Gateway
    │ 13. Converts to GraphQL response
    │ 14. Returns to frontend
    ▲
Frontend Component
    │ 15. Updates UI state
    │ 16. Shows success message
```

### 2. Order Creation with Cross-Service Communication

```
Frontend
    │ CreateOrder mutation
    ▼
Gateway
    │ Validates order request
    ▼
Order Service
    │ 1. Validates user exists
    ├─────────────────────────┐
    │                         ▼
    │                    User Service
    │                         │ GetUser(userId)
    │                         │ Returns user data
    │                         ▼
    │ 2. Validates products   ←─────┘
    ├─────────────────────────┐
    │                         ▼
    │                  Product Service  
    │                         │ GetProducts(productIds)
    │                         │ Returns product data & prices
    │                         ▼
    │ 3. Creates order        ←─────┘
    │ 4. Saves to database
    ▼
Order Database
```

## Service Boundaries & Responsibilities

### 🧑 User Service Domain
```
Responsibilities:
├── User authentication
├── Profile management  
├── User preferences
└── Account lifecycle

Data Owned:
├── User personal info
├── Login credentials
├── User preferences
└── Account status

External Dependencies: None
```

### 📦 Product Service Domain  
```
Responsibilities:
├── Product catalog
├── Inventory management
├── Pricing rules
└── Product categories

Data Owned:
├── Product details
├── Stock quantities  
├── Pricing information
└── Product categories

External Dependencies: None
```

### 🛒 Order Service Domain
```
Responsibilities:
├── Order processing
├── Order lifecycle
├── Payment coordination
└── Order history

Data Owned:
├── Order details
├── Order items
├── Order status
└── Payment status

External Dependencies:
├── User Service (user validation)
└── Product Service (product/price validation)
```

## Data Flow Patterns

### 1. Command Pattern (Writes)
```
Client Request → Gateway → Service → Database → Response
```

### 2. Query Pattern (Reads)
```
Client Query → Gateway → Service(s) → Database(s) → Aggregated Response
```

### 3. Cross-Service Communication
```
Service A → gRPC Call → Service B → Response → Service A
```

## Technology Stack Layers

### Frontend Tier
```
┌─────────────────┐
│    Next.js      │ ← React Framework
├─────────────────┤  
│  Apollo Client  │ ← GraphQL Client
├─────────────────┤
│   TypeScript    │ ← Type Safety
├─────────────────┤
│  Tailwind CSS   │ ← Styling
└─────────────────┘
```

### Gateway Tier
```
┌─────────────────┐
│    gqlgen       │ ← GraphQL Server
├─────────────────┤
│  HTTP Server    │ ← Web Server
├─────────────────┤  
│  gRPC Clients   │ ← Service Communication
└─────────────────┘
```

### Service Tier (Per Service)
```
┌─────────────────┐
│   gRPC Server   │ ← API Layer
├─────────────────┤
│ Business Logic  │ ← Domain Layer
├─────────────────┤
│   Repository    │ ← Data Access Layer
├─────────────────┤
│     GORM        │ ← ORM
├─────────────────┤
│  PostgreSQL     │ ← Database Driver
└─────────────────┘
```

## Configuration Management

### Environment-Based Config
```
Development     Staging        Production
     │              │              │
     ▼              ▼              ▼
Local Config    Stage Config   Prod Config
     │              │              │
     ▼              ▼              ▼
Local DB       Stage DB       Prod DB
Local Ports    Stage Ports    Prod Ports
Local Hosts    Stage Hosts    Prod Hosts
```

### Config Hierarchy
```
1. Environment Variables (Highest Priority)
   ├── USER_SERVICE_DB_HOST=prod-db.example.com
   └── USER_SERVICE_PORT=50051

2. Configuration Files  
   ├── config.yaml
   └── config.json

3. Default Values (Lowest Priority)
   ├── Port: 50051
   └── Host: localhost
```

## Deployment Architecture

### Docker Compose (Development)
```
┌─────────────────────────────────────────────────────────────────┐
│                     Docker Host                                 │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐              │
│  │   Frontend  │ │   Gateway   │ │   Services  │              │
│  │  Container  │ │  Container  │ │  Containers │              │
│  └─────────────┘ └─────────────┘ └─────────────┘              │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐              │
│  │  User DB    │ │ Product DB  │ │  Order DB   │              │
│  │  Container  │ │  Container  │ │  Container  │              │
│  └─────────────┘ └─────────────┘ └─────────────┘              │
│                                                                │
│  Docker Network: microservice-network                          │
└─────────────────────────────────────────────────────────────────┘
```

### Kubernetes (Production)
```
┌─────────────────────────────────────────────────────────────────┐
│                      Kubernetes Cluster                         │
│                                                                 │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                        Ingress                               ││
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐           ││
│  │  │   Gateway   │ │   Gateway   │ │   Frontend  │           ││
│  │  │   Pod       │ │   Pod       │ │    Pod      │           ││
│  │  └─────────────┘ └─────────────┘ └─────────────┘           ││
│  └─────────────────────────────────────────────────────────────┘│
│                                                                 │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                       Services                               ││
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐           ││
│  │  │    User     │ │   Product   │ │    Order    │           ││
│  │  │   Service   │ │   Service   │ │   Service   │           ││
│  │  │    Pods     │ │    Pods     │ │    Pods     │           ││
│  │  └─────────────┘ └─────────────┘ └─────────────┘           ││
│  └─────────────────────────────────────────────────────────────┘│
│                                                                 │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                      Databases                               ││
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐           ││
│  │  │   User DB   │ │ Product DB  │ │  Order DB   │           ││
│  │  │ StatefulSet │ │ StatefulSet │ │ StatefulSet │           ││
│  │  └─────────────┘ └─────────────┘ └─────────────┘           ││
│  └─────────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────────┘
```

## Security Boundaries

### Network Security
```
Internet → Load Balancer → Gateway → Internal Network → Services
   │            │             │            │              │
   HTTPS       TLS        GraphQL      gRPC (TLS)      Database
   │            │             │            │              │
   WAF      Rate Limit    JWT Auth    mTLS (optional)   Encrypted
```

### Service-to-Service Security
```
┌─────────────────┐    Mutual TLS    ┌─────────────────┐
│    Gateway      │◄──────────────────│  User Service   │
│                 │                   │                 │  
│  ┌───────────┐  │    Service Mesh   │  ┌───────────┐  │
│  │JWT Verify │  │   (Istio/Envoy)   │  │  Business │  │
│  └───────────┘  │                   │  │   Logic   │  │
└─────────────────┘                   └─────────────────┘
```

This architecture provides:
- **🔒 Security**: Multiple layers of protection
- **📈 Scalability**: Each service scales independently  
- **🛡️ Fault Tolerance**: Service failures don't cascade
- **🔧 Maintainability**: Clear separation of concerns
- **🚀 Development Speed**: Teams work independently
- **📊 Observability**: Each layer can be monitored

The key insight is that **each service is a complete, independent application** with its own database, business logic, and API. The gateway simply orchestrates them into a unified experience for clients.