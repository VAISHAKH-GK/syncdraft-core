package store

import "sync"

type Document struct {
    Content string `json:"content"`
}

var (
    mu  sync.RWMutex
    doc = &Document{Content: ""}
)

func Get() *Document {
    mu.RLock()
    defer mu.RUnlock()
    return &Document{Content: doc.Content}
}

func Update(content string) {
    mu.Lock()
    defer mu.Unlock()
    doc.Content = content
}