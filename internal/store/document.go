package store

import (
    "sync"
    "github.com/google/uuid"
)

type Document struct {
    ID      string `json:"id"`
    Title   string `json:"title"`
    Content string `json:"content"`
}

var (
    mu   sync.RWMutex
    docs = map[string]*Document{}
)

func Get(id string) *Document {
    mu.RLock()
    defer mu.RUnlock()
    doc, ok := docs[id]
    if !ok {
        return nil
    }
    return &Document{ID: doc.ID, Title: doc.Title, Content: doc.Content}
}

func Upsert(id, title, content string) *Document {
    mu.Lock()
    defer mu.Unlock()
    doc, ok := docs[id]
    if !ok {
        doc = &Document{ID: id}
        docs[id] = doc
    }
    doc.Title = title
    doc.Content = content
    return &Document{ID: doc.ID, Title: doc.Title, Content: doc.Content}
}

func Create() *Document {
    mu.Lock()
    defer mu.Unlock()
    id := uuid.NewString()
    doc := &Document{ID: id, Title: "Untitled document", Content: ""}
    docs[id] = doc
    return &Document{ID: doc.ID, Title: doc.Title, Content: doc.Content}
}