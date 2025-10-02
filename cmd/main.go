package main

import (
	"log"
	"net/http"
	"os"

	"fidchat/internal/config"
	"fidchat/internal/database"
	"fidchat/internal/handlers"
	"fidchat/internal/services"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Connect to database
	db, err := database.Connect(&cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Create storage directory
	if err := os.MkdirAll(cfg.Storage.MediaPath, 0755); err != nil {
		log.Fatal("Failed to create storage directory:", err)
	}

	// Initialize services
	userService := services.NewUserService(db)
	chatService := services.NewChatService(db)
	mediaService := services.NewMediaService(cfg.Storage.MediaPath)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userService)
	chatHandler := handlers.NewChatHandler(mediaService, chatService)
	wsHandler := handlers.NewWebSocketHandler(&cfg.WebSocket, userService, chatService)

	// Setup routes
	r := mux.NewRouter()

	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("web/static/"))))

	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/join", authHandler.Join).Methods("POST")
	api.HandleFunc("/upload/image", chatHandler.UploadImage).Methods("POST")
	api.HandleFunc("/upload/voice", chatHandler.UploadVoice).Methods("POST")
	api.HandleFunc("/media", chatHandler.ServeMedia).Methods("GET")

	// WebSocket route
	r.HandleFunc("/ws", wsHandler.HandleWebSocket)

	// Pages
	r.HandleFunc("/", serveIndex).Methods("GET")
	r.HandleFunc("/chat", serveChat).Methods("GET")

	log.Printf("Server starting on %s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Server.Port, r))
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/templates/index.html")
}

func serveChat(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/templates/chat.html")
}
