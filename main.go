package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()

	server.GET("/events", getEvents)

	err := server.Run(":8082")

	if err != nil {
		fmt.Println("Error starting server")
		return
	}
	fmt.Println("Server started at: localhost:8082")
}

func getEvents(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Hello!"})
}
