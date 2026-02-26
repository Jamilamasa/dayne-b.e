package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/dayn/dayne-be/internal/config"
	"github.com/dayn/dayne-be/internal/handlers"
	"github.com/dayn/dayne-be/internal/mailer"
	"github.com/dayn/dayne-be/internal/migrate"
	"github.com/dayn/dayne-be/internal/repository"
	"github.com/dayn/dayne-be/internal/services"
	"github.com/dayn/dayne-be/internal/storage"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := repository.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer db.Close()

	if cfg.AutoMigrate {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if err := migrate.Run(ctx, db); err != nil {
			log.Fatalf("failed to apply migrations: %v", err)
		}
	}

	loanRepo := repository.NewLoanRepo(db)
	paymentRepo := repository.NewPaymentRepo(db)
	adjustRepo := repository.NewAdjustmentRepo(db)
	auditRepo := repository.NewAuditRepo(db)

	var st *storage.Client
	if cfg.R2Enabled() {
		client, err := storage.New(cfg)
		if err != nil {
			log.Printf("failed to initialize R2 client: %v", err)
		} else {
			st = client
		}
	} else {
		log.Println("R2 is not configured. Proof upload endpoints will be unavailable.")
	}

	m := mailer.New(cfg)
	loanService := services.NewLoanService(cfg, loanRepo, paymentRepo, adjustRepo, auditRepo, m, st)

	loanHandler := handlers.NewLoanHandler(loanService)
	cronHandler := handlers.NewCronHandler(loanService, cfg)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(buildCORS(cfg))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().UTC()})
	})

	v1 := r.Group("/v1")
	{
		v1.POST("/loans", loanHandler.CreateLoan)
		v1.GET("/loans/manage/:manageToken", loanHandler.GetManageLoan)
		v1.POST("/loans/manage/:manageToken/payments", loanHandler.CreatePayment)
		v1.POST("/loans/manage/:manageToken/uploads/proof/presign", loanHandler.PresignProofUpload)
		v1.GET("/loans/manage/:manageToken/payments/:paymentID/proof-url", loanHandler.GetProofURLForManage)

		v1.GET("/loans/public/:publicToken", loanHandler.GetPublicLoan)
		v1.GET("/loans/archive/:archivedToken", loanHandler.GetArchivedLoan)
		v1.POST("/loans/public/:publicToken/waivers", loanHandler.CreateLoanWaiver)
		v1.POST("/loans/public/:publicToken/payments/:paymentID/approve", loanHandler.ApprovePayment)
		v1.POST("/loans/public/:publicToken/payments/:paymentID/reject", loanHandler.RejectPayment)
		v1.GET("/loans/public/:publicToken/payments/:paymentID/proof-url", loanHandler.GetProofURLForPublic)
		v1.GET("/loans/archive/:archivedToken/payments/:paymentID/proof-url", loanHandler.GetProofURLForArchive)

		v1.POST("/cron/reminders/due", cronHandler.RunDueReminder)
	}

	addr := ":" + cfg.Port
	log.Printf("dayne-be listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func buildCORS(cfg *config.Config) gin.HandlerFunc {
	if len(cfg.AllowedOrigins) == 0 {
		return cors.New(cors.Config{
			AllowAllOrigins: true,
			AllowMethods:    []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowHeaders:    []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Cron-Secret"},
		})
	}

	return cors.New(cors.Config{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Cron-Secret"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}
