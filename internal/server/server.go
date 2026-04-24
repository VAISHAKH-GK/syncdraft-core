package server

import (
    "github.com/gin-gonic/gin"
    "github.com/gin-contrib/cors"
    "github.com/VAISHAKH-GK/syncdraft-core/internal/handlers"
)

func Run() {
    r := gin.Default()

    r.Use(cors.New(cors.Config{
        AllowOrigins: []string{"http://localhost:5173"},
        AllowMethods: []string{"GET", "POST", "OPTIONS"},
        AllowHeaders: []string{"Content-Type"},
    }))

    r.GET("/health",   func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
    r.GET("/document", handlers.GetDocument)
    r.POST("/document", handlers.UpdateDocument)

    r.Run(":8080")
}