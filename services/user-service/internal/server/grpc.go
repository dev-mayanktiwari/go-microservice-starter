package server

import (
	"fmt"
	"log"
	"net"

	"github.com/user-service/internal/config"
	"github.com/user-service/internal/models"
	"github.com/user-service/internal/repository"
	"github.com/user-service/internal/service"
	pb "github.com/user-service/proto/user"
	"google.golang.org/grpc"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Server struct {
	config      *config.Config
	grpcServer  *grpc.Server
	db          *gorm.DB
	userService *service.UserService
}

func NewServer(cfg *config.Config) *Server {
	return &Server{
		config: cfg,
	}
}

func (s *Server) Initialize() error {
	if err := s.initDatabase(); err != nil {
		return fmt.Errorf("failed to initialize database: %v", err)
	}

	if err := s.initServices(); err != nil {
		return fmt.Errorf("failed to initialize services: %v", err)
	}

	s.initGRPCServer()

	return nil
}

func (s *Server) initDatabase() error {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		s.config.Database.Host,
		s.config.Database.Port,
		s.config.Database.User,
		s.config.Database.Password,
		s.config.Database.DBName,
		s.config.Database.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}); err != nil {
		return fmt.Errorf("failed to run migrations: %v", err)
	}

	s.db = db
	log.Println("Database initialized successfully")
	return nil
}

func (s *Server) initServices() error {
	userRepo := repository.NewUserRepository(s.db)
	s.userService = service.NewUserService(userRepo)

	log.Println("Services initialized successfully")
	return nil
}

func (s *Server) initGRPCServer() {
	s.grpcServer = grpc.NewServer()
	pb.RegisterUserServiceServer(s.grpcServer, s.userService)

	log.Println("gRPC server initialized successfully")
}

func (s *Server) Start() error {
	lis, err := net.Listen("tcp", ":"+s.config.Server.Port)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}

	log.Printf("User service starting on port %s", s.config.Server.Port)

	if err := s.grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %v", err)
	}

	return nil
}

func (s *Server) Stop() {
	if s.grpcServer != nil {
		s.grpcServer.GracefulStop()
	}

	if s.db != nil {
		sqlDB, _ := s.db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	}

	log.Println("User service stopped gracefully")
}