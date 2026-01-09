package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "slice/docs"
	"slice/internal/client"
	"slice/internal/events"
	"slice/internal/handler"
	"slice/internal/models"
	"slice/internal/orchestrator"
	"slice/internal/repo"
	"slice/internal/service"
)

// @title Slice API
// @version 1.0
// @description User and Order management API for Slice application
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@slice.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

// MockInventoryClient is a mock implementation for development.
type MockInventoryClient struct{}

func (m *MockInventoryClient) SoftAllocateInventory(ctx context.Context, orderID string, products []models.OrderProduct) error {
	// Mock implementation - always succeeds
	log.Printf("Mock: Soft allocating inventory for order %s with %d products", orderID, len(products))
	return nil
}

func (m *MockInventoryClient) HardAllocateInventory(ctx context.Context, orderID string) error {
	// Mock implementation - always succeeds
	log.Printf("Mock: Hard allocating inventory for order %s", orderID)
	return nil
}

// Ensure MockInventoryClient implements InventoryClient
var _ client.InventoryClient = (*MockInventoryClient)(nil)

func main() {
	// Database configuration
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/slice?sslmode=disable"
	}

	// Initialize database connection
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Verify database connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Println("connected to database successfully")

	// Initialize layers with dependency injection
	// Transaction manager - for orchestrating multi-repo transactions
	txManager := repo.NewTxManager(db)

	// Repository layer
	userRepo := repo.NewUserRepo(db)
	addressRepo := repo.NewAddressRepo(db)
	orderRepo := repo.NewOrderRepo(db)
	orderProductRepo := repo.NewOrderProductRepo(db)
	orderInstructionRepo := repo.NewOrderInstructionRepo(db)
	refundRepo := repo.NewRefundRepo(db)

	// External clients (mock for development)
	inventoryClient := &MockInventoryClient{}

	// ============================================
	// Event-driven architecture setup
	// ============================================

	// Create orchestrator factory first
	orchestratorFactory := orchestrator.NewFactory()

	// Create event dispatcher (orchestrators will be registered after)
	dispatcherConfig := events.DefaultDispatcherConfig()
	dispatcherConfig.WorkerCount = 3  // 3 workers processing events concurrently
	dispatcherConfig.BufferSize = 100 // Buffer up to 100 events

	eventDispatcher := events.NewDispatcher(orchestratorFactory, dispatcherConfig)

	// ============================================
	// Service layer
	// ============================================

	userService := service.NewUserService(userRepo, txManager)
	refundService := service.NewRefundService(
		refundRepo,
		orderRepo,
		txManager,
	)
	orderService := service.NewOrderService(
		orderRepo,
		orderProductRepo,
		orderInstructionRepo,
		addressRepo,
		inventoryClient,
		txManager,
		eventDispatcher, // Pass event dispatcher to service
		refundService,   // Pass refund service to order service
	)

	// Register orchestrators for each event type (Strategy Pattern)
	// Each orchestrator receives orderService and eventDispatcher to transition states and publish events
	orchestratorFactory.Register(orchestrator.NewOrderPlacedOrchestrator(inventoryClient, orderService, eventDispatcher))
	orchestratorFactory.Register(orchestrator.NewOrderConfirmedOrchestrator(orderService, eventDispatcher))
	orchestratorFactory.Register(orchestrator.NewOrderProcessingOrchestrator(orderService, eventDispatcher))
	orchestratorFactory.Register(orchestrator.NewOrderShippedOrchestrator(orderService, eventDispatcher))
	orchestratorFactory.Register(orchestrator.NewOrderDeliveredOrchestrator(orderService, eventDispatcher))
	orchestratorFactory.Register(orchestrator.NewOrderReturnedOrchestrator(orderService, eventDispatcher))
	orchestratorFactory.Register(orchestrator.NewOrderCancelledOrchestrator(orderService, eventDispatcher))

	log.Printf("Registered %d orchestrators", len(orchestratorFactory.GetAll()))

	// Start the event dispatcher (runs in background goroutines)
	eventDispatcher.Start()
	log.Println("Event dispatcher started")

	// Handler layer
	userHandler := handler.NewUserHandler(userService)
	orderHandler := handler.NewOrderHandler(orderService)
	refundHandler := handler.NewRefundHandler(refundService)

	// Setup routes
	r := mux.NewRouter()

	// Swagger documentation endpoint
	r.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("swagger-ui"),
	))

	// API versioning with subrouter
	api := r.PathPrefix("/api/v1").Subrouter()

	// User routes
	api.HandleFunc("/users", userHandler.CreateUser).Methods(http.MethodPost)
	api.HandleFunc("/users/{id}", userHandler.GetUserByID).Methods(http.MethodGet)

	// Order routes
	api.HandleFunc("/orders/draft", orderHandler.CreateDraftOrder).Methods(http.MethodPost)
	api.HandleFunc("/orders/payment-status", orderHandler.UpdatePaymentStatus).Methods(http.MethodPost)
	api.HandleFunc("/orders/child", orderHandler.CreateChildOrder).Methods(http.MethodPost)
	api.HandleFunc("/orders/{id}", orderHandler.GetOrderByID).Methods(http.MethodGet)
	api.HandleFunc("/orders", orderHandler.GetOrdersByUserID).Methods(http.MethodGet)

	// Refund routes
	api.HandleFunc("/refunds/initiate", refundHandler.InitiateRefund).Methods(http.MethodPost)
	api.HandleFunc("/refunds/{id}", refundHandler.GetRefundByID).Methods(http.MethodGet)

	// Health check endpoint
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods(http.MethodGet)

	// Configure HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		fmt.Printf("server listening on :%s\n", port)
		fmt.Println("endpoints:")
		fmt.Println("  POST /api/v1/users                  - Create user")
		fmt.Println("  GET  /api/v1/users/{id}             - Get user by ID")
		fmt.Println("  POST /api/v1/orders/draft           - Create draft order")
		fmt.Println("  POST /api/v1/orders/payment-status  - Update payment status")
		fmt.Println("  POST /api/v1/orders/child           - Create child (return) order")
		fmt.Println("  GET  /api/v1/orders/{id}            - Get order by ID")
		fmt.Println("  GET  /api/v1/orders                 - Get orders by user_id")
		fmt.Println("  POST /api/v1/refunds/initiate       - Initiate refund")
		fmt.Println("  GET  /api/v1/refunds/{id}           - Get refund by ID")
		fmt.Println("  GET  /health                        - Health check")
		fmt.Println("  GET  /swagger/                      - Swagger UI")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	// Stop event dispatcher first (process remaining events)
	eventDispatcher.Stop()

	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server exited gracefully")
}
