// Package websocket provides WebSocket functionality for real-time session communication
package websocket

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"guidara/internal/session"

	"github.com/gorilla/websocket"
)

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Inbound messages from clients
	broadcast chan []byte

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Session manager for subscribing to session events
	sessionManager session.Manager

	mutex sync.RWMutex
}

// Client represents a WebSocket client
type Client struct {
	hub *Hub

	// WebSocket connection
	conn *websocket.Conn

	// Buffered channel of outbound messages
	send chan []byte

	// Session subscriptions
	subscriptions map[string]bool
	mutex         sync.RWMutex
}

// Message represents a WebSocket message
type Message struct {
	Type      string      `json:"type"`
	SessionID string      `json:"sessionId,omitempty"`
	Data      interface{} `json:"data"`
}

// WebSocket upgrader
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(_ *http.Request) bool {
		// Allow connections from any origin for development
		// TODO: Implement proper origin checking for production
		return true
	},
}

// NewHub creates a new WebSocket hub
func NewHub(sessionManager session.Manager) *Hub {
	return &Hub{
		clients:        make(map[*Client]bool),
		broadcast:      make(chan []byte),
		register:       make(chan *Client),
		unregister:     make(chan *Client),
		sessionManager: sessionManager,
	}
}

// Run starts the hub and handles client registration/unregistration
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.mutex.Unlock()

			// Send initial connection confirmation
			message := Message{
				Type: "connected",
				Data: "WebSocket connection established",
			}
			if data, err := json.Marshal(message); err == nil {
				select {
				case client.send <- data:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)

				// Unsubscribe from all sessions
				client.unsubscribeAll()
			}
			h.mutex.Unlock()

		case message := <-h.broadcast:
			h.mutex.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mutex.RUnlock()
		}
	}
}

// HandleWebSocket handles WebSocket connections
func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := &Client{
		hub:           h,
		conn:          conn,
		send:          make(chan []byte, 256),
		subscriptions: make(map[string]bool),
	}

	h.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump()
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(512)
	c.conn.SetPongHandler(func(string) error {
		return nil
	})

	for {
		var msg Message
		err := c.conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		c.handleMessage(&msg)
	}
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *Client) writePump() {
	defer func() { _ = c.conn.Close() }()

	for message := range c.send {
		_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
			return
		}
	}
	
	// Channel closed, send close message
	_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
}

// handleMessage processes incoming WebSocket messages
func (c *Client) handleMessage(msg *Message) {
	switch msg.Type {
	case "subscribe":
		if msg.SessionID != "" {
			c.subscribeToSession(msg.SessionID)
		}
	case "unsubscribe":
		if msg.SessionID != "" {
			c.unsubscribeFromSession(msg.SessionID)
		}
	case "ping":
		// Respond with pong
		response := Message{
			Type: "pong",
			Data: "pong",
		}
		if data, err := json.Marshal(response); err == nil {
			select {
			case c.send <- data:
			default:
			}
		}
	}
}

// subscribeToSession subscribes the client to events from a specific session
func (c *Client) subscribeToSession(sessionID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.subscriptions[sessionID] {
		return // Already subscribed
	}

	// Subscribe to session events
	eventChan, err := c.hub.sessionManager.Subscribe(sessionID, c.getClientID())
	if err != nil {
		log.Printf("Failed to subscribe to session %s: %v", sessionID, err)
		return
	}

	c.subscriptions[sessionID] = true

	// Start goroutine to forward session events to client
	go c.forwardSessionEvents(sessionID, eventChan)
}

// unsubscribeFromSession unsubscribes the client from a specific session
func (c *Client) unsubscribeFromSession(sessionID string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if !c.subscriptions[sessionID] {
		return // Not subscribed
	}

	// Unsubscribe from session manager
	if err := c.hub.sessionManager.Unsubscribe(sessionID, c.getClientID()); err != nil {
		log.Printf("Failed to unsubscribe from session %s: %v", sessionID, err)
	}

	delete(c.subscriptions, sessionID)
}

// unsubscribeAll unsubscribes the client from all sessions
func (c *Client) unsubscribeAll() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for sessionID := range c.subscriptions {
		if err := c.hub.sessionManager.Unsubscribe(sessionID, c.getClientID()); err != nil {
			log.Printf("Failed to unsubscribe from session %s: %v", sessionID, err)
		}
	}

	c.subscriptions = make(map[string]bool)
}

// forwardSessionEvents forwards session events to the WebSocket client
func (c *Client) forwardSessionEvents(_ string, eventChan <-chan session.Event) {
	for event := range eventChan {
		message := Message{
			Type:      event.Type,
			SessionID: event.SessionID,
			Data:      event.Data,
		}

		data, err := json.Marshal(message)
		if err != nil {
			log.Printf("Failed to marshal session event: %v", err)
			continue
		}

		select {
		case c.send <- data:
		default:
			// Client send channel is full, stop forwarding
			return
		}
	}
}

// getClientID generates a unique client ID
func (c *Client) getClientID() string {
	return fmt.Sprintf("client-%p", c)
}
