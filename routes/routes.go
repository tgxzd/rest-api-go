package routes

import (
    "rest-api/handlers"

    "github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
    router.GET("/albums", handlers.GetAlbums)
    router.POST("/albums", handlers.PostAlbums)
    router.GET("/albums/:id", handlers.GetAlbumByID)
}
