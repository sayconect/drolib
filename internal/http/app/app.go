package app

import (
	authorsHandler "drolib/internal/http/handlers"
	"drolib/internal/provider/authorsProvider"
	"log/slog"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type App struct {
	db  *gorm.DB
	log *slog.Logger
}

func (a *App) New(db *gorm.DB, log *slog.Logger) *App {
	a.db = db
	a.log = log
	return a
}

func (a *App) Run() {
	route := gin.Default()
	route.Use(cors.New(cors.Config{ // TODO: set up CORS
		AllowOrigins: []string{"*"},
		// AllowMethods:     []string{"PUT", "PATCH"},
		// AllowHeaders:     []string{"Origin"},
		// ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		// AllowOriginFunc: []string{"*"},
		MaxAge: 12 * time.Hour,
	}))
	a.AddRouters(route)

	a.log.Info("Server started on :8085")
	err := route.Run(":8085")
	if err != nil {
		a.log.Error("Error starting server", "error", err)
	}

}

func (a *App) AddRouters(route *gin.Engine) *gin.Engine {
	authorsRout := route.Group("/authors")

	authorProv := new(authorsProvider.AuthorProvider).New(a.db)
	authorHand := new(authorsHandler.AuthorHandler).New(authorProv)
	authorsRout.POST("/", authorHand.Add)
	authorsRout.DELETE("/:id", authorHand.Remove)
	authorsRout.GET("/", authorHand.GetAll)
	authorsRout.GET("/:id", authorHand.GetByID)

	return route
}
