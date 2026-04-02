package ws

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512 * 1024 // 512 KB
)

// Client represents a single WebSocket connection
type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	roomID string // optional room (e.g. user_id for OSINT tracker)
}

// Hub manages all active WebSocket clients and broadcasts messages
type Hub struct {
	mu      sync.RWMutex
	clients map[*Client]bool
	// Channel to broadcast to ALL clients
	Broadcast chan []byte
	// Channel to broadcast to a specific room
	RoomBroadcast chan RoomMessage
	register      chan *Client
	unregister    chan *Client
}

type RoomMessage struct {
	RoomID  string
	Payload []byte
}

func NewHub() *Hub {
	return &Hub{
		clients:       make(map[*Client]bool),
		Broadcast:     make(chan []byte, 256),
		RoomBroadcast: make(chan RoomMessage, 256),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
	}
}

// Run starts the hub event loop — call this in a goroutine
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
				close(client.send)
			}
			h.mu.Unlock()

		case message := <-h.Broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					// slow client — drop and remove
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()

		case rm := <-h.RoomBroadcast:
			h.mu.RLock()
			for client := range h.clients {
				if client.roomID == rm.RoomID {
					select {
					case client.send <- rm.Payload:
					default:
						close(client.send)
						delete(h.clients, client)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// RegisterClient registers a new client to the hub
func (h *Hub) RegisterClient(conn *websocket.Conn, roomID string) *Client {
	client := &Client{
		hub:    h,
		conn:   conn,
		send:   make(chan []byte, 256),
		roomID: roomID,
	}
	h.register <- client
	go client.writePump()
	go client.readPump()
	return client
}

// ClientCount returns number of connected clients
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// readPump handles incoming messages from client (pings etc.)
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Warn().Err(err).Str("room", c.roomID).Msg("ws: unexpected close")
			}
			break
		}
	}
}

// writePump sends messages from the hub to the client connection
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Warn().Err(err).Msg("ws: write error")
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
