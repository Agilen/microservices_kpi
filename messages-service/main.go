package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	g := gin.Default()
	g.GET("/", func(c *gin.Context) {
		fmt.Println("Heelo")
		c.JSON(http.StatusNotImplemented, "not implemented yet")
	})

	g.Run(":8083")
}
