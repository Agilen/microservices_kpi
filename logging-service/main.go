package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var msgMap = make(map[string]string)

func main() {
	g := gin.Default()

	g.POST("/", ReceiveMessageController)
	g.GET("/", GetMessagesController)

	g.Run(":8082")
}

type MsgToLoggingService struct {
	UUID string
	Msg  string
}

func ReceiveMessageController(c *gin.Context) {
	req := new(MsgToLoggingService)
	if err := c.Bind(req); err != nil {
		c.JSON(http.StatusBadRequest, err)
	}
	msgMap[req.UUID] = req.Msg
	fmt.Println("Received message:", req.Msg, "with UUID:", req.UUID)

	c.JSON(http.StatusNoContent, nil)
}

func GetMessagesController(c *gin.Context) {
	msgs := make([]string, 0, len(msgMap))
	for _, v := range msgMap {
		msgs = append(msgs, v)
	}
	c.JSON(http.StatusOK, strings.Join(msgs, ", "))
}
