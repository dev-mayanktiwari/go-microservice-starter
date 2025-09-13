.PHONY: help proto-gen tidy lint build run-local stop-local docker-build k8s-deploy k8s-delete clean test

# Default target
help:
	@echo "Available targets:"
	@echo "  proto-gen     - Generate gRPC code from proto files"
	@echo "  tidy          - Run go mod tidy for all services"
	@echo "  lint          - Run linter on all Go services"
	@echo "  build         - Build all Go service binaries"
	@echo "  test          - Run tests for all services"
	@echo "  run-local     - Start the entire stack with Docker Compose"
	@echo "  stop-local    - Stop the Docker Compose stack"
	@echo "  docker-build  - Build and tag all Docker images"
	@echo "  k8s-deploy    - Deploy services to Kubernetes"
	@echo "  k8s-delete    - Delete services from Kubernetes"
	@echo "  clean         - Clean build artifacts and containers"

# Variables
PROTO_DIR = protos
SERVICES = services/gateway services/user-service services/product-service services/order-service
GO_SERVICES = services/user-service services/product-service services/order-service

# Protocol buffer generation
proto-gen:
	@echo "Generating protobuf code..."
	@which protoc > /dev/null || (echo "protoc is required but not installed. Please install Protocol Buffers compiler." && exit 1)
	@which protoc-gen-go > /dev/null || (echo "protoc-gen-go is required. Install with: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest" && exit 1)
	@which protoc-gen-go-grpc > /dev/null || (echo "protoc-gen-go-grpc is required. Install with: go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest" && exit 1)
	
	# Generate for user service
	protoc --proto_path=$(PROTO_DIR) \
		--go_out=services/user-service \
		--go-grpc_out=services/user-service \
		$(PROTO_DIR)/user/user.proto
	
	# Generate for product service
	protoc --proto_path=$(PROTO_DIR) \
		--go_out=services/product-service \
		--go-grpc_out=services/product-service \
		$(PROTO_DIR)/product/product.proto
	
	# Generate for order service
	protoc --proto_path=$(PROTO_DIR) \
		--go_out=services/order-service \
		--go-grpc_out=services/order-service \
		$(PROTO_DIR)/order/order.proto
	
	@echo "✓ Protocol buffer code generated successfully"

# Go mod tidy for all services
tidy:
	@echo "Running go mod tidy for all services..."
	@for service in $(SERVICES); do \
		echo "Processing $$service..."; \
		cd $$service && go mod tidy && cd ../..; \
	done
	@echo "✓ Go mod tidy completed"

# Linting
lint:
	@echo "Running linter on all Go services..."
	@which golangci-lint > /dev/null || (echo "golangci-lint is required but not installed. Install from: https://golangci-lint.run/usage/install/" && exit 1)
	@for service in $(GO_SERVICES); do \
		echo "Linting $$service..."; \
		cd $$service && golangci-lint run && cd ../..; \
	done
	@echo "✓ Linting completed"

# Build all Go services
build:
	@echo "Building all Go services..."
	@for service in $(GO_SERVICES); do \
		echo "Building $$service..."; \
		cd $$service && go build -o bin/main ./main.go && cd ../..; \
	done
	
	# Build Gateway
	@echo "Building Gateway..."
	cd services/gateway && go build -o bin/main ./main.go && cd ../..
	
	@echo "✓ All services built successfully"

# Test all services
test:
	@echo "Running tests for all services..."
	@for service in $(SERVICES); do \
		if [ -d "$$service" ]; then \
			echo "Testing $$service..."; \
			cd $$service && go test ./... -v && cd ../..; \
		fi \
	done
	@echo "✓ Tests completed"

# Docker Compose operations
run-local:
	@echo "Starting local development environment..."
	docker-compose up --build -d
	@echo "✓ All services are running:"
	@echo "  - Frontend:    http://localhost:3000"
	@echo "  - Gateway:     http://localhost:8080"
	@echo "  - GraphQL:     http://localhost:8080/query"
	@echo "  - User DB:     localhost:5432"
	@echo "  - Product DB:  localhost:5433"
	@echo "  - Order DB:    localhost:5434"

stop-local:
	@echo "Stopping local development environment..."
	docker-compose down
	@echo "✓ All services stopped"

# Docker build
docker-build:
	@echo "Building all Docker images..."
	docker build -t gateway:latest ./services/gateway
	docker build -t user-service:latest ./services/user-service
	docker build -t product-service:latest ./services/product-service
	docker build -t order-service:latest ./services/order-service
	docker build -t frontend:latest ./frontend
	@echo "✓ All Docker images built successfully"

# Kubernetes operations
k8s-deploy:
	@echo "Deploying to Kubernetes..."
	@which kubectl > /dev/null || (echo "kubectl is required but not installed." && exit 1)
	
	# Apply ConfigMaps first
	kubectl apply -f k8s/gateway/configmap.yaml
	kubectl apply -f k8s/user-service/configmap.yaml
	
	# Apply Services
	kubectl apply -f k8s/gateway/service.yaml
	kubectl apply -f k8s/user-service/service.yaml
	
	# Apply Deployments
	kubectl apply -f k8s/gateway/deployment.yaml
	kubectl apply -f k8s/user-service/deployment.yaml
	
	# Apply Ingress
	kubectl apply -f k8s/gateway/ingress.yaml
	
	@echo "✓ Services deployed to Kubernetes"

k8s-delete:
	@echo "Deleting services from Kubernetes..."
	kubectl delete -f k8s/ --recursive --ignore-not-found=true
	@echo "✓ Services deleted from Kubernetes"

# Clean up
clean:
	@echo "Cleaning up..."
	docker-compose down --volumes --remove-orphans 2>/dev/null || true
	docker system prune -f
	@for service in $(SERVICES); do \
		rm -rf $$service/bin 2>/dev/null || true; \
	done
	@echo "✓ Cleanup completed"

# Development workflow shortcuts
dev: proto-gen tidy build
	@echo "✓ Development setup completed"

full-local: clean proto-gen tidy build docker-build run-local
	@echo "✓ Full local environment setup completed"

# Check prerequisites
check-deps:
	@echo "Checking prerequisites..."
	@which go > /dev/null || (echo "❌ Go is not installed" && exit 1)
	@which docker > /dev/null || (echo "❌ Docker is not installed" && exit 1)
	@which docker-compose > /dev/null || (echo "❌ Docker Compose is not installed" && exit 1)
	@which protoc > /dev/null || echo "⚠️  protoc not installed (needed for proto-gen)"
	@which golangci-lint > /dev/null || echo "⚠️  golangci-lint not installed (needed for lint)"
	@which kubectl > /dev/null || echo "⚠️  kubectl not installed (needed for k8s operations)"
	@echo "✓ Prerequisites check completed"