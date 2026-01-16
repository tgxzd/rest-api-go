package main

import (
    "rest-api/routes"

    "github.com/gin-gonic/gin"
)

func main() {
    router := gin.Default()

    routes.RegisterRoutes(router)

    router.Run(":8080")
}
