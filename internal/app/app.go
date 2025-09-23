package app

import (
	"context"
	"fmt"
	"gin_me/internal/app/handlers"
	"gin_me/internal/app/repositories"
	"gin_me/internal/app/routers"
	"gin_me/internal/app/service"
	"gin_me/pkg/utils"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"gin_me/config"
)

const (
	shutdownTimeout = 5 * time.Second
)

// App represents the application with its dependencies
type App struct {
	server *http.Server
}

// NewApp creates a new instance of the application
func NewApp() *App {
	return &App{}
}

// Initialize sets up the application dependencies
func (a *App) Initialize() error {
	// Load configuration
	config.LoadConfig()

	// Initialize database
	if err := utils.InitDatabase(); err != nil {
		return err
	}

	if err := utils.AutoMigrate(); err != nil {
		return err
	}

	// Initialize services
	services, err := a.initializeServices()
	if err != nil {
		return err
	}

	// Set Gin mode
	gin.SetMode(config.GlobalConfig.Server.GinMode)

	// Setup router
	r := a.setupRouter(services)

	// Create HTTP server
	a.server = &http.Server{
		Addr:    ":" + config.GlobalConfig.Server.Port,
		Handler: r,
	}

	return nil
}

// Run starts the HTTP server and handles graceful shutdown
func (a *App) Run() error {
	// Start server in a goroutine
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Server is running on %s\n", a.server.Addr)
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		return fmt.Errorf("server error: %v", err)
	case <-quit:
		log.Println("Shutting down server...")

		// The context is used to inform the server it has 5 seconds to finish
		// the request it is currently handling
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := a.server.Shutdown(ctx); err != nil {
			return fmt.Errorf("server forced to shutdown: %v", err)
		}

		log.Println("Server exiting")
	}

	return nil
}

// appServices holds all service and handler instances
type appServices struct {
	userService          service.UserService
	homeDataService      service.HomeDataService
	messagingService     *service.MessagingService
	backendHandler       *handlers.BackendHandler
	frontendHandler      *handlers.FrontendHandler
	advertisementHandler *handlers.AdvertisementHandler
	categoryHandler      *handlers.CategoryHandler
	contactHandler       *handlers.ContactHandler
	noticeHandler        *handlers.NoticeHandler
	backgroundHandler    *handlers.BackgroundHandler
}

// initializeServices initializes all services and handlers
func (a *App) initializeServices() (*appServices, error) {
	// Initialize repository factory
	repoFactory := repositories.NewRepositoryFactory()

	// Initialize services
	userService := service.NewUserService(repoFactory.GetUserRepository())
	homeDataService := service.NewHomeDataService(repoFactory)
	advertisementService := service.NewAdvertisementService(repoFactory.GetAdvertisementRepository())
	categoryService := service.NewCategoryService(repoFactory.GetCategoryRepository())
	contactService := service.NewContactService(repoFactory.GetContactRepository())
	noticeService := service.NewNoticeService(repoFactory.GetNoticeRepository())
	backgroundService := service.NewBackgroundService(repoFactory.GetBackgroundRepository())

	// Initialize messaging service
	messagingService := service.NewMessagingService(config.GlobalConfig)

	// Initialize handlers
	backendHandler := handlers.NewBackendHandler(
		userService,
		homeDataService,
		advertisementService,
		categoryService,
		contactService,
		noticeService,
		backgroundService,
	)

	frontendHandler := handlers.NewFrontendHandler(
		userService,
		homeDataService,
		advertisementService,
		categoryService,
		contactService,
		noticeService,
		backgroundService,
	)

	advertisementHandler := handlers.NewAdvertisementHandler(advertisementService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	contactHandler := handlers.NewContactHandler(contactService)
	noticeHandler := handlers.NewNoticeHandler(noticeService)
	backgroundHandler := handlers.NewBackgroundHandler(backgroundService)

	return &appServices{
		userService:          userService,
		homeDataService:      homeDataService,
		messagingService:     messagingService,
		backendHandler:       backendHandler,
		frontendHandler:      frontendHandler,
		advertisementHandler: advertisementHandler,
		categoryHandler:      categoryHandler,
		contactHandler:       contactHandler,
		noticeHandler:        noticeHandler,
		backgroundHandler:    backgroundHandler,
	}, nil
}

// setupRouter initializes the router with all routes and middleware
func (a *App) setupRouter(services *appServices) *gin.Engine {
	r := gin.Default()

	// Setup frontend routes
	routers.SetupFrontendRoutes(r, services.frontendHandler)

	// Setup backend routes with JWT auth middleware
	routers.SetupBackendRoutes(
		r,
		services.backendHandler,
		services.advertisementHandler,
		services.categoryHandler,
		services.contactHandler,
		services.noticeHandler,
		services.backgroundHandler,
	)

	// Setup frontend routes (public and protected)
	routers.SetupFrontendRoutes(r, services.frontendHandler)

	// Setup backend routes (admin only)
	routers.SetupBackendRoutes(
		r,
		services.backendHandler,
		services.advertisementHandler,
		services.categoryHandler,
		services.contactHandler,
		services.noticeHandler,
		services.backgroundHandler,
	)

	return r
}
