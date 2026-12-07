package validator

import (
	"path/filepath"
	"strings"
)

var sceneExts = map[string]map[string]bool{
	"avatar": {
		".jpg": true, ".jpeg": true, ".png": true, ".webp": true,
	},
	"grave-image": {
		".jpg": true, ".jpeg": true, ".png": true, ".webp": true,
	},
	"grave-voice": {
		".mp3": true, ".m4a": true, ".aac": true, ".wav": true,
	},
	"grave-media": {
		".jpg": true, ".jpeg": true, ".png": true, ".webp": true,
		".mp3": true, ".m4a": true, ".aac": true, ".wav": true,
	},
}

var sceneMimes = map[string]map[string]bool{
	"avatar": {
		"image/jpeg": true, "image/jpg": true, "image/png": true, "image/webp": true, "application/octet-stream": true,
	},
	"grave-image": {
		"image/jpeg": true, "image/jpg": true, "image/png": true, "image/webp": true, "application/octet-stream": true,
	},
	"grave-voice": {
		"audio/mpeg": true, "audio/mp3": true, "audio/mp4": true, "audio/m4a": true, "audio/x-m4a": true,
		"audio/aac": true, "audio/x-aac": true, "audio/wav": true, "audio/wave": true, "audio/x-wav": true,
		"application/octet-stream": true,
	},
	"grave-media": {
		"image/jpeg": true, "image/jpg": true, "image/png": true, "image/webp": true,
		"audio/mpeg": true, "audio/mp3": true, "audio/mp4": true, "audio/m4a": true, "audio/x-m4a": true,
		"audio/aac": true, "audio/x-aac": true, "audio/wav": true, "audio/wave": true, "audio/x-wav": true,
		"application/octet-stream": true,
	},
}

func ValidateUpload(scene string, filename string) (string, bool) {
	allowed, ok := sceneExts[scene]
	if !ok {
		return "", false
	}

	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" || !allowed[ext] {
		return "", false
	}

	return ext, true
}

func ValidateMime(scene string, contentType string) bool {
	if contentType == "" {
		return true
	}
	allowed, ok := sceneMimes[scene]
	if !ok {
		return false
	}
	contentType = strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	return allowed[contentType]
}

func CleanFilename(name string) string {
	base := filepath.Base(name)
	base = strings.ReplaceAll(base, " ", "_")
	base = strings.ReplaceAll(base, "\\", "_")
	base = strings.ReplaceAll(base, "/", "_")
	return base
}
