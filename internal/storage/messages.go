package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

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

	// Load existing canonical messages.json and any timestamped snapshots, then merge by message_id.
	existing, err := readRoomMessages(outDir, roomID)
	if err != nil {
		return nil, MergeDelta{}, err
	}

	merged, delta := mergeMessages(existing, incoming)

	if len(incoming) > 0 {
		if err := writeRoomMessagesSnapshot(outDir, roomID, time.Now(), incoming); err != nil {
			return nil, MergeDelta{}, err
		}
	}

	if err := writeRoomMessages(outDir, roomID, merged); err != nil {
		return nil, MergeDelta{}, err
	}
	return merged, delta, nil
}

func readRoomMessages(outDir string, roomID int) ([]chatwork.Message, error) {
	var sets [][]chatwork.Message

	canonical, err := readMessagesFile(roomMessagesJSONPath(outDir, roomID))
	if err != nil {
		return nil, err
	}
	if len(canonical) > 0 {
		sets = append(sets, canonical)
	}

	snapshotPaths, err := listRoomMessageSnapshotPaths(outDir, roomID)
	if err != nil {
		return nil, err
	}
	for _, p := range snapshotPaths {
		msgs, err := readMessagesFile(p)
		if err != nil {
			return nil, err
		}
		if len(msgs) > 0 {
			sets = append(sets, msgs)
		}
	}

	if len(sets) == 0 {
		return nil, nil
	}
	return mergeMessageSets(sets...), nil
}

func readMessagesFile(path string) ([]chatwork.Message, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read messages: %w (path=%s)", err, path)
	}
	var msgs []chatwork.Message
	if err := json.Unmarshal(b, &msgs); err != nil {
		return nil, fmt.Errorf("decode messages: %w (path=%s)", err, path)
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

func writeRoomMessagesSnapshot(outDir string, roomID int, fetchedAt time.Time, msgs []chatwork.Message) error {
	p := roomMessagesSnapshotPath(outDir, roomID, fetchedAt)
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

func listRoomMessageSnapshotPaths(outDir string, roomID int) ([]string, error) {
	entries, err := os.ReadDir(roomDir(outDir, roomID))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read room directory: %w", err)
	}

	var paths []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "messages-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		paths = append(paths, filepath.Join(roomDir(outDir, roomID), name))
	}
	sort.Strings(paths)
	return paths, nil
}

func mergeMessages(existing []chatwork.Message, incoming []chatwork.Message) ([]chatwork.Message, MergeDelta) {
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
		if shouldReplaceMessage(prev, m) {
			byID[m.MessageID] = m
			delta.Updated = append(delta.Updated, m)
		}
	}

	return flattenMessages(byID), delta
}

func mergeMessageSets(messageSets ...[]chatwork.Message) []chatwork.Message {
	byID := make(map[string]chatwork.Message)
	for _, messages := range messageSets {
		for _, m := range messages {
			prev, ok := byID[m.MessageID]
			if !ok || shouldReplaceMessage(prev, m) {
				byID[m.MessageID] = m
			}
		}
	}
	return flattenMessages(byID)
}

func shouldReplaceMessage(prev chatwork.Message, next chatwork.Message) bool {
	// Prefer the newer update_time; if update_time is equal, prefer the longer body as a cheap heuristic.
	if next.UpdateTime > prev.UpdateTime {
		return true
	}
	return next.UpdateTime == prev.UpdateTime && len(next.Body) > len(prev.Body)
}

func flattenMessages(byID map[string]chatwork.Message) []chatwork.Message {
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
	return merged
}
