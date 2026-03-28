package main

import (
	"aether/internal/api"
	"aether/internal/domain"
	"aether/internal/infrastructure/db"
	"aether/internal/infrastructure/terraform"
	"aether/internal/usecase"
	"aether/internal/worker"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

type mockProvisioner struct{}

func (m *mockProvisioner) Provision(ctx context.Context, job *domain.InfrastructureJob, logFunc func(string)) error {
	logFunc("Mock initializing...")
	log.Printf("Mock Provisioning: %s in %s", job.ProjectName, job.Region)
	time.Sleep(1 * time.Second)
	logFunc("Mock applying changes...")
	time.Sleep(1 * time.Second)
	logFunc("Mock success!")
	return nil
}

func main() {
	// 1. Initialize DB
	repo, err := db.NewSQLiteJobRepository("aether.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 2. Initialize Provisioner
	var provisioner domain.Provisioner
	provisioner, err = terraform.NewTerraformProvisioner("./terraform/modules")
	if err != nil {
		log.Printf("Warning: Terraform provisioner not initialized: %v. Running in mock mode.", err)
		provisioner = &mockProvisioner{}
	}

	// 3. Start Worker Pool
	wp := worker.NewWorkerPool(provisioner, repo, 5)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wp.Start(ctx)

	// 4. Set up UseCase and API
	uc := usecase.NewInfrastructureUseCase(repo, wp)
	handler := api.NewAPIHandler(uc)

	r := gin.Default()

	// Add CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	handler.RegisterRoutes(r)

	// 5. Run Server
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctxShutDown, cancelShutDown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutDown()

	if err := srv.Shutdown(ctxShutDown); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	wp.Stop()
	log.Println("Server exiting")
}
