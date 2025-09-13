# 🎯 Hands-On Tutorial: Making Your First Changes

Let's walk through **real examples** of common changes you'll make to this project.

## 🚀 Exercise 1: Add a "Status" Field to Users

This will teach you the **complete flow** from backend to frontend.

### Step 1: Update the Protocol Buffer Contract

**File**: `protos/user/user.proto`

```protobuf
message User {
    uint32 id = 1;
    string name = 2;
    string email = 3;
    string phone = 4;
    string status = 5;  // 👈 ADD THIS LINE
    google.protobuf.Timestamp created_at = 6;  // 👈 UPDATE NUMBERS
    google.protobuf.Timestamp updated_at = 7;  // 👈 UPDATE NUMBERS
}

message CreateUserRequest {
    string name = 1;
    string email = 2;
    string phone = 3;
    string status = 4;  // 👈 ADD THIS LINE
}

message UpdateUserRequest {
    uint32 id = 1;
    string name = 2;
    string email = 3;
    string phone = 4;
    string status = 5;  // 👈 ADD THIS LINE
}
```

**Why**: Protocol buffers define the contract between services. This is the **source of truth**.

### Step 2: Regenerate Protocol Buffer Code

```bash
make proto-gen
```

**What happens**: This updates the generated Go code in `services/user-service/proto/user/`

### Step 3: Update the Database Model

**File**: `services/user-service/internal/models/user.go`

```go
type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"not null"`
	Email     string         `json:"email" gorm:"unique;not null"`
	Phone     string         `json:"phone"`
	Status    string         `json:"status" gorm:"default:'active'"` // 👈 ADD THIS
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}
```

**Why**: GORM needs to know about the new field for database operations.

### Step 4: Update the Service Logic

**File**: `services/user-service/internal/service/user.go`

Find the `CreateUser` method and add:

```go
user := &models.User{
	Name:   req.Name,
	Email:  req.Email,
	Phone:  req.Phone,
	Status: req.Status, // 👈 ADD THIS LINE
}
```

Find the `UpdateUser` method and add:

```go
if req.Status != "" {
	user.Status = req.Status // 👈 ADD THIS BLOCK
}
```

Find the protobuf conversion and add:

```go
return &pb.CreateUserResponse{
	User: &pb.User{
		Id:        uint32(user.ID),
		Name:      user.Name,
		Email:     user.Email,
		Phone:     user.Phone,
		Status:    user.Status, // 👈 ADD THIS LINE
		CreatedAt: timestamppb.New(user.CreatedAt),
		UpdatedAt: timestamppb.New(user.UpdatedAt),
	},
	Message: "User created successfully",
}, nil
```

**Why**: The service layer contains your business logic and data transformations.

### Step 5: Update the GraphQL Schema

**File**: `services/gateway/schema.graphql`

```graphql
type User {
  id: ID!
  name: String!
  email: String!
  phone: String!
  status: String!      # 👈 ADD THIS LINE
  createdAt: Time!
  updatedAt: Time!
}

input CreateUserInput {
  name: String!
  email: String!
  phone: String!
  status: String!      # 👈 ADD THIS LINE
}

input UpdateUserInput {
  name: String
  email: String
  phone: String
  status: String       # 👈 ADD THIS LINE
}
```

### Step 6: Update GraphQL Resolvers

**File**: `services/gateway/graph/schema.resolvers.go`

Find the `CreateUser` resolver and add:

```go
req := &clients.CreateUserRequest{
	Name:   input.Name,
	Email:  input.Email,
	Phone:  input.Phone,
	Status: input.Status, // 👈 ADD THIS LINE
}
```

Find the `UpdateUser` resolver and add:

```go
if input.Status != nil {
	req.Status = *input.Status // 👈 ADD THIS BLOCK
}
```

Find the response mapping and add:

```go
return &model.User{
	ID:        fmt.Sprintf("%d", resp.User.Id),
	Name:      resp.User.Name,
	Email:     resp.User.Email,
	Phone:     resp.User.Phone,
	Status:    resp.User.Status, // 👈 ADD THIS LINE
	CreatedAt: resp.User.CreatedAt.AsTime(),
	UpdatedAt: resp.User.UpdatedAt.AsTime(),
}, nil
```

### Step 7: Update Frontend GraphQL Queries

**File**: `frontend/src/graphql/queries.ts`

```typescript
export const GET_USERS = gql`
  query GetUsers($limit: Int, $offset: Int) {
    users(limit: $limit, offset: $offset) {
      id
      name
      email
      phone
      status        # 👈 ADD THIS LINE
      createdAt
      updatedAt
    }
  }
`

export const CREATE_USER = gql`
  mutation CreateUser($input: CreateUserInput!) {
    createUser(input: $input) {
      id
      name
      email
      phone
      status        # 👈 ADD THIS LINE
      createdAt
      updatedAt
    }
  }
`
```

### Step 8: Update Frontend Components

**File**: `frontend/src/components/UserList.tsx`

```tsx
// Add status column to table
<th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
  Status    {/* 👈 ADD THIS COLUMN */}
</th>

// Add status cell in table body
<td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
  <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
    user.status === 'active' ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'
  }`}>
    {user.status}    {/* 👈 ADD THIS CELL */}
  </span>
</td>
```

### Step 9: Test Your Changes

```bash
# Build everything
make build

# Start services (you'll need databases running for full test)
make run-local

# Or test individual services
cd services/user-service && ./bin/main
```

**Test the GraphQL endpoint**:
Visit http://localhost:8080 and try:

```graphql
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
    phone
    status
  }
}
```

## 🔧 Exercise 2: Add a New Endpoint

Let's add a "GetUserByEmail" endpoint.

### Step 1: Update Protocol Buffer

**File**: `protos/user/user.proto`

```protobuf
service UserService {
    rpc CreateUser(CreateUserRequest) returns (CreateUserResponse);
    rpc GetUser(GetUserRequest) returns (GetUserResponse);
    rpc GetUserByEmail(GetUserByEmailRequest) returns (GetUserResponse); // 👈 ADD THIS
    // ... other methods
}

message GetUserByEmailRequest {
    string email = 1;
}
```

### Step 2: Regenerate Proto Code

```bash
make proto-gen
```

### Step 3: Update Repository Layer

**File**: `services/user-service/internal/repository/user.go`

```go
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
```

### Step 4: Update Service Layer

**File**: `services/user-service/internal/service/user.go`

```go
func (s *UserService) GetUserByEmail(ctx context.Context, req *pb.GetUserByEmailRequest) (*pb.GetUserResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %v", err)
	}

	return &pb.GetUserResponse{
		User: &pb.User{
			Id:        uint32(user.ID),
			Name:      user.Name,
			Email:     user.Email,
			Phone:     user.Phone,
			Status:    user.Status,
			CreatedAt: timestamppb.New(user.CreatedAt),
			UpdatedAt: timestamppb.New(user.UpdatedAt),
		},
	}, nil
}
```

### Step 5: Update Gateway

**File**: `services/gateway/schema.graphql`

```graphql
type Query {
  user(id: ID!): User
  userByEmail(email: String!): User  # 👈 ADD THIS
  users(limit: Int, offset: Int): [User!]!
  # ... other queries
}
```

**File**: `services/gateway/graph/schema.resolvers.go`

```go
func (r *queryResolver) UserByEmail(ctx context.Context, email string) (*model.User, error) {
	req := &clients.GetUserByEmailRequest{
		Email: email,
	}

	resp, err := r.UserClient.GetUserByEmail(ctx, req)
	if err != nil {
		return nil, err
	}

	return &model.User{
		ID:        fmt.Sprintf("%d", resp.User.Id),
		Name:      resp.User.Name,
		Email:     resp.User.Email,
		Phone:     resp.User.Phone,
		Status:    resp.User.Status,
		CreatedAt: resp.User.CreatedAt.AsTime(),
		UpdatedAt: resp.User.UpdatedAt.AsTime(),
	}, nil
}
```

## 📊 Exercise 3: Add Cross-Service Communication

Let's make orders reference users properly.

### Step 1: Update Order Service

**File**: `services/order-service/internal/service/order.go`

```go
func (s *OrderService) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	// 👇 ADD USER VALIDATION
	// Call user service to validate user exists
	userConn, err := grpc.Dial("user-service:50051", grpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("failed to connect to user service: %v", err)
	}
	defer userConn.Close()

	userClient := userpb.NewUserServiceClient(userConn)
	_, err = userClient.GetUser(ctx, &userpb.GetUserRequest{Id: req.UserId})
	if err != nil {
		return nil, fmt.Errorf("invalid user: %v", err)
	}

	// Continue with order creation...
}
```

## 🐞 Debugging Tips

### 1. Check Service Connections

```bash
# Test gRPC connection
grpcurl -plaintext localhost:50051 list

# Test GraphQL
curl -X POST http://localhost:8080/query \
  -H "Content-Type: application/json" \
  -d '{"query": "{ users { id name email } }"}'
```

### 2. Database Inspection

```bash
# Connect to user database
docker-compose exec user-db psql -U postgres -d user_db

# Check table structure
\d users

# See data
SELECT * FROM users;
```

### 3. Log Inspection

```bash
# Service logs
docker-compose logs -f user-service

# All logs
docker-compose logs -f
```

## 📋 Change Checklist

When making changes, always follow this checklist:

- [ ] **Protocol Buffer** - Update contract first
- [ ] **Regenerate Code** - `make proto-gen`
- [ ] **Database Model** - Update GORM models
- [ ] **Repository Layer** - Update database queries
- [ ] **Service Layer** - Update business logic
- [ ] **GraphQL Schema** - Update external API
- [ ] **GraphQL Resolvers** - Update API implementation
- [ ] **Frontend Queries** - Update client queries
- [ ] **Frontend Components** - Update UI
- [ ] **Test Everything** - `make build && make run-local`

## 🎯 Common Patterns

### Adding Validation
```go
// In service layer
if req.Email == "" {
    return nil, errors.New("email is required")
}

if !isValidEmail(req.Email) {
    return nil, errors.New("invalid email format")
}
```

### Adding Logging
```go
import "log/slog"

slog.Info("Creating user", "email", req.Email)
```

### Adding Metrics
```go
// Add Prometheus metrics
prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "users_created_total",
    },
    []string{"status"},
)
```

## 🚀 Next Steps

1. **Practice**: Try adding a "created_by" field that references another user
2. **Explore**: Add a new microservice for notifications
3. **Scale**: Add caching with Redis
4. **Monitor**: Add Prometheus metrics
5. **Secure**: Add JWT authentication

Remember: **Start small, test often, and build incrementally!**

Each change teaches you more about how the services interact and how data flows through the system. The more you practice, the more natural it becomes!