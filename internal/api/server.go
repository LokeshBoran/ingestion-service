package api

import (
	"net/http"

	_ "github.com/LokeshBoran/ingestion-service/docs" // swaggo generated docs
	"github.com/LokeshBoran/ingestion-service/internal/auth"
	"github.com/LokeshBoran/ingestion-service/internal/metrics"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Data Ingestion Service API
// @version 1.0
// @description API for retrieving ingested logs.
// @securityDefinitions.basic BasicAuth
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

// NewRouter creates the Gin router with routes and middleware
func NewRouter(store StorageReader, jwtAuth *auth.JWTAuth) *gin.Engine {
	r := gin.Default()
	// Prometheus metrics
	r.Use(metrics.PrometheusMiddleware())

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Public health check
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Auth routes
	authGroup := r.Group("/")
	authGroup.POST("/login", auth.LoginHandler(jwtAuth))

	// Protected routes
	protected := r.Group("/")
	protected.Use(auth.BasicAuthMiddleware(jwtAuth))
	protected.GET("/logs", GetLogsHandler(store))

	return r
}
