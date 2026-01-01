package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	cloudsqlpg "cloud.google.com/go/cloudsqlconn/postgres/pgxv5"
	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	firebase "firebase.google.com/go/v4"
	"github.com/stripe/stripe-go/v83"
	"google.golang.org/api/oauth2/v1"

	"github.com/drldavis/chat-news/config"
	"github.com/drldavis/chat-news/connection"
	"github.com/drldavis/chat-news/handler"
	"github.com/drldavis/chat-news/middleware"
	"github.com/drldavis/chat-news/service"
	"github.com/drldavis/chat-news/service/stripebilling"
	"github.com/drldavis/chat-news/store"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func getSecret(client *secretmanager.Client, projectID, secretID string) (string, error) {
	ctx := context.Background()
	req := &secretmanagerpb.AccessSecretVersionRequest{
		Name: fmt.Sprintf("projects/%s/secrets/%s/versions/latest", projectID, secretID),
	}

	result, err := client.AccessSecretVersion(ctx, req)
	if err != nil {
		return "", err
	}

	return string(result.Payload.Data), nil
}

type Secrets struct {
	DBUsername                 string
	DBPassword                 string
	OpenAIAPIKey               string
	StripeSecretKey            string
	StripePublishableKey       string
	StripeWebhookSigningSecret string
}

func connectDatabase(ctx context.Context, cfg *config.Config, secrets Secrets) (*sqlx.DB, func(), error) {
	if cfg.Local && cfg.DBHost != "" {
		encodedUsername := url.QueryEscape(secrets.DBUsername)
		encodedPassword := url.QueryEscape(secrets.DBPassword)
		dbURL := fmt.Sprintf("postgresql://%s:%s@%s/%s?sslmode=disable",
			encodedUsername, encodedPassword, cfg.DBHost, cfg.DBName,
		)
		db, err := sqlx.Connect("postgres", dbURL)
		if err != nil {
			return nil, nil, fmt.Errorf("connect local database: %w", err)
		}
		cleanup := func() {
			db.Close()
		}
		return db, cleanup, nil
	}

	driverName := fmt.Sprintf("cloudsql-postgres-%d", time.Now().UnixNano())
	cleanupDriver, err := cloudsqlpg.RegisterDriver(driverName)
	if err != nil {
		return nil, nil, fmt.Errorf("register Cloud SQL driver: %w", err)
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBInstanceConnection,
		secrets.DBUsername,
		secrets.DBPassword,
		cfg.DBName,
	)

	sqlDB, err := sql.Open(driverName, dsn)
	if err != nil {
		cleanupDriver()
		return nil, nil, fmt.Errorf("open Cloud SQL connection: %w", err)
	}
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetMaxOpenConns(10)

	db := sqlx.NewDb(sqlDB, "postgres")
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		cleanupDriver()
		return nil, nil, fmt.Errorf("ping Cloud SQL instance: %w", err)
	}

	cleanup := func() {
		db.Close()
		cleanupDriver()
	}

	return db, cleanup, nil
}

func main() {
	// Parse command line flags
	configPath := flag.String("config", "config.dev.json", "Path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		panic(fmt.Sprintf("Configuration validation failed: %v", err))
	}

	// Load secrets from Secret Manager
	var secrets Secrets

	ctx := context.Background()
	secretClient, err := secretmanager.NewClient(ctx)
	if err != nil {
		panic(fmt.Sprintf("Failed to create secret manager client: %v", err))
	}
	defer secretClient.Close()

	// Load database credentials
	if cfg.Local {
		secrets.DBUsername = "postgres"
		secrets.DBPassword = "password"
	} else {
		secrets.DBUsername, err = getSecret(secretClient, cfg.GCPProjectID, cfg.DBUsernameSecret)
		if err != nil {
			panic(fmt.Sprintf("Failed to load %s from Secret Manager: %v", cfg.DBUsernameSecret, err))
		}

		secrets.DBPassword, err = getSecret(secretClient, cfg.GCPProjectID, cfg.DBPasswordSecret)
		if err != nil {
			panic(fmt.Sprintf("Failed to load %s from Secret Manager: %v", cfg.DBPasswordSecret, err))
		}
	}

	// Load OpenAI API Key
	secrets.OpenAIAPIKey, err = getSecret(secretClient, cfg.GCPProjectID, cfg.OpenAIAPIKeySecret)
	if err != nil {
		panic(fmt.Sprintf("Failed to load %s from Secret Manager: %v", cfg.OpenAIAPIKeySecret, err))
	}

	secrets.StripeSecretKey, err = getSecret(secretClient, cfg.GCPProjectID, cfg.Stripe.SecretKeyName)
	if err != nil {
		panic(fmt.Sprintf("Failed to load %s from Secret Manager: %v", cfg.Stripe.SecretKeyName, err))
	}

	secrets.StripePublishableKey, err = getSecret(secretClient, cfg.GCPProjectID, cfg.Stripe.PublishableKeyName)
	if err != nil {
		panic(fmt.Sprintf("Failed to load %s from Secret Manager: %v", cfg.Stripe.PublishableKeyName, err))
	}

	secrets.StripeWebhookSigningSecret, err = getSecret(secretClient, cfg.GCPProjectID, cfg.Stripe.WebhookSigningSecretName)
	if err != nil {
		panic(fmt.Sprintf("Failed to load %s from Secret Manager: %v", cfg.Stripe.WebhookSigningSecretName, err))
	}

	// Connect to database
	db, cleanup, err := connectDatabase(ctx, cfg, secrets)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database: %v", err))
	}
	defer cleanup()

	// Initialize stores
	userStore := store.NewUserStore(db)
	articleStore := store.NewArticleStore(db)
	chatStore := store.NewChatStore(db)

	// Initialize external API clients
	hackerNewsClient := connection.NewHackerNewsClient()
	openaiClient := connection.NewOpenAIClient(secrets.OpenAIAPIKey)
	stripe.Key = secrets.StripeSecretKey
	stripeClient := connection.NewStripeClient(secrets.StripeSecretKey)

	// Initialize content extractor
	contentExtractor, err := connection.NewContentExtractor()
	if err != nil {
		panic(fmt.Sprintf("Failed to create ContentExtractor: %v", err))
	}
	defer contentExtractor.Close() // Ensure cleanup on shutdown

	// Initialize services
	healthService := service.NewHealthService()
	userService := service.NewUserService(userStore, cfg.DisableSignup)
	articleService := service.NewArticleService(articleStore, userStore, hackerNewsClient, openaiClient, contentExtractor)
	chatService := service.NewChatService(chatStore, articleStore, userStore, service.NewOpenAIChatClient(openaiClient), cfg.Stripe.UsageCaps, cfg.Local)
	billingClient := stripebilling.New(stripeClient)
	subscriptionService := service.NewSubscriptionService(userStore, billingClient, cfg.Stripe.PriceIDs)

	// Initialize OAuth2 service for token validation
	oauth2Service, err := oauth2.NewService(ctx)
	if err != nil {
		panic(fmt.Sprintf("Failed to create OAuth2 service: %v", err))
	}

	// Initialize Firebase
	firebaseConf := &firebase.Config{
		ProjectID: cfg.GCPProjectID,
	}
	firebaseApp, err := firebase.NewApp(ctx, firebaseConf)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize Firebase app: %v", err))
	}

	firebaseAuth, err := firebaseApp.Auth(ctx)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize Firebase auth: %v", err))
	}

	// Initialize CORS configuration
	corsConfig := cfg.GetCORSConfig()

	// Initialize handlers
	healthHandler := handler.NewHealthHandler(healthService)
	authHandler := handler.NewAuthHandler(userService)
	userHandler := handler.NewUserHandler(userService)
	billingHandler := handler.NewBillingHandler(subscriptionService, cfg.AppBaseURL)
	// Construct scheduler service account email from project and environment
	// Format: chatnews-scheduler-{environment}@{project-id}.iam.gserviceaccount.com
	schedulerServiceEmail := fmt.Sprintf("chatnews-scheduler-%s@%s.iam.gserviceaccount.com", cfg.Environment, cfg.GCPProjectID)

	ingestHandler := handler.NewIngestHandler(articleService, schedulerServiceEmail, oauth2Service, cfg)
	feedHandler := handler.NewFeedHandler(articleService, cfg)
	articleHandler := handler.NewArticleHandler(articleService)
	chatHandler := handler.NewChatHandler(chatService, userService, firebaseAuth, corsConfig)
	stripeWebhookHandler := handler.NewStripeWebhookHandler(secrets.StripeWebhookSigningSecret, subscriptionService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(cfg, firebaseAuth, userService)

	// Set up routes
	mux := http.NewServeMux()

	// Create API submux for all /api routes
	apiMux := http.NewServeMux()

	// Setup API routes (without /api prefix - StripPrefix will handle that)
	apiMux.HandleFunc("/health", healthHandler.Health)
	authHandler.SetupRoutes(apiMux, authMiddleware)
	userHandler.SetupRoutes(apiMux, authMiddleware)
	billingHandler.SetupRoutes(apiMux, authMiddleware)
	feedHandler.SetupRoutes(apiMux, authMiddleware)
	articleHandler.SetupRoutes(apiMux, authMiddleware)
	chatHandler.SetupRoutes(apiMux, authMiddleware)
	ingestHandler.SetupRoutes(apiMux)
	stripeWebhookHandler.SetupRoutes(apiMux)

	// Add debug routes only in local mode
	if cfg.Local {
		debugHandler := handler.NewDebugHandler(contentExtractor)
		debugHandler.SetupRoutes(apiMux)
	}

	// Mount API routes under /api prefix
	mux.Handle("/api/", http.StripPrefix("/api", apiMux))

	// Serve Vite static assets
	fs := http.FileServer(http.Dir("./frontend/dist/"))
	mux.Handle("/assets/", fs)
	mux.Handle("/favicon.ico", fs)

	// Catch-all: serve index.html for any unmatched GET request (SPA routing)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Only serve index.html for GET requests to avoid issues with API methods
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "./frontend/dist/index.html")
	})

	corsHandler := middleware.CORSMiddleware(corsConfig)(mux)
	wrapped := middleware.RecoverMiddleware(corsHandler)

	// Use PORT environment variable if set (for Cloud Run), otherwise use config
	port := cfg.Port
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = envPort
	}

	fmt.Printf("Server starting on port %s\n", port)

	if err := http.ListenAndServe(":"+port, wrapped); err != nil {
		panic(fmt.Sprintf("Server failed to start: %v", err))
	}
}
