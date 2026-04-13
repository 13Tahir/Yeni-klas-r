package handlers

import (
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development. Adjust for production!
	},
}

var (
	clients   = make(map[*websocket.Conn]bool) // Connected clients
	clientsMu sync.Mutex                       // Mutex to protect clients map
)

// WsHandler handles WebSocket requests (e.g. general chat or notifications hub)
func WsHandler(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Failed to set websocket upgrade:", err)
		return
	}
	defer conn.Close()

	// Register client
	clientsMu.Lock()
	clients[conn] = true
	clientsMu.Unlock()

	// Notify other users conceptually
	BroadcastMessage([]byte(`{"system": "A new learner joined the hub!"}`))

	for {
		messageType, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("Error reading message or client disconnected:", err)
			clientsMu.Lock()
			delete(clients, conn)
			clientsMu.Unlock()
			break
		}
		
		_ = messageType // using blank identifier since we default to TextMessage anyway

		// Act as an echo/broadcast server for now
		log.Printf("Received message: %s\n", msg)
		BroadcastMessage(msg)
	}
}

// BroadcastMessage sends a message payload to all connected WebSocket clients
func BroadcastMessage(message []byte) {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	for client := range clients {
		err := client.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Printf("Websocket sending error: %v", err)
			client.Close()
			delete(clients, client)
		}
	}
}
