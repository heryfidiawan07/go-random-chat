package services

import (
	"database/sql"
	"time"

	"fidchat/internal/models"

	"github.com/google/uuid"
)

type ChatService struct {
	db *sql.DB
}

func NewChatService(db *sql.DB) *ChatService {
	return &ChatService{db: db}
}

func (s *ChatService) FindOrCreateSession(userID uuid.UUID, userGender string) (*models.ChatSession, error) {
	// Try to find existing waiting session with opposite gender
	oppositeGender := "female"
	if userGender == "female" {
		oppositeGender = "male"
	}

	session := &models.ChatSession{}
	query := `SELECT cs.id, cs.user1_id, cs.user2_id, cs.status, cs.started_at, cs.ended_at, cs.created_at
              FROM chat_sessions cs
              JOIN users u ON cs.user1_id = u.id
              WHERE cs.status = 'waiting' AND u.gender = $1 AND cs.user1_id != $2
              ORDER BY cs.created_at ASC
              LIMIT 1`

	err := s.db.QueryRow(query, oppositeGender, userID).Scan(
		&session.ID, &session.User1ID, &session.User2ID,
		&session.Status, &session.StartedAt, &session.EndedAt, &session.CreatedAt,
	)

	if err == sql.ErrNoRows {
		// Create new waiting session
		return s.createWaitingSession(userID)
	} else if err != nil {
		return nil, err
	}

	// Update existing session
	return s.joinSession(session.ID, userID)
}

func (s *ChatService) createWaitingSession(userID uuid.UUID) (*models.ChatSession, error) {
	session := &models.ChatSession{
		ID:        uuid.New(),
		User1ID:   userID,
		Status:    "waiting",
		CreatedAt: time.Now(),
	}

	query := `INSERT INTO chat_sessions (id, user1_id, status, created_at) 
              VALUES ($1, $2, $3, $4)`

	_, err := s.db.Exec(query, session.ID, session.User1ID, session.Status, session.CreatedAt)
	if err != nil {
		return nil, err
	}

	return session, nil
}

func (s *ChatService) joinSession(sessionID, userID uuid.UUID) (*models.ChatSession, error) {
	now := time.Now()
	query := `UPDATE chat_sessions SET user2_id = $1, status = 'active', started_at = $2 
              WHERE id = $3`

	_, err := s.db.Exec(query, userID, now, sessionID)
	if err != nil {
		return nil, err
	}

	// Return updated session
	return s.GetSession(sessionID)
}

func (s *ChatService) GetSession(sessionID uuid.UUID) (*models.ChatSession, error) {
	session := &models.ChatSession{}
	query := `SELECT id, user1_id, user2_id, status, started_at, ended_at, created_at 
              FROM chat_sessions WHERE id = $1`

	err := s.db.QueryRow(query, sessionID).Scan(
		&session.ID, &session.User1ID, &session.User2ID,
		&session.Status, &session.StartedAt, &session.EndedAt, &session.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return session, nil
}

func (s *ChatService) EndSession(sessionID uuid.UUID) error {
	query := `UPDATE chat_sessions SET status = 'ended', ended_at = $1 WHERE id = $2`
	_, err := s.db.Exec(query, time.Now(), sessionID)
	return err
}

func (s *ChatService) SaveMessage(sessionID, senderID uuid.UUID, messageType, content string, mediaPath *string) (*models.Message, error) {
	message := &models.Message{
		ID:          uuid.New(),
		SessionID:   sessionID,
		SenderID:    senderID,
		MessageType: messageType,
		Content:     content,
		MediaPath:   mediaPath,
		CreatedAt:   time.Now(),
	}

	query := `INSERT INTO messages (id, session_id, sender_id, message_type, content, media_path, created_at) 
              VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := s.db.Exec(query, message.ID, message.SessionID, message.SenderID,
		message.MessageType, message.Content, message.MediaPath, message.CreatedAt)

	if err != nil {
		return nil, err
	}

	return message, nil
}
