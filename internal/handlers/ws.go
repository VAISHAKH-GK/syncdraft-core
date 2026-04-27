package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/VAISHAKH-GK/syncdraft-core/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type WSMessage struct {
	Type    string `json:"type"` // "update"
	Title   string `json:"title"`
	Content string `json:"content"`
}

func WsHandler(c *gin.Context) {
	id := c.Param("id")

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("ws upgrade error:", err)
		return
	}

	client := &store.Client{
		Conn: conn,
		Send: make(chan []byte, 256),
	}

	store.RegisterClient(id, client)

	// Send current doc state to the new client immediately
	doc := store.Get(id)
	if doc != nil {
		msg, _ := json.Marshal(WSMessage{
			Type:    "update",
			Title:   doc.Title,
			Content: doc.Content,
		})
		client.Send <- msg
	}

	// Write pump — sends outgoing messages to this client
	go func() {
		defer conn.Close()
		for msg := range client.Send {
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				break
			}
		}
	}()

	// Read pump — receives changes from this client, saves + broadcasts
	defer func() {
		store.UnregisterClient(id, client)
		conn.Close()
	}()

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			break
		}
		var msg WSMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}
		if msg.Type == "update" {
			// Save to store
			store.Upsert(id, msg.Title, msg.Content)
			// Broadcast to all OTHER clients
			store.Broadcast(id, raw)
		}
	}
}
