package handlers

import (
	"github.com/VAISHAKH-GK/syncdraft-core/internal/store"
	"github.com/gin-gonic/gin"
)

func CreateDocument(c *gin.Context) {
	doc := store.Create()
	c.JSON(201, doc)
}

func GetDocument(c *gin.Context) {
	id := c.Param("id")
	doc := store.Get(id)
	if doc == nil {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, doc)
}

func UpdateDocument(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "invalid body"})
		return
	}
	doc := store.Upsert(id, body.Title, body.Content)
	c.JSON(200, doc)
}
