package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/farahnazkhan/go-grpc-microservice/internal/handler"
	"github.com/farahnazkhan/go-grpc-microservice/internal/repository"
	"github.com/farahnazkhan/go-grpc-microservice/internal/service"
	"github.com/farahnazkhan/go-grpc-microservice/pkg/config"
	"github.com/farahnazkhan/go-grpc-microservice/pkg/database"
	"github.com/farahnazkhan/go-grpc-microservice/pkg/metrics"
	pb "github.com/farahnazkhan/go-grpc-microservice/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	log.Println("Starting Go gRPC User Service...")

	// Load configuration
	cfg := config.Load()
	log.Printf("Configuration loaded: Server=%s:%s, DB=%s:%s", 
		cfg.Server.Host, cfg.Server.Port, cfg.Database.Host, cfg.Database.Port)

	// Initialize metrics
	metrics.Init()
	log.Println("Prometheus metrics initialized")

	// Connect to database
	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Database connected successfully")

	// Update database connection metrics
	metrics.DatabaseConnections.WithLabelValues("open").Set(1)

	// Initialize repository
	userRepo := repository.NewUserRepository(db)

	// Initialize service
	userService := service.NewUserService(userRepo)

	// Initialize handler
	userHandler := handler.NewUserHandler(userService)

	// Create gRPC server
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(loggingInterceptor),
	)

	// Register services
	pb.RegisterUserServiceServer(grpcServer, userHandler)
	
	// Use the standard health server implementation
	healthServer := health.NewServer()
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start metrics server
	go startMetricsServer(cfg.Metrics.Port, cfg.Metrics.Path)

	// Start gRPC server
	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("gRPC server listening on %s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Metrics server listening on port %s%s", cfg.Metrics.Port, cfg.Metrics.Path)

	// Start server in a goroutine
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Gracefully stop the server
	grpcServer.GracefulStop()

	// Update metrics
	metrics.DatabaseConnections.WithLabelValues("open").Set(0)

	log.Println("Server stopped")
}

func startMetricsServer(port, path string) {
	http.Handle(path, metrics.Handler())
	
	// Add basic health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	log.Printf("Starting metrics server on :%s%s", port, path)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Printf("Metrics server error: %v", err)
	}
}

// Logging interceptor for gRPC requests
func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	
	log.Printf("gRPC call: %s", info.FullMethod)
	
	resp, err := handler(ctx, req)
	
	duration := time.Since(start)
	status := "success"
	if err != nil {
		status = "error"
		log.Printf("gRPC call %s failed: %v", info.FullMethod, err)
	}
	
	log.Printf("gRPC call %s completed in %v with status: %s", info.FullMethod, duration, status)
	
	return resp, err
}
