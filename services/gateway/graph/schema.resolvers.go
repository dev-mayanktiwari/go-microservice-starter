package graph

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gateway/graph/model"
	"github.com/gateway/internal/clients"
)

// CreateUser is the resolver for the createUser field.
func (r *mutationResolver) CreateUser(ctx context.Context, input model.CreateUserInput) (*model.User, error) {
	req := &clients.CreateUserRequest{
		Name:  input.Name,
		Email: input.Email,
		Phone: input.Phone,
	}

	resp, err := r.UserClient.CreateUser(ctx, req)
	if err != nil {
		return nil, err
	}

	return &model.User{
		ID:        fmt.Sprintf("%d", resp.User.Id),
		Name:      resp.User.Name,
		Email:     resp.User.Email,
		Phone:     resp.User.Phone,
		CreatedAt: resp.User.CreatedAt,
		UpdatedAt: resp.User.UpdatedAt,
	}, nil
}

// UpdateUser is the resolver for the updateUser field.
func (r *mutationResolver) UpdateUser(ctx context.Context, id string, input model.UpdateUserInput) (*model.User, error) {
	userID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %v", err)
	}

	req := &clients.UpdateUserRequest{
		Id: uint32(userID),
	}

	if input.Name != nil {
		req.Name = *input.Name
	}
	if input.Email != nil {
		req.Email = *input.Email
	}
	if input.Phone != nil {
		req.Phone = *input.Phone
	}

	resp, err := r.UserClient.UpdateUser(ctx, req)
	if err != nil {
		return nil, err
	}

	return &model.User{
		ID:        fmt.Sprintf("%d", resp.User.Id),
		Name:      resp.User.Name,
		Email:     resp.User.Email,
		Phone:     resp.User.Phone,
		CreatedAt: resp.User.CreatedAt,
		UpdatedAt: resp.User.UpdatedAt,
	}, nil
}

// DeleteUser is the resolver for the deleteUser field.
func (r *mutationResolver) DeleteUser(ctx context.Context, id string) (bool, error) {
	userID, err := strconv.Atoi(id)
	if err != nil {
		return false, fmt.Errorf("invalid user ID: %v", err)
	}

	req := &clients.DeleteUserRequest{
		Id: uint32(userID),
	}

	_, err = r.UserClient.DeleteUser(ctx, req)
	if err != nil {
		return false, err
	}

	return true, nil
}

// CreateProduct is the resolver for the createProduct field.
func (r *mutationResolver) CreateProduct(ctx context.Context, input model.CreateProductInput) (*model.Product, error) {
	req := &clients.CreateProductRequest{
		Name:          input.Name,
		Description:   input.Description,
		Price:         input.Price,
		Category:      input.Category,
		StockQuantity: uint32(input.StockQuantity),
	}

	resp, err := r.ProductClient.CreateProduct(ctx, req)
	if err != nil {
		return nil, err
	}

	return &model.Product{
		ID:            fmt.Sprintf("%d", resp.Product.Id),
		Name:          resp.Product.Name,
		Description:   resp.Product.Description,
		Price:         resp.Product.Price,
		Category:      resp.Product.Category,
		StockQuantity: int(resp.Product.StockQuantity),
		CreatedAt:     resp.Product.CreatedAt,
		UpdatedAt:     resp.Product.UpdatedAt,
	}, nil
}

// UpdateProduct is the resolver for the updateProduct field.
func (r *mutationResolver) UpdateProduct(ctx context.Context, id string, input model.UpdateProductInput) (*model.Product, error) {
	productID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("invalid product ID: %v", err)
	}

	req := &clients.UpdateProductRequest{
		Id: uint32(productID),
	}

	if input.Name != nil {
		req.Name = *input.Name
	}
	if input.Description != nil {
		req.Description = *input.Description
	}
	if input.Price != nil {
		req.Price = *input.Price
	}
	if input.Category != nil {
		req.Category = *input.Category
	}
	if input.StockQuantity != nil {
		req.StockQuantity = uint32(*input.StockQuantity)
	}

	resp, err := r.ProductClient.UpdateProduct(ctx, req)
	if err != nil {
		return nil, err
	}

	return &model.Product{
		ID:            fmt.Sprintf("%d", resp.Product.Id),
		Name:          resp.Product.Name,
		Description:   resp.Product.Description,
		Price:         resp.Product.Price,
		Category:      resp.Product.Category,
		StockQuantity: int(resp.Product.StockQuantity),
		CreatedAt:     resp.Product.CreatedAt,
		UpdatedAt:     resp.Product.UpdatedAt,
	}, nil
}

// DeleteProduct is the resolver for the deleteProduct field.
func (r *mutationResolver) DeleteProduct(ctx context.Context, id string) (bool, error) {
	productID, err := strconv.Atoi(id)
	if err != nil {
		return false, fmt.Errorf("invalid product ID: %v", err)
	}

	req := &clients.DeleteProductRequest{
		Id: uint32(productID),
	}

	_, err = r.ProductClient.DeleteProduct(ctx, req)
	if err != nil {
		return false, err
	}

	return true, nil
}

// CreateOrder is the resolver for the createOrder field.
func (r *mutationResolver) CreateOrder(ctx context.Context, input model.CreateOrderInput) (*model.Order, error) {
	userID, err := strconv.Atoi(input.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %v", err)
	}

	items := make([]*clients.CreateOrderItem, len(input.Items))
	for i, item := range input.Items {
		productID, err := strconv.Atoi(item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("invalid product ID: %v", err)
		}
		items[i] = &clients.CreateOrderItem{
			ProductId: uint32(productID),
			Quantity:  uint32(item.Quantity),
			Price:     item.Price,
		}
	}

	req := &clients.CreateOrderRequest{
		UserId: uint32(userID),
		Items:  items,
	}

	resp, err := r.OrderClient.CreateOrder(ctx, req)
	if err != nil {
		return nil, err
	}

	orderItems := make([]*model.OrderItem, len(resp.Order.Items))
	for i, item := range resp.Order.Items {
		orderItems[i] = &model.OrderItem{
			ProductID:   fmt.Sprintf("%d", item.ProductId),
			ProductName: item.ProductName,
			Quantity:    int(item.Quantity),
			Price:       item.Price,
			Subtotal:    item.Subtotal,
		}
	}

	return &model.Order{
		ID:          fmt.Sprintf("%d", resp.Order.Id),
		UserID:      fmt.Sprintf("%d", resp.Order.UserId),
		Items:       orderItems,
		TotalAmount: resp.Order.TotalAmount,
		Status:      resp.Order.Status,
		CreatedAt:   resp.Order.CreatedAt,
		UpdatedAt:   resp.Order.UpdatedAt,
	}, nil
}

// UpdateOrderStatus is the resolver for the updateOrderStatus field.
func (r *mutationResolver) UpdateOrderStatus(ctx context.Context, id string, status string) (*model.Order, error) {
	orderID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("invalid order ID: %v", err)
	}

	req := &clients.UpdateOrderStatusRequest{
		Id:     uint32(orderID),
		Status: status,
	}

	resp, err := r.OrderClient.UpdateOrderStatus(ctx, req)
	if err != nil {
		return nil, err
	}

	orderItems := make([]*model.OrderItem, len(resp.Order.Items))
	for i, item := range resp.Order.Items {
		orderItems[i] = &model.OrderItem{
			ProductID:   fmt.Sprintf("%d", item.ProductId),
			ProductName: item.ProductName,
			Quantity:    int(item.Quantity),
			Price:       item.Price,
			Subtotal:    item.Subtotal,
		}
	}

	return &model.Order{
		ID:          fmt.Sprintf("%d", resp.Order.Id),
		UserID:      fmt.Sprintf("%d", resp.Order.UserId),
		Items:       orderItems,
		TotalAmount: resp.Order.TotalAmount,
		Status:      resp.Order.Status,
		CreatedAt:   resp.Order.CreatedAt,
		UpdatedAt:   resp.Order.UpdatedAt,
	}, nil
}

// CancelOrder is the resolver for the cancelOrder field.
func (r *mutationResolver) CancelOrder(ctx context.Context, id string) (bool, error) {
	orderID, err := strconv.Atoi(id)
	if err != nil {
		return false, fmt.Errorf("invalid order ID: %v", err)
	}

	req := &clients.CancelOrderRequest{
		Id: uint32(orderID),
	}

	_, err = r.OrderClient.CancelOrder(ctx, req)
	if err != nil {
		return false, err
	}

	return true, nil
}

// User is the resolver for the user field.
func (r *queryResolver) User(ctx context.Context, id string) (*model.User, error) {
	userID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %v", err)
	}

	req := &clients.GetUserRequest{
		Id: uint32(userID),
	}

	resp, err := r.UserClient.GetUser(ctx, req)
	if err != nil {
		return nil, err
	}

	return &model.User{
		ID:        fmt.Sprintf("%d", resp.User.Id),
		Name:      resp.User.Name,
		Email:     resp.User.Email,
		Phone:     resp.User.Phone,
		CreatedAt: resp.User.CreatedAt,
		UpdatedAt: resp.User.UpdatedAt,
	}, nil
}

// Users is the resolver for the users field.
func (r *queryResolver) Users(ctx context.Context, limit *int, offset *int) ([]*model.User, error) {
	req := &clients.ListUsersRequest{}

	if limit != nil {
		req.Limit = uint32(*limit)
	}
	if offset != nil {
		req.Offset = uint32(*offset)
	}

	resp, err := r.UserClient.ListUsers(ctx, req)
	if err != nil {
		return nil, err
	}

	users := make([]*model.User, len(resp.Users))
	for i, user := range resp.Users {
		users[i] = &model.User{
			ID:        fmt.Sprintf("%d", user.Id),
			Name:      user.Name,
			Email:     user.Email,
			Phone:     user.Phone,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		}
	}

	return users, nil
}

// Product is the resolver for the product field.
func (r *queryResolver) Product(ctx context.Context, id string) (*model.Product, error) {
	productID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("invalid product ID: %v", err)
	}

	req := &clients.GetProductRequest{
		Id: uint32(productID),
	}

	resp, err := r.ProductClient.GetProduct(ctx, req)
	if err != nil {
		return nil, err
	}

	return &model.Product{
		ID:            fmt.Sprintf("%d", resp.Product.Id),
		Name:          resp.Product.Name,
		Description:   resp.Product.Description,
		Price:         resp.Product.Price,
		Category:      resp.Product.Category,
		StockQuantity: int(resp.Product.StockQuantity),
		CreatedAt:     resp.Product.CreatedAt,
		UpdatedAt:     resp.Product.UpdatedAt,
	}, nil
}

// Products is the resolver for the products field.
func (r *queryResolver) Products(ctx context.Context, limit *int, offset *int, category *string) ([]*model.Product, error) {
	req := &clients.ListProductsRequest{}

	if limit != nil {
		req.Limit = uint32(*limit)
	}
	if offset != nil {
		req.Offset = uint32(*offset)
	}
	if category != nil {
		req.Category = *category
	}

	resp, err := r.ProductClient.ListProducts(ctx, req)
	if err != nil {
		return nil, err
	}

	products := make([]*model.Product, len(resp.Products))
	for i, product := range resp.Products {
		products[i] = &model.Product{
			ID:            fmt.Sprintf("%d", product.Id),
			Name:          product.Name,
			Description:   product.Description,
			Price:         product.Price,
			Category:      product.Category,
			StockQuantity: int(product.StockQuantity),
			CreatedAt:     product.CreatedAt,
			UpdatedAt:     product.UpdatedAt,
		}
	}

	return products, nil
}

// Order is the resolver for the order field.
func (r *queryResolver) Order(ctx context.Context, id string) (*model.Order, error) {
	orderID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("invalid order ID: %v", err)
	}

	req := &clients.GetOrderRequest{
		Id: uint32(orderID),
	}

	resp, err := r.OrderClient.GetOrder(ctx, req)
	if err != nil {
		return nil, err
	}

	orderItems := make([]*model.OrderItem, len(resp.Order.Items))
	for i, item := range resp.Order.Items {
		orderItems[i] = &model.OrderItem{
			ProductID:   fmt.Sprintf("%d", item.ProductId),
			ProductName: item.ProductName,
			Quantity:    int(item.Quantity),
			Price:       item.Price,
			Subtotal:    item.Subtotal,
		}
	}

	return &model.Order{
		ID:          fmt.Sprintf("%d", resp.Order.Id),
		UserID:      fmt.Sprintf("%d", resp.Order.UserId),
		Items:       orderItems,
		TotalAmount: resp.Order.TotalAmount,
		Status:      resp.Order.Status,
		CreatedAt:   resp.Order.CreatedAt,
		UpdatedAt:   resp.Order.UpdatedAt,
	}, nil
}

// Orders is the resolver for the orders field.
func (r *queryResolver) Orders(ctx context.Context, userID *string, limit *int, offset *int, status *string) ([]*model.Order, error) {
	req := &clients.ListOrdersRequest{}

	if userID != nil {
		uid, err := strconv.Atoi(*userID)
		if err != nil {
			return nil, fmt.Errorf("invalid user ID: %v", err)
		}
		req.UserId = uint32(uid)
	}
	if limit != nil {
		req.Limit = uint32(*limit)
	}
	if offset != nil {
		req.Offset = uint32(*offset)
	}
	if status != nil {
		req.Status = *status
	}

	resp, err := r.OrderClient.ListOrders(ctx, req)
	if err != nil {
		return nil, err
	}

	orders := make([]*model.Order, len(resp.Orders))
	for i, order := range resp.Orders {
		orderItems := make([]*model.OrderItem, len(order.Items))
		for j, item := range order.Items {
			orderItems[j] = &model.OrderItem{
				ProductID:   fmt.Sprintf("%d", item.ProductId),
				ProductName: item.ProductName,
				Quantity:    int(item.Quantity),
				Price:       item.Price,
				Subtotal:    item.Subtotal,
			}
		}

		orders[i] = &model.Order{
			ID:          fmt.Sprintf("%d", order.Id),
			UserID:      fmt.Sprintf("%d", order.UserId),
			Items:       orderItems,
			TotalAmount: order.TotalAmount,
			Status:      order.Status,
			CreatedAt:   order.CreatedAt,
			UpdatedAt:   order.UpdatedAt,
		}
	}

	return orders, nil
}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }