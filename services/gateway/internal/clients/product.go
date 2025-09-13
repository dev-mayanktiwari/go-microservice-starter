package clients

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ProductServiceClient interface {
	CreateProduct(ctx context.Context, req *CreateProductRequest) (*CreateProductResponse, error)
	GetProduct(ctx context.Context, req *GetProductRequest) (*GetProductResponse, error)
	ListProducts(ctx context.Context, req *ListProductsRequest) (*ListProductsResponse, error)
	UpdateProduct(ctx context.Context, req *UpdateProductRequest) (*UpdateProductResponse, error)
	DeleteProduct(ctx context.Context, req *DeleteProductRequest) (*DeleteProductResponse, error)
}

type Product struct {
	Id            uint32    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Price         float64   `json:"price"`
	Category      string    `json:"category"`
	StockQuantity uint32    `json:"stock_quantity"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateProductRequest struct {
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Price         float64 `json:"price"`
	Category      string  `json:"category"`
	StockQuantity uint32  `json:"stock_quantity"`
}

type CreateProductResponse struct {
	Product *Product `json:"product"`
	Message string   `json:"message"`
}

type GetProductRequest struct {
	Id uint32 `json:"id"`
}

type GetProductResponse struct {
	Product *Product `json:"product"`
}

type ListProductsRequest struct {
	Limit    uint32 `json:"limit"`
	Offset   uint32 `json:"offset"`
	Category string `json:"category"`
}

type ListProductsResponse struct {
	Products []*Product `json:"products"`
	Total    uint32     `json:"total"`
}

type UpdateProductRequest struct {
	Id            uint32  `json:"id"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Price         float64 `json:"price"`
	Category      string  `json:"category"`
	StockQuantity uint32  `json:"stock_quantity"`
}

type UpdateProductResponse struct {
	Product *Product `json:"product"`
	Message string   `json:"message"`
}

type DeleteProductRequest struct {
	Id uint32 `json:"id"`
}

type DeleteProductResponse struct {
	Message string `json:"message"`
}

type ProductClient struct {
	conn   *grpc.ClientConn
	client ProductServiceClient
}

func NewProductClient(address string) *ProductClient {
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to product service: %v", err)
	}

	return &ProductClient{
		conn: conn,
	}
}

func (c *ProductClient) Close() {
	c.conn.Close()
}

func (c *ProductClient) CreateProduct(ctx context.Context, req *CreateProductRequest) (*CreateProductResponse, error) {
	return &CreateProductResponse{
		Product: &Product{
			Id:            1,
			Name:          req.Name,
			Description:   req.Description,
			Price:         req.Price,
			Category:      req.Category,
			StockQuantity: req.StockQuantity,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		},
		Message: "Product created successfully",
	}, nil
}

func (c *ProductClient) GetProduct(ctx context.Context, req *GetProductRequest) (*GetProductResponse, error) {
	return &GetProductResponse{
		Product: &Product{
			Id:            req.Id,
			Name:          "Sample Product",
			Description:   "A sample product description",
			Price:         99.99,
			Category:      "Electronics",
			StockQuantity: 100,
			CreatedAt:     time.Now().Add(-24 * time.Hour),
			UpdatedAt:     time.Now(),
		},
	}, nil
}

func (c *ProductClient) ListProducts(ctx context.Context, req *ListProductsRequest) (*ListProductsResponse, error) {
	products := []*Product{
		{
			Id:            1,
			Name:          "Laptop",
			Description:   "High-performance laptop",
			Price:         1299.99,
			Category:      "Electronics",
			StockQuantity: 50,
			CreatedAt:     time.Now().Add(-24 * time.Hour),
			UpdatedAt:     time.Now(),
		},
		{
			Id:            2,
			Name:          "Smartphone",
			Description:   "Latest smartphone model",
			Price:         799.99,
			Category:      "Electronics",
			StockQuantity: 75,
			CreatedAt:     time.Now().Add(-48 * time.Hour),
			UpdatedAt:     time.Now(),
		},
	}

	return &ListProductsResponse{
		Products: products,
		Total:    uint32(len(products)),
	}, nil
}

func (c *ProductClient) UpdateProduct(ctx context.Context, req *UpdateProductRequest) (*UpdateProductResponse, error) {
	return &UpdateProductResponse{
		Product: &Product{
			Id:            req.Id,
			Name:          req.Name,
			Description:   req.Description,
			Price:         req.Price,
			Category:      req.Category,
			StockQuantity: req.StockQuantity,
			CreatedAt:     time.Now().Add(-24 * time.Hour),
			UpdatedAt:     time.Now(),
		},
		Message: "Product updated successfully",
	}, nil
}

func (c *ProductClient) DeleteProduct(ctx context.Context, req *DeleteProductRequest) (*DeleteProductResponse, error) {
	return &DeleteProductResponse{
		Message: "Product deleted successfully",
	}, nil
}