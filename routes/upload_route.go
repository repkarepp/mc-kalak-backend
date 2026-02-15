package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/repkarepp/mc-kalak-backend/handler"
	"github.com/repkarepp/mc-kalak-backend/jwt"
	"github.com/repkarepp/mc-kalak-backend/middleware"
)

func Upload(route *gin.Engine, uploadHandler handler.IUploadHandler, jwtService jwt.IJWT) {
	routes := route.Group("/api/v1/uploads").Use(middleware.Authentication(jwtService))
	{
		routes.POST("", uploadHandler.Upload)
	}
}
