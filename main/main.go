package main

import (
	"checklist/pir"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode) // 生产环境
	// gin.SetMode(gin.DebugMode) // 开发环境

	// 创建 Gin 实例
	r := gin.Default()

	// 添加中间件
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	pir.Init_file()
	pir.Init_Client()
	fmt.Print("文件读取完成")
	pir.Query_path_map(1488)
	// 基本路由
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to Gin API",
			"status":  "success",
		})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})

	// API 路由组
	api := r.Group("/api/v1")
	{
		api.GET("/users", getUsers)
		api.POST("/users", createUser)
		api.GET("/users/:id", getUserByID)
	}

	// 启动服务
	port := ":8080"
	log.Printf("Server starting on port %s", port)
	if err := r.Run(port); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

// 示例 handler 函数
func getUsers(c *gin.Context) {
	// 业务逻辑
	c.JSON(200, gin.H{
		"users": []string{"user1", "user2"},
	})
}

func createUser(c *gin.Context) {
	// 创建用户逻辑
	c.JSON(201, gin.H{
		"message": "User created",
	})
}

func getUserByID(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{
		"id":   id,
		"name": "John Doe",
	})
}
