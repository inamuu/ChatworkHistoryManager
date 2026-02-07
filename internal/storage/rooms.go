package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/inamuu/ChatworkHistoryManager/internal/chatwork"
)

func WriteRooms(outDir string, rooms []chatwork.Room) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	p := roomsJSONPath(outDir)
	tmp := p + ".tmp"

	b, err := json.MarshalIndent(rooms, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')

	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func ReadRooms(outDir string) ([]chatwork.Room, error) {
	p := roomsJSONPath(outDir)
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("read rooms: %w (path=%s)", err, filepath.Clean(p))
	}
	var rooms []chatwork.Room
	if err := json.Unmarshal(b, &rooms); err != nil {
		return nil, fmt.Errorf("decode rooms: %w", err)
	}
	return rooms, nil
}
