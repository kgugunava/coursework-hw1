package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"bufio"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/kgugunava/coursework-hw1/internal/client"

	openrouter "github.com/revrost/go-openrouter"
)

type Server struct {

}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) PingHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message" : "ping handler"})
}

func (s *Server) RequestToModelHandler(c *gin.Context, cl *client.OpenRouterClient, modelName string) {
	reader := bufio.NewReader(os.Stdin)
	prompt, err := reader.ReadString(byte('\n'))
	if err != nil {
		log.Fatal(err)
	}

	resp, err := cl.CreateChatRequest(context.Background(), openrouter.ChatCompletionRequest{
		Model: modelName,
		Messages: []openrouter.ChatCompletionMessage{
			{
				Role:    openrouter.ChatMessageRoleUser,
				Content: openrouter.Content{Text: prompt},
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.Choices[0].Message.Content.Text)
	c.JSON(http.StatusOK, resp)
}