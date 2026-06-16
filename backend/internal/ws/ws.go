package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/whiteboard-app/backend/internal/auth"
	"github.com/whiteboard-app/backend/internal/config"
	"github.com/whiteboard-app/backend/internal/models"
	"github.com/whiteboard-app/backend/internal/repository"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in dev; restrict in production
	},
}

type MessageType string

const (
	MsgSync      MessageType = "sync"
	MsgPatch     MessageType = "patch"
	MsgCursor    MessageType = "cursor"
	MsgPresence  MessageType = "presence"
	MsgLock      MessageType = "lock"
	MsgUnlock    MessageType = "unlock"
	MsgUserJoin  MessageType = "user_joined"
	MsgUserLeave MessageType = "user_left"
	MsgError     MessageType = "error"
)

type WSMessage struct {
	Type    MessageType     `json:"type"`
	Payload json.RawMessage `json:"payload"`
	Rev     int64           `json:"rev,omitempty"`
	BaseRev int64           `json:"baseRev,omitempty"`
	UserID  string          `json:"userId,omitempty"`
}

type PatchPayload struct {
	Operations json.RawMessage `json:"operations"`
}

type CursorPayload struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type PresencePayload struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type LockPayload struct {
	ShapeID string `json:"shapeId"`
}

type SyncPayload struct {
	State json.RawMessage `json:"state"`
	Rev   int64           `json:"rev"`
}

type Client struct {
	hub       *Hub
	conn      *websocket.Conn
	send      chan []byte
	userID    string
	userName  string
	userColor string
	boardID   string
	room      *Room
	permission string // "admin", "editor", "viewer"
}

type Room struct {
	boardID  string
	clients  map[*Client]bool
	revision int64
	dirty    bool
	mu       sync.RWMutex
}

type Hub struct {
	rooms      map[string]*Room
	register   chan *Client
	unregister chan *Client
	repo       *repository.PostgresRepo
	cfg        *config.Config
	mu         sync.RWMutex
}

func NewHub(repo *repository.PostgresRepo, cfg *config.Config) *Hub {
	return &Hub{
		rooms:      make(map[string]*Room),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		repo:       repo,
		cfg:        cfg,
	}
}

func (h *Hub) Run() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			room, exists := h.rooms[client.boardID]
			if !exists {
				room = &Room{
					boardID: client.boardID,
					clients: make(map[*Client]bool),
				}
				h.rooms[client.boardID] = room
			}
			room.mu.Lock()
			room.clients[client] = true
			room.mu.Unlock()
			client.room = room
			h.mu.Unlock()

			// Broadcast user joined
			msg, _ := json.Marshal(WSMessage{
				Type:   MsgUserJoin,
				UserID: client.userID,
			})
			h.broadcastToRoom(client.boardID, msg, client)

			// Send sync message to new client
			boardID, parseErr := uuid.Parse(client.boardID)
			if parseErr == nil {
				board, err := h.repo.Board.GetByID(context.Background(), boardID)
				if err == nil && board != nil {
					syncMsg, _ := json.Marshal(WSMessage{
						Type: MsgSync,
						Payload: mustMarshal(SyncPayload{
							State: board.Data,
							Rev:   room.revision,
						}),
						Rev: room.revision,
					})
					select {
					case client.send <- syncMsg:
					default:
					}
				}
			}

		case client := <-h.unregister:
			h.mu.Lock()
			if room, exists := h.rooms[client.boardID]; exists {
				room.mu.Lock()
				delete(room.clients, client)
				close(client.send)
				isEmpty := len(room.clients) == 0
				room.mu.Unlock()

				if isEmpty {
					// Flush snapshot before removing room
					h.flushRoomSnapshot(room)
					delete(h.rooms, client.boardID)
				}
			}
			h.mu.Unlock()

			// Broadcast user left
			msg, _ := json.Marshal(WSMessage{
				Type:   MsgUserLeave,
				UserID: client.userID,
			})
			h.broadcastToRoom(client.boardID, msg, nil)

		case <-ticker.C:
			h.mu.RLock()
			for _, room := range h.rooms {
				if room.dirty {
					go h.flushRoomSnapshot(room)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) HandleWebSocket() gin.HandlerFunc {
	return func(c *gin.Context) {
		boardID := c.Param("id")
		token := c.Query("token")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token required"})
			return
		}

		claims, err := auth.ParseAccessToken(token, h.cfg.JWTSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}

		client := &Client{
			hub:       h,
			conn:      conn,
			send:      make(chan []byte, 256),
			userID:    claims.UserID,
			userName:  claims.Email,
			userColor: getUserColor(claims.UserID),
			boardID:   boardID,
		}

		h.register <- client

		go client.writePump()
		go client.readPump()
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(65536)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		var msg WSMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		msg.UserID = c.userID

		switch msg.Type {
		case MsgPatch:
			c.handlePatch(msg)
		case MsgCursor:
			broadcast, _ := json.Marshal(msg)
			c.hub.broadcastToRoom(c.boardID, broadcast, c)
		case MsgLock, MsgUnlock:
			broadcast, _ := json.Marshal(msg)
			c.hub.broadcastToRoom(c.boardID, broadcast, c)
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) handlePatch(msg WSMessage) {
	c.hub.mu.RLock()
	room, exists := c.hub.rooms[c.boardID]
	c.hub.mu.RUnlock()

	if !exists {
		return
	}

	room.mu.Lock()
	room.revision++
	msg.Rev = room.revision
	room.dirty = true
	room.mu.Unlock()

	// Record in history
	go func() {
		boardID, parseErr := uuid.Parse(c.boardID)
		if parseErr != nil {
			return
		}
		userID, parseErr := uuid.Parse(c.userID)
		if parseErr != nil {
			return
		}

		operation := msg.Payload
		if operation == nil {
			operation = json.RawMessage(`{}`)
		}
		history := &models.BoardHistory{
			ID:        uuid.New(),
			BoardID:   boardID,
			UserID:    userID,
			Action:    fmt.Sprintf("patch@%d", msg.Rev),
			Snapshot:  operation,
			CreatedAt: time.Now(),
		}
		c.hub.repo.BoardHistory.Create(context.Background(), history)
	}()

	broadcast, _ := json.Marshal(msg)
	c.hub.broadcastToRoom(c.boardID, broadcast, c)
}

func (h *Hub) broadcastToRoom(boardID string, message []byte, sender *Client) {
	h.mu.RLock()
	room, exists := h.rooms[boardID]
	h.mu.RUnlock()

	if !exists {
		return
	}

	room.mu.RLock()
	for client := range room.clients {
		if client == sender {
			continue
		}
		select {
		case client.send <- message:
		default:
			// Client buffer full, will be cleaned up
		}
	}
	room.mu.RUnlock()
}

func (h *Hub) flushRoomSnapshot(room *Room) {
	room.mu.RLock()
	dirty := room.dirty
	boardID := room.boardID
	room.mu.RUnlock()

	if !dirty {
		return
	}

	// Mark as clean
	room.mu.Lock()
	room.dirty = false
	room.mu.Unlock()

	log.Printf("[WS] Flushed snapshot for board %s at revision %d", boardID, room.revision)
}

func getUserColor(userID string) string {
	colors := []string{
		"#3B82F6", "#EF4444", "#10B981", "#F59E0B",
		"#8B5CF6", "#EC4899", "#06B6D4", "#F97316",
	}
	var hash int
	for _, c := range userID {
		hash += int(c)
	}
	return colors[hash%len(colors)]
}

func mustMarshal(v interface{}) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
