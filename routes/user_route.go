package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/repkarepp/mc-kalak-backend/handler"
	"github.com/repkarepp/mc-kalak-backend/jwt"
	"github.com/repkarepp/mc-kalak-backend/middleware"
)

func User(route *gin.Engine, userHandler handler.IUserHandler, jwtService jwt.IJWT) {
	routes := route.Group("/api/v1/users").Use(middleware.Authentication(jwtService))
	{
		routes.GET("/profile", userHandler.GetProfile)
		routes.PATCH("/profile", userHandler.Update)
	}
}
