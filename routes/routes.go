package routes

import (
	"crud-go-gin/controllers"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRoutes cấu hình tất cả routes cho ứng dụng
func SetupRoutes(router *gin.Engine) {
	// Khởi tạo controllers
	userController := controllers.NewUserController()
	postController := controllers.NewPostController()

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Server is running",
		})
	})

	// API routes group
	api := router.Group("/api")
	{
		// User routes
		users := api.Group("/users")
		{
			users.GET("", userController.GetUsers)          // GET /api/users
			users.POST("", userController.CreateUser)       // POST /api/users
			users.GET("/:id", userController.GetUser)       // GET /api/users/:id
			users.PUT("/:id", userController.UpdateUser)    // PUT /api/users/:id
			users.DELETE("/:id", userController.DeleteUser) // DELETE /api/users/:id
			
			// Get posts by user (dùng /:id thay vì /:user_id để tránh conflict)
			users.GET("/:id/posts", postController.GetPostsByUser) // GET /api/users/:id/posts
		}

		// Post routes
		posts := api.Group("/posts")
		{
			posts.GET("", postController.GetPosts)          // GET /api/posts
			posts.GET("/:id", postController.GetPost)       // GET /api/posts/:id
			posts.POST("", postController.CreatePost)       // POST /api/posts
			posts.PUT("/:id", postController.UpdatePost)    // PUT /api/posts/:id
			posts.DELETE("/:id", postController.DeletePost) // DELETE /api/posts/:id
		}
	}

	// Swagger documentation endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
