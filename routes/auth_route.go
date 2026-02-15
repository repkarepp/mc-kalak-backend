package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/repkarepp/mc-kalak-backend/handler"
	"github.com/repkarepp/mc-kalak-backend/jwt"
)

func Auth(route *gin.Engine, authHandler handler.IAuthHandler, jwtService jwt.IJWT) {
	routes := route.Group("/api/v1/auth")
	{
		routes.POST("/login", authHandler.Login)
	}
}
