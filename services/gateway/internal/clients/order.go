package clients

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type OrderServiceClient interface {
	CreateOrder(ctx context.Context, req *CreateOrderRequest) (*CreateOrderResponse, error)
	GetOrder(ctx context.Context, req *GetOrderRequest) (*GetOrderResponse, error)
	ListOrders(ctx context.Context, req *ListOrdersRequest) (*ListOrdersResponse, error)
	UpdateOrderStatus(ctx context.Context, req *UpdateOrderStatusRequest) (*UpdateOrderStatusResponse, error)
	CancelOrder(ctx context.Context, req *CancelOrderRequest) (*CancelOrderResponse, error)
}

type OrderItem struct {
	ProductId   uint32  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    uint32  `json:"quantity"`
	Price       float64 `json:"price"`
	Subtotal    float64 `json:"subtotal"`
}

type Order struct {
	Id          uint32       `json:"id"`
	UserId      uint32       `json:"user_id"`
	Items       []*OrderItem `json:"items"`
	TotalAmount float64      `json:"total_amount"`
	Status      string       `json:"status"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type CreateOrderItem struct {
	ProductId uint32  `json:"product_id"`
	Quantity  uint32  `json:"quantity"`
	Price     float64 `json:"price"`
}

type CreateOrderRequest struct {
	UserId uint32             `json:"user_id"`
	Items  []*CreateOrderItem `json:"items"`
}

type CreateOrderResponse struct {
	Order   *Order `json:"order"`
	Message string `json:"message"`
}

type GetOrderRequest struct {
	Id uint32 `json:"id"`
}

type GetOrderResponse struct {
	Order *Order `json:"order"`
}

type ListOrdersRequest struct {
	UserId uint32 `json:"user_id"`
	Limit  uint32 `json:"limit"`
	Offset uint32 `json:"offset"`
	Status string `json:"status"`
}

type ListOrdersResponse struct {
	Orders []*Order `json:"orders"`
	Total  uint32   `json:"total"`
}

type UpdateOrderStatusRequest struct {
	Id     uint32 `json:"id"`
	Status string `json:"status"`
}

type UpdateOrderStatusResponse struct {
	Order   *Order `json:"order"`
	Message string `json:"message"`
}

type CancelOrderRequest struct {
	Id uint32 `json:"id"`
}

type CancelOrderResponse struct {
	Message string `json:"message"`
}

type OrderClient struct {
	conn   *grpc.ClientConn
	client OrderServiceClient
}

func NewOrderClient(address string) *OrderClient {
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to order service: %v", err)
	}

	return &OrderClient{
		conn: conn,
	}
}

func (c *OrderClient) Close() {
	c.conn.Close()
}

func (c *OrderClient) CreateOrder(ctx context.Context, req *CreateOrderRequest) (*CreateOrderResponse, error) {
	items := make([]*OrderItem, len(req.Items))
	totalAmount := 0.0

	for i, item := range req.Items {
		subtotal := item.Price * float64(item.Quantity)
		totalAmount += subtotal
		items[i] = &OrderItem{
			ProductId:   item.ProductId,
			ProductName: "Sample Product",
			Quantity:    item.Quantity,
			Price:       item.Price,
			Subtotal:    subtotal,
		}
	}

	return &CreateOrderResponse{
		Order: &Order{
			Id:          1,
			UserId:      req.UserId,
			Items:       items,
			TotalAmount: totalAmount,
			Status:      "pending",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		Message: "Order created successfully",
	}, nil
}

func (c *OrderClient) GetOrder(ctx context.Context, req *GetOrderRequest) (*GetOrderResponse, error) {
	return &GetOrderResponse{
		Order: &Order{
			Id:     req.Id,
			UserId: 1,
			Items: []*OrderItem{
				{
					ProductId:   1,
					ProductName: "Laptop",
					Quantity:    1,
					Price:       1299.99,
					Subtotal:    1299.99,
				},
			},
			TotalAmount: 1299.99,
			Status:      "pending",
			CreatedAt:   time.Now().Add(-24 * time.Hour),
			UpdatedAt:   time.Now(),
		},
	}, nil
}

func (c *OrderClient) ListOrders(ctx context.Context, req *ListOrdersRequest) (*ListOrdersResponse, error) {
	orders := []*Order{
		{
			Id:     1,
			UserId: req.UserId,
			Items: []*OrderItem{
				{
					ProductId:   1,
					ProductName: "Laptop",
					Quantity:    1,
					Price:       1299.99,
					Subtotal:    1299.99,
				},
			},
			TotalAmount: 1299.99,
			Status:      "pending",
			CreatedAt:   time.Now().Add(-24 * time.Hour),
			UpdatedAt:   time.Now(),
		},
	}

	return &ListOrdersResponse{
		Orders: orders,
		Total:  uint32(len(orders)),
	}, nil
}

func (c *OrderClient) UpdateOrderStatus(ctx context.Context, req *UpdateOrderStatusRequest) (*UpdateOrderStatusResponse, error) {
	return &UpdateOrderStatusResponse{
		Order: &Order{
			Id:     req.Id,
			UserId: 1,
			Items: []*OrderItem{
				{
					ProductId:   1,
					ProductName: "Laptop",
					Quantity:    1,
					Price:       1299.99,
					Subtotal:    1299.99,
				},
			},
			TotalAmount: 1299.99,
			Status:      req.Status,
			CreatedAt:   time.Now().Add(-24 * time.Hour),
			UpdatedAt:   time.Now(),
		},
		Message: "Order status updated successfully",
	}, nil
}

func (c *OrderClient) CancelOrder(ctx context.Context, req *CancelOrderRequest) (*CancelOrderResponse, error) {
	return &CancelOrderResponse{
		Message: "Order cancelled successfully",
	}, nil
}