package app

import (

	"github.com/gin-gonic/gin"
	"github.com/kgugunava/coursework-hw1/internal/router"
	"github.com/kgugunava/coursework-hw1/internal/server"
	"github.com/kgugunava/coursework-hw1/internal/client"
	"github.com/kgugunava/coursework-hw1/internal/config"
)

type App struct {

}

func NewApp() *App{
	return &App{}
}

func (a *App) Run() {
	cfg := config.NewConfig()
	cfg.Init()

	cl := client.NewOpenRouterClient(cfg.OpenRouterApiKey)

	r := router.NewRouter()

	s := server.NewServer()

	r.Engine.GET("/ping", func(c *gin.Context) {
		s.PingHandler(c)
	})

	r.Engine.GET("/api/send-request-to-model", func(c *gin.Context) {
		s.RequestToModelHandler(c, cl, cfg.ModelName)
	})

	r.Engine.Run(cfg.ServerAddress)
}