package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)
func printHello(c *gin.Context){
	c.String(http.StatusOK, "Hello World")
}