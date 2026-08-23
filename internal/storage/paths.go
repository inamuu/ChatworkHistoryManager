package storage

import (
	"fmt"
	"path/filepath"
	"time"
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

func roomMessagesSnapshotPath(outDir string, roomID int, fetchedAt time.Time) string {
	ts := fetchedAt.UTC().Format("20060102T150405.000000000Z")
	return filepath.Join(roomDir(outDir, roomID), fmt.Sprintf("messages-%s.json", ts))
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
