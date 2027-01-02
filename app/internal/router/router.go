package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		todos := api.Group("/todos")
		{
			todos.GET("/", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "List all todos"})
			})
			todos.POST("/", func(c *gin.Context) {
				c.JSON(http.StatusCreated, gin.H{"message": "Todo created"})
			})
		}

		// ハンドラが増えたらここに追加、または別関数に委譲
	}

	return r
}
