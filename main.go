package main

import (
	"github.com/gin-gonic/gin"

	"os"

	"log"
)

func main(){
	router := gin.Default()
	router.GET("/", printHello)

port := os.Getenv("PORT")
if port == "" {
    port = "3000"
}
if err := router.Run(":" + port); err != nil {
    log.Fatal(err)
}
}