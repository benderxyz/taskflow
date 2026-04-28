package websocket

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Message struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
}

type Client struct {
	Hub    *Hub
	Conn   *websocket.Conn
	UserID int64
	Send   chan []byte
}

type Hub struct {
	clients    map[int64][]*Client
	broadcast  chan struct {
		userID  int64
		message []byte
	}
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[int64][]*Client),
		broadcast:  make(chan struct{ userID int64; message []byte }, 256),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.clients[client.userID] = append(h.clients[client.userID], client)
			h.mu.Unlock()
			log.Printf("WebSocket client connected: user_id=%d", client.userID)

		case client := <-h.Unregister:
			h.mu.Lock()
			if clients, ok := h.clients[client.userID]; ok {
				for i, c := range clients {
					if c == client {
						h.clients[client.userID] = append(clients[:i], clients[i+1:]...)
						break
					}
				}
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("WebSocket client disconnected: user_id=%d", client.userID)

		case broadcast := <-h.broadcast:
			h.mu.RLock()
			if clients, ok := h.clients[broadcast.userID]; ok {
				for _, client := range clients {
					select {
					case client.send <- broadcast.message:
					default:
						close(client.send)
						delete(h.clients, broadcast.userID)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) BroadcastToUser(userID int64, messageType string, payload interface{}) {
	message := Message{
		Type:      messageType,
		Payload:   payload,
		Timestamp: time.Now(),
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal WebSocket message: %v", err)
		return
	}

	h.broadcast <- struct {
		userID  int64
		message []byte
	}{userID: userID, message: data}
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, _, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (c *Client) WritePump() {
	defer c.Conn.Close()

	for message := range c.Send {
		err := c.Conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			break
		}
	}
}
