package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

// Upgrader is used to upgrade HTTP connections to WebSocket connections.
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}
// wsHandler handles WebSocket requests from clients.
func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Error upgrading:", err)
		return
	}
	defer conn.Close()

	for {
		// Read message from the client
		_, message, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("Error reading message:", err)
			break
		}
		fmt.Printf("Received: %s\\n", message)

		if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
			fmt.Println("Error writing message:", err)
			break
		}
	}
}

/////////////////////////////////////////////////////////////////
// Handling WebSocket Connections Concurrently
// When building real-time applications, it’s common to have multiple clients connected to your WebSocket server simultaneously. Handling these connections efficiently is crucial for performance and scalability.

// Using Goroutines for Concurrent Handling
// Golang’s lightweight concurrency model, powered by Goroutines, makes it easy to handle multiple WebSocket connections simultaneously.

func wsHandlerConcurrent(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Error upgrading:", err)
		return
	}
	defer conn.Close()
}

func handleConnection(conn *websocket.Conn) {
	
}

func main() {
	http.HandleFunc("/ws", wsHandler)
	fmt.Println("WebSocket server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
			fmt.Println("Error starting server:", err)
	}
}