package handlers

import (
    "net/http"

    "rest-api/models"

    "github.com/gin-gonic/gin"
)

var Albums = []models.Album{
    {ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
    {ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
}

func GetAlbums(c *gin.Context) {
    c.JSON(http.StatusOK, Albums)
}

func PostAlbums(c *gin.Context) {
    var newAlbum models.Album

    if err := c.BindJSON(&newAlbum); err != nil {
        return
    }

    Albums = append(Albums, newAlbum)
    c.JSON(http.StatusCreated, newAlbum)
}

func GetAlbumByID(c *gin.Context) {
    id := c.Param("id")

    for _, a := range Albums {
        if a.ID == id {
            c.JSON(http.StatusOK, a)
            return
        }
    }

    c.JSON(http.StatusNotFound, gin.H{
        "message": "album not found",
    })
}
