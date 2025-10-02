package services

import (
	"database/sql"
	"time"

	"fidchat/internal/models"
	"fidchat/internal/utils"

	"github.com/google/uuid"
)

type UserService struct {
	db *sql.DB
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) CreateUser(gender, ipAddress string) (*models.User, error) {
	user := &models.User{
		ID:          uuid.New(),
		Gender:      gender,
		IPAddress:   ipAddress,
		IsOnline:    true,
		ConnectedAt: utils.TimePtr(time.Now()),
		CreatedAt:   time.Now(),
	}

	query := `INSERT INTO users (id, gender, ip_address, is_online, connected_at, created_at) 
              VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := s.db.Exec(query, user.ID, user.Gender, user.IPAddress,
		user.IsOnline, user.ConnectedAt, user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) UpdateUserStatus(userID uuid.UUID, isOnline bool) error {
	query := `UPDATE users SET is_online = $1, connected_at = $2 WHERE id = $3`
	var connectedAt *time.Time
	if isOnline {
		connectedAt = utils.TimePtr(time.Now())
	}

	_, err := s.db.Exec(query, isOnline, connectedAt, userID)
	return err
}

func (s *UserService) GetUser(userID uuid.UUID) (*models.User, error) {
	user := &models.User{}
	query := `SELECT id, gender, ip_address, is_online, connected_at, created_at 
              FROM users WHERE id = $1`

	err := s.db.QueryRow(query, userID).Scan(
		&user.ID, &user.Gender, &user.IPAddress,
		&user.IsOnline, &user.ConnectedAt, &user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}
