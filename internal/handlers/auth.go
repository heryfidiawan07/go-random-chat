package handlers

import (
	"encoding/json"
	"net/http"

	"fidchat/internal/services"
	"fidchat/internal/utils"
)

type AuthHandler struct {
	userService *services.UserService
}

func NewAuthHandler(userService *services.UserService) *AuthHandler {
	return &AuthHandler{userService: userService}
}

type JoinRequest struct {
	Gender string `json:"gender"`
}

type JoinResponse struct {
	UserID  string `json:"user_id"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (h *AuthHandler) Join(w http.ResponseWriter, r *http.Request) {
	var req JoinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate gender
	if req.Gender != "male" && req.Gender != "female" {
		http.Error(w, "Gender must be 'male' or 'female'", http.StatusBadRequest)
		return
	}

	// Get client IP
	clientIP := utils.GetClientIP(r)

	// Create user
	user, err := h.userService.CreateUser(req.Gender, clientIP)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	response := JoinResponse{
		UserID:  user.ID.String(),
		Success: true,
		Message: "User created successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
