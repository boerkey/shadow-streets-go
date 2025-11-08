package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"shadow-streets/config"
	"shadow-streets/controllers"
	"shadow-streets/crons"
	"shadow-streets/helpers"
	"shadow-streets/middlewares"
	"shadow-streets/migrations"
	"shadow-streets/routes"

	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/api/option"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// Load .env file for local development
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Fetch environment variables
	appEnv := os.Getenv("APP_ENV")
	log.Printf("Running in %s environment", appEnv)

	// Initialize Firebase Admin SDK
	var opt option.ClientOption
	firebaseCredentialsJSON := os.Getenv("FIREBASE_CREDENTIALS_JSON")
	if firebaseCredentialsJSON != "" {
		log.Println("Initializing Firebase using credentials from FIREBASE_CREDENTIALS_JSON env var")
		opt = option.WithCredentialsJSON([]byte(firebaseCredentialsJSON))
	} else {
		localKeyPath := "keys/serviceAccountKey.json"
		log.Printf("FIREBASE_CREDENTIALS_JSON env var not set, attempting to use local key file: %s", localKeyPath)
		// Check if local file exists before using it
		if _, err := os.Stat(localKeyPath); err == nil {
			opt = option.WithCredentialsFile(localKeyPath)
		} else {
			log.Fatalf("Local Firebase key file not found at %s and FIREBASE_CREDENTIALS_JSON env var not set. Cannot initialize Firebase.", localKeyPath)
		}
	}

	ctx := context.Background()
	// Create Firebase config with Database URL from environment variable
	firebaseDatabaseURL := os.Getenv("FIREBASE_DATABASE_URL")
	if firebaseDatabaseURL == "" {
		log.Fatal("FIREBASE_DATABASE_URL environment variable is not set")
	}
	conf := &firebase.Config{
		DatabaseURL: firebaseDatabaseURL,
	}
	// Store the initialized app in config.FirebaseApp variable
	var err error
	config.FirebaseApp, err = firebase.NewApp(ctx, conf, opt)
	if err != nil {
		log.Fatalf("error initializing Firebase app: %v\n", err)
	}
	log.Println("Firebase Admin SDK initialized successfully")

	// Get database DSN
	dsn := os.Getenv("DB_CREDENTIALS")
	if dsn == "" {
		err := fmt.Errorf("database credentials not set")
		log.Fatal("DB_CREDENTIALS environment variable not set or empty: ", err)
	}
	// Set up database connection
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run migrations and seed data
	migrations.RunMigrations(db)

	// Set up the router and register routes
	router := gin.Default()

	router.Use(middlewares.CustomLogger(), gin.Recovery())
	// Serve static files correctly
	router.Static("/static", "./views/static")

	// Serve app-ads.txt file from the root domain
	router.StaticFile("/app-ads.txt", "./app-ads.txt")

	// Load only HTML templates
	router.LoadHTMLGlob("views/pages/*.html")

	// Serve the home page
	router.StaticFile("/", "./views/index.html")
	router.GET("/faq", controllers.Faq)
	router.GET("/gallery", controllers.Gallery)
	router.GET("/account_verified", controllers.AccountVerified)
	router.GET("/privacy_policy", controllers.PrivacyPolicy)
	router.GET("/eula", controllers.Eula)
	router.GET("/reset_password/:param", func(c *gin.Context) {
		// Extract the password reset token from the URL
		passwordResetToken := c.Param("param")

		// Call the password reset function
		helpers.PasswordResetConfirmationMail(c, db, passwordResetToken)
	})	// Web routes
	router.GET("/verify_email/:token", func(c *gin.Context) { controllers.VerifyEmail(c, db) })
	
	// Admin route for warning users
	adminApiRoutes := router.Group("/api/admin")
	{
		adminApiRoutes.GET("/warn-user", middlewares.HandleAdminWarnUser(db))
	}
	
	routes.RegisterRoutes(router, db)

	// Get the port from the environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090" // Default to port 8080 if not set
	}
	// Start the cron scheduler
	go crons.StartScheduler(db)

	// Start the server
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}

}
