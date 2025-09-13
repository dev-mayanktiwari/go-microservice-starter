package main

import (
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gateway/graph"
	"github.com/gateway/internal/clients"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	userServiceAddr := os.Getenv("USER_SERVICE_ADDR")
	if userServiceAddr == "" {
		userServiceAddr = "localhost:50051"
	}

	productServiceAddr := os.Getenv("PRODUCT_SERVICE_ADDR")
	if productServiceAddr == "" {
		productServiceAddr = "localhost:50052"
	}

	orderServiceAddr := os.Getenv("ORDER_SERVICE_ADDR")
	if orderServiceAddr == "" {
		orderServiceAddr = "localhost:50053"
	}

	userClient := clients.NewUserClient(userServiceAddr)
	defer userClient.Close()

	productClient := clients.NewProductClient(productServiceAddr)
	defer productClient.Close()

	orderClient := clients.NewOrderClient(orderServiceAddr)
	defer orderClient.Close()

	resolver := &graph.Resolver{
		UserClient:    userClient,
		ProductClient: productClient,
		OrderClient:   orderClient,
	}

	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: resolver}))

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	log.Printf("GraphQL server running at http://localhost:%s/", port)
	log.Printf("GraphQL playground available at http://localhost:%s/", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}