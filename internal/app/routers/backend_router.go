package routers

import (
	handlers2 "gin_me/internal/app/handlers"
	"gin_me/internal/app/middleware"

	"github.com/gin-gonic/gin"
)

// SetupBackendRoutes configures all backend admin API routes
func SetupBackendRoutes(
	router *gin.Engine,
	backendHandler *handlers2.BackendHandler,
	advertisementHandler *handlers2.AdvertisementHandler,
	categoryHandler *handlers2.CategoryHandler,
	contactHandler *handlers2.ContactHandler,
	noticeHandler *handlers2.NoticeHandler,
	backgroundHandler *handlers2.BackgroundHandler,
) {
	// Backend API routes (admin only)
	admin := router.Group("/admin")
	admin.Use(middleware.AuthMiddleware())
	admin.Use(middleware.AdminMiddleware())
	{
		setupUserManagementRoutes(admin, backendHandler)
		setupAdvertisementRoutes(admin, advertisementHandler)
		setupCategoryRoutes(admin, categoryHandler)
		setupContactRoutes(admin, contactHandler)
		setupNoticeRoutes(admin, noticeHandler)
		setupBackgroundRoutes(admin, backgroundHandler)
	}
}

// setupUserManagementRoutes configures user management routes
func setupUserManagementRoutes(admin *gin.RouterGroup, backendHandler *handlers2.BackendHandler) {
	// User management
	admin.GET("/users", backendHandler.GetAllUsers)
	admin.GET("/users/:id", backendHandler.GetUserByID)
	admin.POST("/users", backendHandler.CreateUser)
	admin.PUT("/users/:id", backendHandler.UpdateUser)
	admin.DELETE("/users/:id", backendHandler.DeleteUser)

	// Dashboard
	admin.GET("/dashboard/stats", backendHandler.GetDashboardStats)
}

// setupAdvertisementRoutes configures advertisement management routes
func setupAdvertisementRoutes(admin *gin.RouterGroup, handler *handlers2.AdvertisementHandler) {
	admin.GET("/advertisements", handler.GetAllAdvertisements)
	admin.GET("/advertisements/:id", handler.GetAdvertisementByID)
	admin.POST("/advertisements", handler.CreateAdvertisement)
	admin.PUT("/advertisements/:id", handler.UpdateAdvertisement)
	admin.DELETE("/advertisements/:id", handler.DeleteAdvertisement)
}

// setupCategoryRoutes configures category management routes
func setupCategoryRoutes(admin *gin.RouterGroup, handler *handlers2.CategoryHandler) {
	admin.GET("/categories", handler.GetAllCategories)
	admin.GET("/categories/:id", handler.GetCategoryByID)
	admin.POST("/categories", handler.CreateCategory)
	admin.PUT("/categories/:id", handler.UpdateCategory)
	admin.DELETE("/categories/:id", handler.DeleteCategory)
}

// setupContactRoutes configures contact management routes
func setupContactRoutes(admin *gin.RouterGroup, handler *handlers2.ContactHandler) {
	admin.GET("/contacts", handler.GetAllContacts)
	admin.GET("/contacts/:id", handler.GetContactByID)
	admin.POST("/contacts", handler.CreateContact)
	admin.PUT("/contacts/:id", handler.UpdateContact)
	admin.DELETE("/contacts/:id", handler.DeleteContact)
}

// setupNoticeRoutes configures notice management routes
func setupNoticeRoutes(admin *gin.RouterGroup, handler *handlers2.NoticeHandler) {
	admin.GET("/notices", handler.GetAllNotices)
	admin.GET("/notices/:id", handler.GetNoticeByID)
	admin.POST("/notices", handler.CreateNotice)
	admin.PUT("/notices/:id", handler.UpdateNotice)
	admin.DELETE("/notices/:id", handler.DeleteNotice)
}

// setupBackgroundRoutes configures background management routes
func setupBackgroundRoutes(admin *gin.RouterGroup, handler *handlers2.BackgroundHandler) {
	admin.GET("/background", handler.GetBackground)
	admin.PUT("/background", handler.UpdateBackground)
}
