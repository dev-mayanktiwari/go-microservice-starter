package clients

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UserServiceClient interface {
	CreateUser(ctx context.Context, req *CreateUserRequest) (*CreateUserResponse, error)
	GetUser(ctx context.Context, req *GetUserRequest) (*GetUserResponse, error)
	ListUsers(ctx context.Context, req *ListUsersRequest) (*ListUsersResponse, error)
	UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UpdateUserResponse, error)
	DeleteUser(ctx context.Context, req *DeleteUserRequest) (*DeleteUserResponse, error)
}

// Simplified proto message structs
type User struct {
	Id        uint32    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type CreateUserResponse struct {
	User    *User  `json:"user"`
	Message string `json:"message"`
}

type GetUserRequest struct {
	Id uint32 `json:"id"`
}

type GetUserResponse struct {
	User *User `json:"user"`
}

type ListUsersRequest struct {
	Limit  uint32 `json:"limit"`
	Offset uint32 `json:"offset"`
}

type ListUsersResponse struct {
	Users []*User `json:"users"`
	Total uint32  `json:"total"`
}

type UpdateUserRequest struct {
	Id    uint32 `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type UpdateUserResponse struct {
	User    *User  `json:"user"`
	Message string `json:"message"`
}

type DeleteUserRequest struct {
	Id uint32 `json:"id"`
}

type DeleteUserResponse struct {
	Message string `json:"message"`
}

type UserClient struct {
	conn   *grpc.ClientConn
	client UserServiceClient
}

func NewUserClient(address string) *UserClient {
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to user service: %v", err)
	}

	return &UserClient{
		conn: conn,
		// In a real implementation, this would be the generated gRPC client
		// client: userpb.NewUserServiceClient(conn),
	}
}

func (c *UserClient) Close() {
	c.conn.Close()
}

// Mock implementations for demo purposes
func (c *UserClient) CreateUser(ctx context.Context, req *CreateUserRequest) (*CreateUserResponse, error) {
	return &CreateUserResponse{
		User: &User{
			Id:        1,
			Name:      req.Name,
			Email:     req.Email,
			Phone:     req.Phone,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Message: "User created successfully",
	}, nil
}

func (c *UserClient) GetUser(ctx context.Context, req *GetUserRequest) (*GetUserResponse, error) {
	return &GetUserResponse{
		User: &User{
			Id:        req.Id,
			Name:      "John Doe",
			Email:     "john@example.com",
			Phone:     "+1234567890",
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now(),
		},
	}, nil
}

func (c *UserClient) ListUsers(ctx context.Context, req *ListUsersRequest) (*ListUsersResponse, error) {
	users := []*User{
		{
			Id:        1,
			Name:      "John Doe",
			Email:     "john@example.com",
			Phone:     "+1234567890",
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now(),
		},
		{
			Id:        2,
			Name:      "Jane Smith",
			Email:     "jane@example.com",
			Phone:     "+0987654321",
			CreatedAt: time.Now().Add(-48 * time.Hour),
			UpdatedAt: time.Now(),
		},
	}

	return &ListUsersResponse{
		Users: users,
		Total: uint32(len(users)),
	}, nil
}

func (c *UserClient) UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UpdateUserResponse, error) {
	return &UpdateUserResponse{
		User: &User{
			Id:        req.Id,
			Name:      req.Name,
			Email:     req.Email,
			Phone:     req.Phone,
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now(),
		},
		Message: "User updated successfully",
	}, nil
}

func (c *UserClient) DeleteUser(ctx context.Context, req *DeleteUserRequest) (*DeleteUserResponse, error) {
	return &DeleteUserResponse{
		Message: "User deleted successfully",
	}, nil
}