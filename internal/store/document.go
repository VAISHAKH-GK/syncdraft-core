package store

import (
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Client struct {
	Conn *websocket.Conn
	Send chan []byte
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.Mutex
}

func newHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
			}
			h.mu.Unlock()

		case msg := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				select {
				case client.Send <- msg:
				default:
					close(client.Send)
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

type Document struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	hub     *Hub
}

var (
	mu   sync.RWMutex
	docs = map[string]*Document{}
)

func getOrCreate(id string) *Document {
	doc, ok := docs[id]
	if !ok {
		doc = &Document{
			ID:  id,
			hub: newHub(),
		}
		docs[id] = doc
		go doc.hub.Run()
	}
	return doc
}

func Get(id string) *Document {
	mu.RLock()
	defer mu.RUnlock()
	doc := docs[id]
	if doc == nil {
		return nil
	}
	return &Document{ID: doc.ID, Title: doc.Title, Content: doc.Content}
}

func Upsert(id, title, content string) *Document {
	mu.Lock()
	defer mu.Unlock()
	doc := getOrCreate(id)
	doc.Title = title
	doc.Content = content
	return &Document{ID: doc.ID, Title: doc.Title, Content: doc.Content}
}

func Create() *Document {
	mu.Lock()
	defer mu.Unlock()
	id := uuid.NewString()
	doc := &Document{
		ID:    id,
		Title: "Untitled document",
		hub:   newHub(),
	}
	docs[id] = doc
	go doc.hub.Run()
	return &Document{ID: doc.ID, Title: doc.Title, Content: doc.Content}
}

func GetHub(id string) *Hub {
	mu.Lock()
	defer mu.Unlock()
	doc := getOrCreate(id)
	return doc.hub
}

func Broadcast(id string, msg []byte) {
	mu.RLock()
	defer mu.RUnlock()
	if doc, ok := docs[id]; ok {
		doc.hub.broadcast <- msg
	}
}

func RegisterClient(id string, client *Client) {
	hub := GetHub(id)
	hub.register <- client
}

func UnregisterClient(id string, client *Client) {
	mu.RLock()
	defer mu.RUnlock()
	if doc, ok := docs[id]; ok {
		doc.hub.unregister <- client
	}
}
