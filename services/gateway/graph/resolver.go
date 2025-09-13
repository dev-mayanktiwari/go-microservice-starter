package graph

import (
	"github.com/gateway/internal/clients"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct{
	UserClient    *clients.UserClient
	ProductClient *clients.ProductClient
	OrderClient   *clients.OrderClient
}