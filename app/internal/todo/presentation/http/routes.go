package http

import "github.com/gin-gonic/gin"

// TODOのHTTP処理に必要なメソッドを定義
type TodoHandler interface {
	List(c *gin.Context)
	Get(c *gin.Context)
	Create(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

// TODOのルーティングを登録
func RegisterRoutes(api *gin.RouterGroup, handler *Handler) {
	todos := api.Group("/todos")

	todos.GET("", handler.List)
	todos.GET("/:id", handler.Get)
	todos.POST("", handler.Create)
	todos.PUT("/:id", handler.Update)
	todos.PATCH("/:id/complete", handler.Complete)
	todos.DELETE("/:id", handler.Delete)
}
