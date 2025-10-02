package main

import (
	"test-tt/db"
	"test-tt/handlers"

	"github.com/gin-gonic/gin"
)

func main() {

	db.ConnectDB()

	r := gin.Default()

	r.POST("/events", handlers.CreateEvent)
	r.GET("/events/:id", handlers.GetEventById)
	r.GET("/events", handlers.GetEvents)

	r.Run(":8080")
}