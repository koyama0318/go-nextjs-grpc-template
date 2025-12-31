package main

import (
	"log"
	"net"

	"github.com/koyama0318/sorosoro/api/internal/features/todos"
	"github.com/koyama0318/sorosoro/api/internal/features/todos/create"
	"github.com/koyama0318/sorosoro/api/internal/features/todos/list"
	"github.com/koyama0318/sorosoro/api/internal/features/users/register"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/database"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/protogen/todo/v1"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/protogen/user/v1"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/repository"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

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

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	todoRepo := repository.NewTodoRepository(db)

	// Initialize use cases
	registerUserUseCase := register.NewUseCase(userRepo)
	createTodoUseCase := create.NewUseCase(todoRepo)
	listTodosUseCase := list.NewUseCase(todoRepo)

	// Initialize adapters
	userAdapter := register.NewAdapter(registerUserUseCase)
	todoAdapter := todos.NewAdapter(createTodoUseCase, listTodosUseCase)

	// Create gRPC server
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("Failed to listen on gRPC port: %v", err)
	}

	grpcServer := grpc.NewServer(
	// grpc.UnaryInterceptor(interceptor.ValidationUnaryInterceptor()),
	)

	// Register services
	userv1.RegisterUserServiceServer(grpcServer, userAdapter)
	todov1.RegisterTodoServiceServer(grpcServer, todoAdapter)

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
