package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/inamuu/ChatworkHistoryManager/internal/chatwork"
)

type MergeDelta struct {
	Added   []chatwork.Message
	Updated []chatwork.Message
}

func MergeRoomMessages(outDir string, roomID int, incoming []chatwork.Message) ([]chatwork.Message, error) {
	merged, _, err := MergeRoomMessagesDelta(outDir, roomID, incoming)
	return merged, err
}

func MergeRoomMessagesDelta(outDir string, roomID int, incoming []chatwork.Message) ([]chatwork.Message, MergeDelta, error) {
	if err := os.MkdirAll(roomDir(outDir, roomID), 0o755); err != nil {
		return nil, MergeDelta{}, err
	}

	// Load existing canonical messages.json (if present), merge by message_id, then rewrite.
	existing, err := readRoomMessages(outDir, roomID)
	if err != nil {
		return nil, MergeDelta{}, err
	}

	byID := make(map[string]chatwork.Message, len(existing)+len(incoming))
	for _, m := range existing {
		byID[m.MessageID] = m
	}

	var delta MergeDelta
	for _, m := range incoming {
		prev, ok := byID[m.MessageID]
		if !ok {
			byID[m.MessageID] = m
			delta.Added = append(delta.Added, m)
			continue
		}
		// Prefer the newer update_time; if update_time is equal, prefer the longer body as a cheap heuristic.
		if m.UpdateTime > prev.UpdateTime {
			byID[m.MessageID] = m
			delta.Updated = append(delta.Updated, m)
			continue
		}
		if m.UpdateTime == prev.UpdateTime && len(m.Body) > len(prev.Body) {
			byID[m.MessageID] = m
			delta.Updated = append(delta.Updated, m)
			continue
		}
	}

	merged := make([]chatwork.Message, 0, len(byID))
	for _, m := range byID {
		merged = append(merged, m)
	}

	sort.Slice(merged, func(i, j int) bool {
		if merged[i].SendTime != merged[j].SendTime {
			return merged[i].SendTime < merged[j].SendTime
		}
		// message_id is usually numeric; fall back to string compare.
		ai, aok := chatwork.ParseMessageID(merged[i].MessageID)
		bi, bok := chatwork.ParseMessageID(merged[j].MessageID)
		if aok && bok {
			return ai < bi
		}
		return merged[i].MessageID < merged[j].MessageID
	})

	if err := writeRoomMessages(outDir, roomID, merged); err != nil {
		return nil, MergeDelta{}, err
	}
	return merged, delta, nil
}

func readRoomMessages(outDir string, roomID int) ([]chatwork.Message, error) {
	p := roomMessagesJSONPath(outDir, roomID)
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read messages: %w (path=%s)", err, p)
	}
	var msgs []chatwork.Message
	if err := json.Unmarshal(b, &msgs); err != nil {
		return nil, fmt.Errorf("decode messages: %w", err)
	}
	return msgs, nil
}

func writeRoomMessages(outDir string, roomID int, msgs []chatwork.Message) error {
	p := roomMessagesJSONPath(outDir, roomID)
	tmp := p + ".tmp"
	b, err := json.MarshalIndent(msgs, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
