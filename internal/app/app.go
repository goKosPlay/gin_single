package app

import (
	"context"
	"fmt"
	handlers2 "gin_me/internal/app/handlers"
	repository2 "gin_me/internal/app/repository"
	routers2 "gin_me/internal/app/routers"
	service2 "gin_me/internal/app/service"
	utils2 "gin_me/pkg/utils"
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
	if err := utils2.InitDatabase(); err != nil {
		return err
	}

	if err := utils2.AutoMigrate(); err != nil {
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
	userService          service2.UserService
	homeDataService      service2.HomeDataService
	messagingService     *service2.MessagingService
	backendHandler       *handlers2.BackendHandler
	frontendHandler      *handlers2.FrontendHandler
	advertisementHandler *handlers2.AdvertisementHandler
	categoryHandler      *handlers2.CategoryHandler
	contactHandler       *handlers2.ContactHandler
	noticeHandler        *handlers2.NoticeHandler
	backgroundHandler    *handlers2.BackgroundHandler
}

// initializeServices initializes all services and handlers
func (a *App) initializeServices() (*appServices, error) {
	// Initialize repository factory
	repoFactory := repository2.NewRepositoryFactory()

	// Initialize services
	userService := service2.NewUserService(repoFactory.GetUserRepository())
	homeDataService := service2.NewHomeDataService(repoFactory)
	advertisementService := service2.NewAdvertisementService(repoFactory.GetAdvertisementRepository())
	categoryService := service2.NewCategoryService(repoFactory.GetCategoryRepository())
	contactService := service2.NewContactService(repoFactory.GetContactRepository())
	noticeService := service2.NewNoticeService(repoFactory.GetNoticeRepository())
	backgroundService := service2.NewBackgroundService(repoFactory.GetBackgroundRepository())

	// Initialize messaging service
	messagingService := service2.NewMessagingService(config.GlobalConfig)

	// Initialize handlers
	backendHandler := handlers2.NewBackendHandler(
		userService,
		homeDataService,
		advertisementService,
		categoryService,
		contactService,
		noticeService,
		backgroundService,
	)

	frontendHandler := handlers2.NewFrontendHandler(
		userService,
		homeDataService,
		advertisementService,
		categoryService,
		contactService,
		noticeService,
		backgroundService,
	)

	advertisementHandler := handlers2.NewAdvertisementHandler(advertisementService)
	categoryHandler := handlers2.NewCategoryHandler(categoryService)
	contactHandler := handlers2.NewContactHandler(contactService)
	noticeHandler := handlers2.NewNoticeHandler(noticeService)
	backgroundHandler := handlers2.NewBackgroundHandler(backgroundService)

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
	routers2.SetupFrontendRoutes(r, services.frontendHandler)

	// Setup backend routes with JWT auth middleware
	routers2.SetupBackendRoutes(
		r,
		services.backendHandler,
		services.advertisementHandler,
		services.categoryHandler,
		services.contactHandler,
		services.noticeHandler,
		services.backgroundHandler,
	)

	// Setup frontend routes (public and protected)
	routers2.SetupFrontendRoutes(r, services.frontendHandler)

	// Setup backend routes (admin only)
	routers2.SetupBackendRoutes(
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
