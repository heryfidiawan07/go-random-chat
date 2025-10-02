# Random Chat Website

Random chatting website similar to OmeTV where users can chat with strangers using text, voice messages, and images.

## Features

- Random matching with opposite gender
- Real-time chat using WebSocket
- Text messages (max 255 characters)
- Image sharing (max 5MB)
- Voice messages (max 30 seconds)
- Responsive UI with Tailwind CSS
- PostgreSQL database storage
- Private media storage
- IP address tracking
- Auto-migration system

## Tech Stack

- **Backend**: Go (Golang)
- **Frontend**: HTML, CSS (Tailwind), JavaScript
- **Database**: PostgreSQL
- **WebSocket**: Gorilla WebSocket
- **Configuration**: Environment variables (.env)

## Project Structure

random-chat/
├── cmd/main.go                 # Application entry point
├── internal/
│   ├── config/config.go        # Configuration management
│   ├── database/              # Database related code
│   ├── handlers/              # HTTP and WebSocket handlers
│   ├── models/                # Data models
│   ├── services/              # Business logic
│   └── utils/                 # Helper functions
├── web/                       # Frontend files
│   ├── static/               # CSS, JS files
│   └── templates/            # HTML templates
├── storage/media/            # Private media storage
└── .env                      # Environment configuration