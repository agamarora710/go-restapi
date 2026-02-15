package routes

import (
	"restapi/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {

	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)
	server.POST("/signup", signup)
	server.POST("/login", login)
	server.Use(middlewares.Authenticate)
	authenticate := server.Group("/", middlewares.Authenticate)
	authenticate.POST("/events", createEvent)
	authenticate.PUT("/events/:id", updateEvent)
	authenticate.DELETE("/events/:id", deleteEvent)
	authenticate.POST("events/:id/register", registerForEvent)
	authenticate.DELETE("events/:id/cancel", cancelRegistration)
}
