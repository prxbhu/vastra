package main

import (
	"net"
	"net/http"
	"time"
	"vastra/config"
	"vastra/db"
	_ "vastra/docs"
	"vastra/logger"
	"vastra/routes"

	"github.com/gin-contrib/cors"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"
)

// @title           Vastra API
// @version         1.0
// @description     A Strava-like cycling platform API for tracking activities, segments, clubs, and social interactions.
// @host            localhost:8080
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	logger.LogInfo("Starting Vastra Service...")

	godotenv.Load()
	config.Load()

	logger.LogDebug("Loaded configuration:", config.AppConfig)

	net.DefaultResolver.PreferGo = true

	db.InitDB()
	server := gin.Default()
	enableCORS(server)

	server.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	server.GET("/ping", ping)
	server.GET("/health", health)

	routes.RegisterRoutes(server)

	server.Run(":8080")

}

func ping(context *gin.Context) {
	context.JSON(http.StatusTeapot, gin.H{"message": "pong"})
}

func health(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func enableCORS(server *gin.Engine) {
	server.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000",
		},
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Authorization",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
}
