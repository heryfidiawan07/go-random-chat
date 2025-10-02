package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"fidchat/internal/config"
	"fidchat/internal/models"
	"fidchat/internal/services"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Hub struct {
	clients        map[*Client]bool
	broadcast      chan []byte
	register       chan *Client
	unregister     chan *Client
	sessions       map[string]*ChatSessionWS
	waitingClients map[string]*Client // gender -> client
	mu             sync.RWMutex
	chatService    *services.ChatService
}

type Client struct {
	hub       *Hub
	conn      *websocket.Conn
	send      chan []byte
	userID    string
	user      *models.User
	sessionID string
}

type ChatSessionWS struct {
	ID    string
	User1 *Client
	User2 *Client
}

type WebSocketHandler struct {
	hub         *Hub
	upgrader    websocket.Upgrader
	userService *services.UserService
	chatService *services.ChatService
}

func NewWebSocketHandler(cfg *config.WebSocketConfig, userService *services.UserService, chatService *services.ChatService) *WebSocketHandler {
	hub := &Hub{
		clients:        make(map[*Client]bool),
		broadcast:      make(chan []byte),
		register:       make(chan *Client),
		unregister:     make(chan *Client),
		sessions:       make(map[string]*ChatSessionWS),
		waitingClients: make(map[string]*Client),
		chatService:    chatService,
	}

	go hub.run()

	return &WebSocketHandler{
		hub: hub,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  cfg.ReadBufferSize,
			WriteBufferSize: cfg.WriteBufferSize,
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
		userService: userService,
		chatService: chatService,
	}
}

func (h *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		http.Error(w, "Invalid user_id", http.StatusBadRequest)
		return
	}

	user, err := h.userService.GetUser(parsedUserID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &Client{
		hub:    h.hub,
		conn:   conn,
		send:   make(chan []byte, 256),
		userID: userID,
		user:   user,
	}

	client.hub.register <- client

	go client.writePump()
	go client.readPump()
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()

			log.Printf("Client connected: %s (Gender: %s)", client.userID, client.user.Gender)

			// Start looking for partner immediately
			h.findChatPartner(client)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				log.Printf("Client disconnected: %s", client.userID)

				// Remove from waiting list
				if h.waitingClients[client.user.Gender] == client {
					delete(h.waitingClients, client.user.Gender)
				}

				// Handle session cleanup
				h.handleDisconnection(client)
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) findChatPartner(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Determine opposite gender
	oppositeGender := "female"
	if client.user.Gender == "female" {
		oppositeGender = "male"
	}

	log.Printf("Looking for %s partner for %s user %s", oppositeGender, client.user.Gender, client.userID)

	// Check if there's someone waiting with opposite gender
	if waitingClient, exists := h.waitingClients[oppositeGender]; exists {
		// Found a match!
		delete(h.waitingClients, oppositeGender)

		log.Printf("Match found! Connecting %s and %s", client.userID, waitingClient.userID)

		// Create session using chat service
		userID1, _ := uuid.Parse(client.userID)
		session, err := h.chatService.FindOrCreateSession(userID1, client.user.Gender)
		if err != nil {
			log.Printf("Error creating session: %v", err)
			h.sendWaitingMessage(client)
			return
		}

		// Update session with second user
		userID2, _ := uuid.Parse(waitingClient.userID)
		session, err = h.chatService.FindOrCreateSession(userID2, waitingClient.user.Gender)
		if err != nil {
			log.Printf("Error updating session: %v", err)
			h.sendWaitingMessage(client)
			return
		}

		// Create WebSocket session
		sessionID := session.ID.String()
		wsSession := &ChatSessionWS{
			ID:    sessionID,
			User1: waitingClient,
			User2: client,
		}

		h.sessions[sessionID] = wsSession
		client.sessionID = sessionID
		waitingClient.sessionID = sessionID

		// Notify both clients
		h.sendPartnerFound(client, sessionID)
		h.sendPartnerFound(waitingClient, sessionID)

	} else {
		// No match found, add to waiting list
		h.waitingClients[client.user.Gender] = client
		log.Printf("No %s partner available. User %s added to waiting list", oppositeGender, client.userID)
		h.sendWaitingMessage(client)
	}
}

func (h *Hub) sendWaitingMessage(client *Client) {
	waitingMsg := models.WebSocketMessage{
		Type: "waiting",
		Data: map[string]string{"message": "Looking for a chat partner..."},
	}

	msgBytes, _ := json.Marshal(waitingMsg)
	select {
	case client.send <- msgBytes:
	default:
		close(client.send)
		delete(h.clients, client)
	}
}

func (h *Hub) sendPartnerFound(client *Client, sessionID string) {
	partnerMsg := models.WebSocketMessage{
		Type: "partner_found",
		Data: map[string]string{
			"session_id": sessionID,
			"message":    "Partner found! You can start chatting now.",
		},
	}

	msgBytes, _ := json.Marshal(partnerMsg)
	select {
	case client.send <- msgBytes:
	default:
		close(client.send)
		delete(h.clients, client)
	}
}

func (h *Hub) handleDisconnection(client *Client) {
	// Find and notify partner if in active session
	for sessionID, session := range h.sessions {
		if session.User1 == client || session.User2 == client {
			// Notify the other user
			var partner *Client
			if session.User1 == client {
				partner = session.User2
			} else {
				partner = session.User1
			}

			if partner != nil {
				disconnectMsg := models.WebSocketMessage{
					Type: "partner_disconnected",
					Data: map[string]string{"message": "Your chat partner has disconnected"},
				}
				msgBytes, _ := json.Marshal(disconnectMsg)
				select {
				case partner.send <- msgBytes:
				default:
				}

				// Clear partner's session
				partner.sessionID = ""

				// Start looking for new partner for the remaining user
				go func() {
					time.Sleep(2 * time.Second) // Give some time for UI update
					h.findChatPartner(partner)
				}()
			}

			// End session in database
			if sessionUUID, err := uuid.Parse(sessionID); err == nil {
				h.chatService.EndSession(sessionUUID)
			}

			delete(h.sessions, sessionID)
			break
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var wsMsg models.WebSocketMessage
		if err := json.Unmarshal(message, &wsMsg); err != nil {
			log.Printf("JSON unmarshal error: %v", err)
			continue
		}

		// Handle different message types
		switch wsMsg.Type {
		case "chat_message":
			c.handleChatMessage(wsMsg)
		case "find_partner":
			c.hub.findChatPartner(c)
		case "end_session":
			c.handleEndSession()
		case "typing":
			c.handleTyping()
		case "stop_typing":
			c.handleStopTyping()
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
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

			c.conn.WriteMessage(websocket.TextMessage, message)

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) handleChatMessage(wsMsg models.WebSocketMessage) {
	if c.sessionID == "" {
		return
	}

	// Parse message data
	data, ok := wsMsg.Data.(map[string]interface{})
	if !ok {
		return
	}

	messageType, _ := data["type"].(string)
	content, _ := data["content"].(string)
	mediaPath, _ := data["media_path"].(string)

	// Save to database
	sessionUUID, _ := uuid.Parse(c.sessionID)
	userUUID, _ := uuid.Parse(c.userID)

	var mediaPathPtr *string
	if mediaPath != "" {
		mediaPathPtr = &mediaPath
	}

	savedMessage, err := c.hub.chatService.SaveMessage(sessionUUID, userUUID, messageType, content, mediaPathPtr)
	if err != nil {
		log.Printf("Error saving message: %v", err)
		return
	}

	// Forward to partner
	c.hub.mu.RLock()
	session := c.hub.sessions[c.sessionID]
	c.hub.mu.RUnlock()

	if session != nil {
		var partner *Client
		if session.User1 == c {
			partner = session.User2
		} else {
			partner = session.User1
		}

		if partner != nil {
			forwardMsg := models.WebSocketMessage{
				Type: "chat_message",
				Data: models.ChatMessage{
					ID:        savedMessage.ID.String(),
					SessionID: savedMessage.SessionID.String(),
					SenderID:  savedMessage.SenderID.String(),
					Type:      savedMessage.MessageType,
					Content:   savedMessage.Content,
					MediaPath: func() string {
						if savedMessage.MediaPath != nil {
							return *savedMessage.MediaPath
						}
						return ""
					}(),
					CreatedAt: savedMessage.CreatedAt,
				},
			}

			msgBytes, _ := json.Marshal(forwardMsg)
			select {
			case partner.send <- msgBytes:
			default:
			}
		}
	}
}

func (c *Client) handleEndSession() {
	if c.sessionID == "" {
		return
	}

	c.hub.mu.Lock()
	session := c.hub.sessions[c.sessionID]
	if session != nil {
		// Notify partner
		var partner *Client
		if session.User1 == c {
			partner = session.User2
		} else {
			partner = session.User1
		}

		if partner != nil {
			disconnectMsg := models.WebSocketMessage{
				Type: "partner_disconnected",
				Data: map[string]string{"message": "Your chat partner has ended the session"},
			}
			msgBytes, _ := json.Marshal(disconnectMsg)
			select {
			case partner.send <- msgBytes:
			default:
			}

			// Clear partner's session
			partner.sessionID = ""

			// Start looking for new partner
			go func() {
				time.Sleep(1 * time.Second)
				c.hub.findChatPartner(partner)
			}()
		}

		// End session in database
		if sessionUUID, err := uuid.Parse(c.sessionID); err == nil {
			c.hub.chatService.EndSession(sessionUUID)
		}

		delete(c.hub.sessions, c.sessionID)
	}
	c.hub.mu.Unlock()

	// Clear own session and start looking for new partner
	c.sessionID = ""
	c.hub.findChatPartner(c)
}

func (c *Client) handleTyping() {
	if c.sessionID == "" {
		return
	}

	c.hub.mu.RLock()
	session := c.hub.sessions[c.sessionID]
	c.hub.mu.RUnlock()

	if session != nil {
		var partner *Client
		if session.User1 == c {
			partner = session.User2
		} else {
			partner = session.User1
		}

		if partner != nil {
			typingMsg := models.WebSocketMessage{
				Type: "typing",
				Data: map[string]string{"message": "Partner is typing..."},
			}
			msgBytes, _ := json.Marshal(typingMsg)
			select {
			case partner.send <- msgBytes:
			default:
			}
		}
	}
}

func (c *Client) handleStopTyping() {
	if c.sessionID == "" {
		return
	}

	c.hub.mu.RLock()
	session := c.hub.sessions[c.sessionID]
	c.hub.mu.RUnlock()

	if session != nil {
		var partner *Client
		if session.User1 == c {
			partner = session.User2
		} else {
			partner = session.User1
		}

		if partner != nil {
			stopTypingMsg := models.WebSocketMessage{
				Type: "stop_typing",
				Data: map[string]string{"message": "Partner stopped typing"},
			}
			msgBytes, _ := json.Marshal(stopTypingMsg)
			select {
			case partner.send <- msgBytes:
			default:
			}
		}
	}
}
