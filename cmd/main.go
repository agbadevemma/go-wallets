package main

import (
	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-wallets/internal/config"
	"github.com/yourusername/go-wallets/internal/database"
	"github.com/yourusername/go-wallets/internal/logger"
	"github.com/yourusername/go-wallets/internal/middleware"
	UserHandler "github.com/yourusername/go-wallets/internal/users/handler"
	UserRepository "github.com/yourusername/go-wallets/internal/users/repository"
	UserService "github.com/yourusername/go-wallets/internal/users/service"
	walletHandler "github.com/yourusername/go-wallets/internal/wallet/handler"
	walletRepository "github.com/yourusername/go-wallets/internal/wallet/repository"
	walletService "github.com/yourusername/go-wallets/internal/wallet/service"
)

func main() {

	logger.InitLogger()
	logger.Log.Info("Starting the application...")

	// Load configuration
	cfg := config.NewConfig()

	//connect to the database with retry logic
	db, err := database.ConnectWithRetry(cfg.DBDSN)
	if err != nil {
		logger.Log.Error("Failed to connect to the database after retries", "err", err)
		return
	}
	defer db.Close()

	logger.Log.Info("Successfully connected to the database.")

	// Continue with the rest of your application logic...

	wRepo := walletRepository.NewMysqlWalletRepository(db)
	wSvc := walletService.NewWalletService(wRepo)
	wHandler := walletHandler.NewWalletHandler(wSvc)

	uRepo := UserRepository.NewMysqlUserRepository(db)
	uSvc := UserService.NewUserService(db, uRepo, wRepo)
	uHandler := UserHandler.NewUserHandler(uSvc)

	r := gin.New()
	r.Use(gin.Recovery())

	r.Use(middleware.ErrorHandler())

	//Public routes

	//Protected routes
	v1 := r.Group("/api/v1")
	{
		v1.POST("/users/register", uHandler.Register)
		v1.POST("/users/login", uHandler.Login)
		// v1.POST("/users", uHandler.Register)
		// v1.GET("/users/:id", uHandler.GetProfile)
		// v1.PUT("/users/:id", uHandler.UpdateProfile)

		protected := v1.Group("/protected")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/users/me", uHandler.GetProfile)
			protected.GET("/wallets/me", wHandler.GetMyWalletWallet)
		}

	}

	// Start the server
	logger.Log.Info("Server is running on port 8080...")
	if err := r.Run(":8080"); err != nil {
		logger.Log.Error("Failed to start the server: %v", err)
		return
	}

}
