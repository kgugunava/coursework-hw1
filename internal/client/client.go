package client

import (
	"context"
	"log"

	openrouter "github.com/revrost/go-openrouter"
)

type OpenRouterClient struct {
	client *openrouter.Client
}

func NewOpenRouterClient(apiKey string) *OpenRouterClient {
	client := openrouter.NewClient(
		apiKey,
	)
	return &OpenRouterClient{client: client}
}

func (cl *OpenRouterClient) CreateChatRequest(ctx context.Context, req openrouter.ChatCompletionRequest) (openrouter.ChatCompletionResponse, error) {
	response, err := cl.client.CreateChatCompletion(ctx, req)
	if err != nil {
		log.Fatal(err)
		return response, err
	}
	return response, nil
}