package server

import (
	"fmt"
	"log"
	"net"

	"github.com/product-service/internal/config"
	"google.golang.org/grpc"
)

type Server struct {
	config     *config.Config
	grpcServer *grpc.Server
}

func NewServer(cfg *config.Config) *Server {
	return &Server{
		config: cfg,
	}
}

func (s *Server) Initialize() error {
	s.grpcServer = grpc.NewServer()
	
	// Register services would go here
	// pb.RegisterProductServiceServer(s.grpcServer, s.productService)

	log.Println("Product service initialized successfully")
	return nil
}

func (s *Server) Start() error {
	lis, err := net.Listen("tcp", ":"+s.config.Server.Port)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}

	log.Printf("Product service starting on port %s", s.config.Server.Port)

	if err := s.grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %v", err)
	}

	return nil
}

func (s *Server) Stop() {
	if s.grpcServer != nil {
		s.grpcServer.GracefulStop()
	}

	log.Println("Product service stopped gracefully")
}