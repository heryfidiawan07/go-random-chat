package services

import (
	"fmt"
	"mime/multipart"
	"path/filepath"

	"fidchat/internal/utils"
)

type MediaService struct {
	storagePath string
}

func NewMediaService(storagePath string) *MediaService {
	return &MediaService{storagePath: storagePath}
}

func (s *MediaService) SaveImage(file multipart.File, header *multipart.FileHeader) (string, error) {
	// Validate file size (5MB)
	if header.Size > 5*1024*1024 {
		return "", fmt.Errorf("file size exceeds 5MB limit")
	}

	// Create images subdirectory
	imagePath := filepath.Join(s.storagePath, "images")
	return utils.SaveUploadedFile(file, header, imagePath)
}

func (s *MediaService) SaveVoice(file multipart.File, header *multipart.FileHeader) (string, error) {
	// Create voice subdirectory
	voicePath := filepath.Join(s.storagePath, "voice")
	return utils.SaveUploadedFile(file, header, voicePath)
}
