package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/ManTT-Data/golang-course/internal/handler"
	"github.com/ManTT-Data/golang-course/internal/service"
)

type Engine interface {
	Run() error
	ServeHTTP(w http.ResponseWriter, req *http.Request)
}

type engine struct {
	app *gin.Engine
	cfg *Config
}

func NewEngine(cfg *Config) Engine {
	// Generate UUID if instance ID is not set
	if cfg.InstanceID == "" {
		cfg.InstanceID = uuid.New().String()
	}

	api := &engine{
		app: gin.New(),
		cfg: cfg,
	}

	api.initRoutes()
	return api
}

func (e *engine) Run() error {
	return e.app.Run(fmt.Sprintf(":%s", e.cfg.AppPort))
}

func (e *engine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	e.app.ServeHTTP(w, req)
}

func (e *engine) initRoutes() {
	// genpass handler
	genPassSvc := service.NewGenPass()
	genPassHandler := handler.NewGenPass(genPassSvc)
	e.app.GET("/genpass", genPassHandler.GeneratePassword)

	// health check handler
	healthSvc := service.NewHealth(e.cfg.AppName, e.cfg.InstanceID)
	healthHandler := handler.NewHealth(healthSvc)
	e.app.GET("/health-check", healthHandler.HealthCheck)
}
