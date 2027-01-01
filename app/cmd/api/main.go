package main

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kariyana/study-app/app/internal/platform/database"
	"github.com/kariyana/study-app/app/internal/todo/application"
	todoMysql "github.com/kariyana/study-app/app/internal/todo/infrastructure/mysql"
	todoHttp "github.com/kariyana/study-app/app/internal/todo/presentation/http"
)

func main() {
	ctx := context.Background()

	db, err := database.NewMySQL(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	todoRepository := todoMysql.NewTodoRepository(db)

	getTodoUseCase := application.NewGetTodoUseCase(todoRepository)
	listTodosUseCase := application.NewListTodosUseCase(todoRepository)
	createTodoUseCase := application.NewCreateTodoUseCase(todoRepository)
	updateTodoUseCase := application.NewUpdateTodoUseCase(todoRepository)
	completeTodoUseCase := application.NewCompleteTodoUseCase(todoRepository)
	deleteTodoUseCase := application.NewDeleteTodoUseCase(todoRepository)

	todoHandler := todoHttp.NewHandler(
		getTodoUseCase,
		listTodosUseCase,
		createTodoUseCase,
		updateTodoUseCase,
		completeTodoUseCase,
		deleteTodoUseCase,
	)

	r := gin.Default()

	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatal(err)
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	api := r.Group("/api/v1")

	todoHttp.RegisterRoutes(api, todoHandler)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
