package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const logging_service_address = "http://localhost:8082"
const messages_service_address = "http://localhost:8083"

func main() {
	g := gin.Default()

	g.POST("/", UploadMessageController)
	g.GET("/", GetMessagesController)

	g.Run(":8081")
}

type MsgRequest struct {
	Msg string
}

func UploadMessageController(c *gin.Context) {
	req := new(MsgRequest)
	if err := c.Bind(req); err != nil {
		c.JSON(http.StatusBadRequest, err)
		return
	}

	if err := sendMsg(req.Msg); err != nil {
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func GetMessagesController(c *gin.Context) {
	fmt.Println("1")
	logResp, err := getFromLoggingService()
	if err != nil {
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, err)
		return
	}
	fmt.Println(2)
	msgResp, err := getFromMessagesService()
	if err != nil {
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, fmt.Sprintf("%s %s", logResp, msgResp))
}

type MsgToLoggingService struct {
	UUID string
	Msg  string
}

func sendMsg(msg string) error {
	payload := MsgToLoggingService{
		UUID: uuid.New().String(),
		Msg:  msg,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/", logging_service_address), bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Optionally, check response status
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}

	return nil
}

func getFromLoggingService() (string, error) {
	resp, err := http.Get(fmt.Sprintf("%s/", logging_service_address))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var msgs string
	if err := json.NewDecoder(resp.Body).Decode(&msgs); err != nil {
		return "", err
	}
	return msgs, nil
}

func getFromMessagesService() (string, error) {
	resp, err := http.Get(fmt.Sprintf("%s/", messages_service_address))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var msgs string
	if err := json.NewDecoder(resp.Body).Decode(&msgs); err != nil {
		return "", err
	}
	return msgs, nil
}
