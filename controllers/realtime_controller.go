package controllers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"

	"shadow-streets/helpers"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development; restrict in production
	},
}

// chatRooms holds all active connections organized by chat path
var chatRooms = struct {
	sync.RWMutex
	rooms map[string][]*websocket.Conn
}{
	rooms: make(map[string][]*websocket.Conn),
}

// RealtimeController handles the WebSocket connection upgrade
func RealtimeController(c *gin.Context) {
	chatPath := c.Query("chatPath")
	if chatPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Chat path required"})
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	// Register connection to the specified chat room
	registerConnection(conn, chatPath)

	// Get database from context
	db := c.MustGet("db").(*gorm.DB)
	messageService := helpers.NewMessageService(db)

	// Handle the WebSocket connection in a goroutine
	go handleConnection(conn, chatPath, messageService)
}

// registerConnection adds a WebSocket connection to a chat room
func registerConnection(conn *websocket.Conn, chatPath string) {
	chatRooms.Lock()
	defer chatRooms.Unlock()

	chatRooms.rooms[chatPath] = append(chatRooms.rooms[chatPath], conn)
	log.Printf("Client connected to chat: %s. Total connections: %d",
		chatPath, len(chatRooms.rooms[chatPath]))
}

// removeConnection removes a WebSocket connection from a chat room
func removeConnection(conn *websocket.Conn, chatPath string) {
	chatRooms.Lock()
	defer chatRooms.Unlock()

	connections := chatRooms.rooms[chatPath]
	for i, c := range connections {
		if c == conn {
			// Remove connection by swapping with the last element and truncating slice
			connections[i] = connections[len(connections)-1]
			chatRooms.rooms[chatPath] = connections[:len(connections)-1]
			break
		}
	}

	log.Printf("Client disconnected from chat: %s. Remaining connections: %d",
		chatPath, len(chatRooms.rooms[chatPath]))

	// Clean up empty rooms
	if len(chatRooms.rooms[chatPath]) == 0 {
		delete(chatRooms.rooms, chatPath)
	}
}

// handleConnection manages reading/writing messages for a WebSocket connection
func handleConnection(conn *websocket.Conn, chatPath string, messageService *helpers.MessageService) {
	defer func() {
		conn.Close()
		removeConnection(conn, chatPath)
	}()

	// Read loop
	for {
		// Read message from client
		_, p, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		// Process and store message
		message, err := messageService.CreateMessage(chatPath, p)
		if err != nil {
			log.Printf("error saving message: %v", err)
			continue
		}

		// Convert message to JSON for broadcasting
		responseJSON, err := json.Marshal(message)
		if err != nil {
			log.Printf("error serializing message: %v", err)
			continue
		}

		// Broadcast to all clients in this chat room
		broadcastMessage(chatPath, websocket.TextMessage, responseJSON)
	}
}

// broadcastMessage sends a message to all clients in a specific chat room
func broadcastMessage(chatPath string, messageType int, message []byte) {
	chatRooms.RLock()
	defer chatRooms.RUnlock()

	connections := chatRooms.rooms[chatPath]
	for _, conn := range connections {
		if err := conn.WriteMessage(messageType, message); err != nil {
			log.Printf("error broadcasting to client: %v", err)
			// Note: we don't remove the connection here as it might just be temporary failure
			// The read loop will detect closed connections and remove them
		}
	}
}

// GetChatMessages returns recent messages for a chat
func GetChatMessages(c *gin.Context) {
	chatPath := c.Query("chatPath")
	if chatPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Chat path required"})
		return
	}

	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 50 // Default if parsing fails
	}

	// Get database from context
	db := c.MustGet("db").(*gorm.DB)
	messageService := helpers.NewMessageService(db)

	messages, err := messageService.GetMessages(chatPath, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})
}
