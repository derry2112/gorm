package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mod/internal/handler"
)

type Handlers struct {
	User *handler.UserHandler
}

func New(handlers Handlers) *gin.Engine {
	router := gin.Default()

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	api := router.Group("/api/v1")
	{
		registerUserRoutes(api, handlers.User)
	}

	return router
}

func registerUserRoutes(
	api *gin.RouterGroup,
	userHandler *handler.UserHandler,
) {
	users := api.Group("/users")
	{
		users.POST("", userHandler.Create)
		users.GET("", userHandler.GetAll)
		users.GET("/:id", userHandler.GetByID)
		users.PUT("/:id", userHandler.Update)
		users.DELETE("/:id", userHandler.Delete)
	}
}
