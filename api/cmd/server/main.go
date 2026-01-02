package main

import (
	"context"
	"log"
	"net"

	"github.com/koyama0318/sorosoro/api/internal/infrastructure/database"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/middleware"
	todov1 "github.com/koyama0318/sorosoro/api/internal/infrastructure/protogen/todo/v1"
	userv1 "github.com/koyama0318/sorosoro/api/internal/infrastructure/protogen/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

// UserServiceServer is a gRPC server that satisfies the UserServiceServer interface
type UserServiceServer struct {
	container *Container
	userv1.UnimplementedUserServiceServer
}

func (s *UserServiceServer) RegisterUser(ctx context.Context, req *userv1.RegisterUserRequest) (*userv1.RegisterUserResponse, error) {
	return s.container.UserRegisterAdapter.RegisterUser(ctx, req)
}

// TodoServiceServer is a gRPC server that satisfies the TodoServiceServer interface
type TodoServiceServer struct {
	container *Container
	todov1.UnimplementedTodoServiceServer
}

func (s *TodoServiceServer) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.CreateTodoResponse, error) {
	return s.container.TodoCreateAdapter.CreateTodo(ctx, req)
}

func (s *TodoServiceServer) GetTodoList(ctx context.Context, req *todov1.GetTodoListRequest) (*todov1.GetTodoListResponse, error) {
	return s.container.TodoListAdapter.GetTodoList(ctx, req)
}

func main() {
	cfg := Load()

	// Initialize database connection
	db, err := database.New(database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
		SSLMode:  cfg.Database.SSLMode,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Database connection established")

	// Initialize container with all dependencies
	container := NewContainer(db)

	// Create gRPC server
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("Failed to listen on gRPC port: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.AuthUnaryInterceptor()),
	)

	// Register services with gRPC server wrappers
	userv1.RegisterUserServiceServer(grpcServer, &UserServiceServer{container: container})
	todov1.RegisterTodoServiceServer(grpcServer, &TodoServiceServer{container: container})

	// Register health check service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start gRPC server (blocking)
	log.Printf("gRPC server starting on port %s", cfg.GRPCPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}
