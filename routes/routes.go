package routes

import (
	"climate-visualization/handlers"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine){
	api:=r.Group("/api")
	api.GET("/get-current-data",handlers.GetCurrentData)
}