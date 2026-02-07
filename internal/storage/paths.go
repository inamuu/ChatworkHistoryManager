package storage

import (
	"fmt"
	"path/filepath"
)

func roomsJSONPath(outDir string) string {
	return filepath.Join(outDir, "rooms.json")
}

func roomDir(outDir string, roomID int) string {
	return filepath.Join(outDir, "rooms", fmt.Sprintf("%d", roomID))
}

func roomMessagesJSONPath(outDir string, roomID int) string {
	return filepath.Join(roomDir(outDir, roomID), "messages.json")
}

func roomMessagesTextPath(outDir string, roomID int) string {
	return filepath.Join(roomDir(outDir, roomID), "messages.txt")
}

func roomIndexHTMLPath(outDir string, roomID int) string {
	return filepath.Join(roomDir(outDir, roomID), "index.html")
}

// RoomMessagesTextPath returns the canonical path for exported text.
func RoomMessagesTextPath(outDir string, roomID int) string {
	return roomMessagesTextPath(outDir, roomID)
}

// RoomIndexHTMLPath returns the canonical path for exported HTML.
func RoomIndexHTMLPath(outDir string, roomID int) string {
	return roomIndexHTMLPath(outDir, roomID)
}
