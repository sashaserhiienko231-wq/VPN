package api

import (
	"vpn-backend/internal/middleware"
	"vpn-backend/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	authService *services.AuthService,
	vpnService *services.VPNService,
	serverService *services.ServerService,
	userService *services.UserService,
) {
	// Initialize handlers
	authHandler := NewAuthHandler(authService)
	vpnHandler := NewVPNHandler(vpnService)
	userHandler := NewUserHandler(userService)
	serverHandler := NewServerHandler(serverService)

	// Public routes
	public := router.Group("/api/v1")
	{
		public.POST("/auth/register", authHandler.Register)
		public.POST("/auth/login", authHandler.Login)
		public.POST("/auth/refresh", authHandler.RefreshToken)
		public.GET("/servers", vpnHandler.GetServers)
		public.GET("/servers/optimal", vpnHandler.GetOptimalRegion)
	}

	// Protected routes
	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(authService))
	{
		// Auth routes
		protected.POST("/auth/logout", authHandler.Logout)

		// VPN routes
		protected.POST("/vpn/connect", vpnHandler.Connect)
		protected.POST("/vpn/disconnect/:id", vpnHandler.Disconnect)
		protected.GET("/vpn/configurations", vpnHandler.GetConfigurations)
		protected.POST("/vpn/stats", vpnHandler.UpdateStats)

		// User routes
		protected.GET("/user/profile", userHandler.GetProfile)
		protected.PUT("/user/profile", userHandler.UpdateProfile)
		protected.POST("/user/change-password", userHandler.ChangePassword)
		protected.GET("/user/usage-stats", userHandler.GetUsageStats)
		protected.DELETE("/user/account", userHandler.DeleteAccount)
	}

	// Admin routes
	admin := router.Group("/api/v1/admin")
	admin.Use(middleware.AuthMiddleware(authService))
	admin.Use(middleware.AdminMiddleware())
	{
		admin.GET("/servers", serverHandler.GetServers)
		admin.GET("/servers/:id/stats", serverHandler.GetServerStats)
		admin.GET("/stats/global", serverHandler.GetGlobalStats)
		admin.POST("/servers", serverHandler.AddServer)
		admin.PUT("/servers/:id", serverHandler.UpdateServer)
		admin.DELETE("/servers/:id", serverHandler.DeactivateServer)
	}
}
