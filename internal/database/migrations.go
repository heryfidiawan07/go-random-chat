package database

import (
	"database/sql"
	"log"
)

func RunMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`,

		`CREATE TABLE IF NOT EXISTS users (
            id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
            gender VARCHAR(10) NOT NULL CHECK (gender IN ('male', 'female')),
            ip_address INET NOT NULL,
            is_online BOOLEAN DEFAULT false,
            connected_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );`,

		`CREATE TABLE IF NOT EXISTS chat_sessions (
            id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
            user1_id UUID NOT NULL REFERENCES users(id),
            user2_id UUID REFERENCES users(id),
            status VARCHAR(20) DEFAULT 'waiting' CHECK (status IN ('waiting', 'active', 'ended')),
            started_at TIMESTAMP,
            ended_at TIMESTAMP,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );`,

		`CREATE TABLE IF NOT EXISTS messages (
            id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
            session_id UUID NOT NULL REFERENCES chat_sessions(id),
            sender_id UUID NOT NULL REFERENCES users(id),
            message_type VARCHAR(10) NOT NULL CHECK (message_type IN ('text', 'image', 'voice')),
            content TEXT,
            media_path VARCHAR(500),
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );`,

		`CREATE INDEX IF NOT EXISTS idx_users_online ON users(is_online);`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_status ON chat_sessions(status);`,
		`CREATE INDEX IF NOT EXISTS idx_messages_session ON messages(session_id);`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			log.Printf("Migration error: %v", err)
			return err
		}
	}

	log.Println("Migrations completed successfully")
	return nil
}
