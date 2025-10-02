package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Gender      string     `json:"gender" db:"gender"`
	IPAddress   string     `json:"ip_address" db:"ip_address"`
	IsOnline    bool       `json:"is_online" db:"is_online"`
	ConnectedAt *time.Time `json:"connected_at" db:"connected_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

type ChatSession struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	User1ID   uuid.UUID  `json:"user1_id" db:"user1_id"`
	User2ID   *uuid.UUID `json:"user2_id" db:"user2_id"`
	Status    string     `json:"status" db:"status"` // waiting, active, ended
	StartedAt *time.Time `json:"started_at" db:"started_at"`
	EndedAt   *time.Time `json:"ended_at" db:"ended_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

type Message struct {
	ID          uuid.UUID `json:"id" db:"id"`
	SessionID   uuid.UUID `json:"session_id" db:"session_id"`
	SenderID    uuid.UUID `json:"sender_id" db:"sender_id"`
	MessageType string    `json:"message_type" db:"message_type"` // text, image, voice
	Content     string    `json:"content" db:"content"`
	MediaPath   *string   `json:"media_path" db:"media_path"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type WebSocketMessage struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	SessionID string      `json:"session_id,omitempty"`
	UserID    string      `json:"user_id,omitempty"`
}

type ChatMessage struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	SenderID  string    `json:"sender_id"`
	Type      string    `json:"type"`
	Content   string    `json:"content"`
	MediaPath string    `json:"media_path,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
