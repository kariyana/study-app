package main

import (
    "log"
    "net/http"

    "github.com/gin-gonic/gin"

    todohttp "study-app/internal/todo/presentation/http"
)

func main() {
    r := gin.Default()

    if err := r.SetTrustedProxies(nil); err != nil {
        log.Fatal(err)
    }

    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })

    api := r.Group("/api/v1")

    todoHandler := todohttp.NewHandler()
    todohttp.RegisterRoutes(api, todoHandler)

    if err := r.Run(":8080"); err != nil {
        log.Fatal(err)
    }
}