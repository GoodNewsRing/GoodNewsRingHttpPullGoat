package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/config"
	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/handlers"
	"github.com/GoodNewsRing/GoodNewsRingHttpPullGoat/services"
)

func main() {
	// 加载配置
	cfg := config.GetConfig()
	
	// 创建指标服务
	metricService := services.NewMetricService()
	
	// 启动数据更新器
	updateInterval := time.Duration(cfg.UpdateInterval) * time.Second
	metricService.StartUpdating(updateInterval)
	defer metricService.StopUpdating()
	
	// 创建处理器
	apiHandler := handlers.NewAPIHandler(metricService)
	webHandler := handlers.NewWebHandler(metricService)
	
	// 设置Gin模式
	if cfg.LogLevel == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	
	// 创建路由器
	router := gin.Default()
	
	// 加载HTML模板
	router.LoadHTMLGlob("static/*.html")
	
	// 静态文件服务
	router.Static("/static", "./static")
	
	// Web界面路由
	router.GET("/", webHandler.Index)
	router.GET("/web/metrics", webHandler.GetMetricsData)
	
	// API路由
	api := router.Group("/api")
	{
		// 健康检查
		api.GET("/health", apiHandler.HealthCheck)
		
		// 指标相关API
		api.GET("/metrics", apiHandler.GetAllMetrics)
		api.POST("/metrics", apiHandler.CreateMetric)
		api.GET("/metrics/:id", apiHandler.GetMetric)
		api.PUT("/metrics/:id", apiHandler.UpdateMetric)
		api.DELETE("/metrics/:id", apiHandler.DeleteMetric)
		api.GET("/metrics/:id/value", apiHandler.GetMetricValue)
	}
	
	// CORS中间件
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-API-Token")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})
	
	// 启动服务器
	address := cfg.Host + ":" + cfg.Port
	log.Printf("HTTP拉取指标数据提供器启动中...")
	log.Printf("服务地址: http://%s", address)
	log.Printf("Web界面: http://%s", address)
	log.Printf("API文档: http://%s/api/health", address)
	log.Printf("数据更新间隔: %v", updateInterval)
	
	if err := router.Run(address); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
