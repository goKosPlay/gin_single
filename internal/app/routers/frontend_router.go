package routers

import (
	"gin_me/internal/app/handlers"
	"gin_me/internal/app/middleware"

	"github.com/gin-gonic/gin"
)

// setupFrontendRoutes configures all frontend API routes
func SetupFrontendRoutes(router *gin.Engine, frontendHandler *handlers.FrontendHandler) {
	// Frontend API routes (public and authenticated)
	api := router.Group("/api")
	{
		// Public routes
		SetupPublicRoutes(api, frontendHandler)

		// Protected routes (require authentication)
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			SetupProtectedRoutes(protected, frontendHandler)
		}
	}
}

// setupPublicRoutes configures public frontend routes
func SetupPublicRoutes(api *gin.RouterGroup, frontendHandler *handlers.FrontendHandler) {
	api.GET("/home", frontendHandler.GetHomeData)
}

// setupProtectedRoutes configures protected frontend routes that require authentication
func SetupProtectedRoutes(protected *gin.RouterGroup, frontendHandler *handlers.FrontendHandler) {
	protected.GET("/profile", frontendHandler.GetProfile)
}
