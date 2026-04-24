package handlers

import (
    "github.com/gin-gonic/gin"
    "github.com/VAISHAKH-GK/syncdraft-core/internal/store"
)

func GetDocument(c *gin.Context) {
    c.JSON(200, store.Get())
}

func UpdateDocument(c *gin.Context) {
    var body struct {
        Content string `json:"content"`
    }
    if err := c.ShouldBindJSON(&body); err != nil {
        c.JSON(400, gin.H{"error": "invalid body"})
        return
    }
    store.Update(body.Content)
    c.JSON(200, gin.H{"ok": true})
}