package api

import (
	_ "github.com/LokeshBoran/ingestion-service/docs" // swaggo generated docs
	"github.com/LokeshBoran/ingestion-service/internal/auth"
	"github.com/LokeshBoran/ingestion-service/internal/metrics"
	"github.com/LokeshBoran/ingestion-service/internal/storage"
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
func NewRouter(store StorageReader, jwtAuth *auth.JWTAuth, checkpointer storage.Checkpointer, basicUser, basicPass string) *gin.Engine {
	r := gin.Default()
	r.Use(metrics.PrometheusMiddleware())

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.GET("/healthz", GetHealthCheckHandler())

	r.POST("/login", auth.LoginHandler(jwtAuth))

	// Protected routes
	protected := r.Group("/")
	protected.Use(auth.BasicAuthMiddleware(jwtAuth, basicUser, basicPass))
	protected.GET("/logs", GetLogsHandler(store))
	protected.GET("/checkpoint", func(c *gin.Context) {
		ts, err := checkpointer.LoadCheckpoint()
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"checkpoint": ts})
	})

	return r
}
