package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"auth-assessment/database"
	"auth-assessment/handlers"
	"auth-assessment/middleware"
	"auth-assessment/migrations"
	"auth-assessment/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	//Connect to PostgreSQL
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Databse connected successfully")

	// Run databse migrations
	if err := migrations.Run(db); err != nil {
		log.Fatal(err)
	}

	userService := &services.UserService{
		DB: db,
	}

	sessionService := &services.SessionService{
		DB: db,
	}

	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminUsername := os.Getenv("ADMIN_USERNAME")
	adminPassword := os.Getenv("ADMIN_PASSWORD")

	if err := userService.EnsureAdmin(
		context.Background(),
		adminEmail,
		adminUsername,
		adminPassword,
	); err != nil {
		log.Fatal("Failed to initialize admin:", err)
	}

	log.Println("Admin bootstrap completed")

	authHandler := &handlers.AuthHandler{
		Users:    userService,
		Sessions: sessionService,
	}

	profileHandler := &handlers.ProfileHandler{
		Users: userService,
	}

	adminHandler := &handlers.AdminHandler{
		Users:    userService,
		Sessions: sessionService,
	}

	//Membuat Gin Router
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
			"http://localhost:3000",
		},
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Accept",
		},
		AllowCredentials: true,
	}))

	router.POST("/api/auth/register", authHandler.Register)
	router.POST("/api/auth/login", authHandler.Login)
	router.POST("/api/auth/logout", authHandler.Logout)

	router.GET(
		"/api/profile",
		middleware.RequireAuth(sessionService),
		profileHandler.GetProfile,
	)

	adminRoutes := router.Group("/api/admin")
	adminRoutes.Use(middleware.RequireAuth(sessionService))
	adminRoutes.Use(middleware.RequireAdmin(userService))
	{
		adminRoutes.GET("/users", adminHandler.ListUsers)
		adminRoutes.POST("/users/:id/force-logout", adminHandler.ForceLogout)
	}

	//Membuat endpoint GET
	router.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Authentication API is running",
		})
	})

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
