package main

import (
	"study-app/internal/router"
)

func main() {
	r := router.NewRouter()

	r.Run(":8080")
}