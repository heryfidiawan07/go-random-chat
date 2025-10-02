package handlers

import (
	"encoding/json"
	"net/http"

	"fidchat/internal/services"
	"fidchat/internal/utils"
)

type ChatHandler struct {
	mediaService *services.MediaService
	chatService  *services.ChatService
}

func NewChatHandler(mediaService *services.MediaService, chatService *services.ChatService) *ChatHandler {
	return &ChatHandler{
		mediaService: mediaService,
		chatService:  chatService,
	}
}

func (h *ChatHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(5 << 20); err != nil { // 5MB
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "No file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file type
	if !utils.IsValidImageType(header.Header.Get("Content-Type")) {
		http.Error(w, "Invalid image type", http.StatusBadRequest)
		return
	}

	// Save image
	filename, err := h.mediaService.SaveImage(file, header)
	if err != nil {
		http.Error(w, "Failed to save image", http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"filename": filename,
		"message":  "Image uploaded successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *ChatHandler) UploadVoice(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("voice")
	if err != nil {
		http.Error(w, "No file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file type
	if !utils.IsValidAudioType(header.Header.Get("Content-Type")) {
		http.Error(w, "Invalid audio type", http.StatusBadRequest)
		return
	}

	// Save voice file
	filename, err := h.mediaService.SaveVoice(file, header)
	if err != nil {
		http.Error(w, "Failed to save voice", http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"filename": filename,
		"message":  "Voice uploaded successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *ChatHandler) ServeMedia(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("file")
	mediaType := r.URL.Query().Get("type")

	if filename == "" || mediaType == "" {
		http.Error(w, "Missing file or type parameter", http.StatusBadRequest)
		return
	}

	// Construct file path
	var filePath string
	switch mediaType {
	case "image":
		filePath = "storage/media/images/" + filename
	case "voice":
		filePath = "storage/media/voice/" + filename
	default:
		http.Error(w, "Invalid media type", http.StatusBadRequest)
		return
	}

	http.ServeFile(w, r, filePath)
}
