// pkg/httputil/websocket.go
package httputil

import (
    "github.com/gorilla/websocket"
    "net/http"
    "sync"
)

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        // Implement your origin check logic
        return true
    },
}

// WSHandler wraps websocket connection handling
type WSHandler struct {
    // Connections maintains active websocket connections
    connections sync.Map
    // Handle incoming messages
    handleMessage func([]byte) error
}

// NewWSHandler creates a new websocket handler
func NewWSHandler(msgHandler func([]byte) error) *WSHandler {
    return &WSHandler{
        handleMessage: msgHandler,
    }
}

// ServeWS handles websocket connections
func (h *WSHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        RespondError(w, http.StatusInternalServerError, "websocket_error", "Failed to upgrade connection", err.Error())
        return
    }

    // Store connection
    connID := GenerateRequestID()
    h.connections.Store(connID, conn)
    
    // Clean up on disconnect
    defer func() {
        h.connections.Delete(connID)
        conn.Close()
    }()

    // Handle messages
    for {
        _, message, err := conn.ReadMessage()
        if err != nil {
            break
        }

        if err := h.handleMessage(message); err != nil {
            // Send error message to client
            conn.WriteMessage(websocket.TextMessage, []byte(err.Error()))
        }
    }
}

// Broadcast sends a message to all connected clients
func (h *WSHandler) Broadcast(message []byte) {
    h.connections.Range(func(key, value interface{}) bool {
        if conn, ok := value.(*websocket.Conn); ok {
            conn.WriteMessage(websocket.TextMessage, message)
        }
        return true
    })
}