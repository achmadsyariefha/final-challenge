package routers

import (
	"final-challenge/controllers"
	"final-challenge/middlewares"
	"os"

	"github.com/gin-gonic/gin"
)

func InitRoute() *gin.Engine {
	env := os.Getenv("APP_ENV")
	if env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()
	router.Use(gin.Recovery())
	router.Use(middlewares.CORSMiddleware)

	router.POST("/users/login", controllers.Login)
	router.POST("/users/register", controllers.Register)

	router.GET("/users", middlewares.AuthMiddleware, controllers.GetUser)

	return router
}