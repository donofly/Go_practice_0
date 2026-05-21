package main

import (
	"log"
	"net/http"

	"strategy-backend/internal/api"
	"strategy-backend/internal/api/middleware"
	"strategy-backend/internal/config"
	"strategy-backend/internal/repository"
	"strategy-backend/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. 初始化系統環境
	cfg := config.LoadConfig()

	// 2. 初始化資料庫連線
	db := config.InitDB(cfg.DBDSN)

	// 3. 初始化更多
	// Repositories
	userRepo := repository.NewUserRepository(db)
	strategyRepo := repository.NewStrategyRepository(db)

	// Services
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	strategyService := service.NewStrategyService(strategyRepo)

	// Handlers
	authHandler := api.NewAuthHandler(authService)
	strategyHandler := api.NewStrategyHandler(strategyService)

	// 4. 初始化 Gin
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRative, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	// 5. 註冊無須驗證的基礎健康檢查！
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "UP"})
	})

	// 6. 路由分組與保護
	apiV1 := r.Group("/api/v1")
	{
		// 🔒 認證相關路由
		authGroup := apiV1.Group("/auth")
		{
			authGroup.POST("/register", authHandler.RegisterHandler)
			authGroup.POST("/login", authHandler.LoginHandler)
			
			// 這個端點需要登入後才能拿
			authGroup.GET("/me", middleware.AuthMiddleware(cfg.JWTSecret), authHandler.MeHandler)
		}

		// 策略管理路由
		strategyGroup := apiV1.Group("/strategies")
		strategyGroup.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			strategyGroup.POST("", strategyHandler.CreateHandler)  // 新增
			strategyGroup.GET("", strategyHandler.ListHandler)  // 列表（含分頁篩選排序）
			strategyGroup.GET("/:id", strategyHandler.GetHandler)  // 單筆
			strategyGroup.PUT("/:id", strategyHandler.UpdateHandler) // 更新
			strategyGroup.DELETE("/:id", strategyHandler.DeleteHandler)  // 刪除
		}
	}

	// 7. 啟動後端伺服器
	log.Printf("【系統】後端服務正在 Port :%s 運行...", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("【系統】伺服器啟動失敗: %v", err)
	}
}