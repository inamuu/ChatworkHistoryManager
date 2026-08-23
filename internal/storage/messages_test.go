package storage

import (
	"os"
	"testing"

	"github.com/inamuu/ChatworkHistoryManager/internal/chatwork"
)

func TestMergeRoomMessagesDeltaWritesSnapshot(t *testing.T) {
	t.Parallel()

	outDir := t.TempDir()
	roomID := 123
	incoming := []chatwork.Message{
		{
			MessageID:  "1",
			Account:    chatwork.Account{AccountID: 1, Name: "alice"},
			Body:       "hello",
			SendTime:   100,
			UpdateTime: 100,
		},
	}

	merged, delta, err := MergeRoomMessagesDelta(outDir, roomID, incoming)
	if err != nil {
		t.Fatalf("MergeRoomMessagesDelta() error = %v", err)
	}

	if len(merged) != 1 {
		t.Fatalf("merged len = %d, want 1", len(merged))
	}
	if len(delta.Added) != 1 {
		t.Fatalf("delta.Added len = %d, want 1", len(delta.Added))
	}

	entries, err := os.ReadDir(roomDir(outDir, roomID))
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	var snapshotCount int
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			continue
		}
		if len(name) > len("messages-.json") && name[:9] == "messages-" && name[len(name)-5:] == ".json" && name != "messages.json" {
			snapshotCount++
		}
	}

	if snapshotCount != 1 {
		t.Fatalf("snapshotCount = %d, want 1", snapshotCount)
	}
}

func TestMergeRoomMessagesDeltaLoadsTimestampedSnapshots(t *testing.T) {
	t.Parallel()

	outDir := t.TempDir()
	roomID := 456

	firstFetch := []chatwork.Message{
		{
			MessageID:  "1",
			Account:    chatwork.Account{AccountID: 1, Name: "alice"},
			Body:       "old message",
			SendTime:   100,
			UpdateTime: 100,
		},
		{
			MessageID:  "2",
			Account:    chatwork.Account{AccountID: 2, Name: "bob"},
			Body:       "still visible",
			SendTime:   200,
			UpdateTime: 200,
		},
	}

	if _, _, err := MergeRoomMessagesDelta(outDir, roomID, firstFetch); err != nil {
		t.Fatalf("first MergeRoomMessagesDelta() error = %v", err)
	}

	if err := os.Remove(roomMessagesJSONPath(outDir, roomID)); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	secondFetch := []chatwork.Message{
		{
			MessageID:  "2",
			Account:    chatwork.Account{AccountID: 2, Name: "bob"},
			Body:       "still visible",
			SendTime:   200,
			UpdateTime: 200,
		},
		{
			MessageID:  "3",
			Account:    chatwork.Account{AccountID: 3, Name: "carol"},
			Body:       "new message",
			SendTime:   300,
			UpdateTime: 300,
		},
	}

	merged, delta, err := MergeRoomMessagesDelta(outDir, roomID, secondFetch)
	if err != nil {
		t.Fatalf("second MergeRoomMessagesDelta() error = %v", err)
	}

	if len(merged) != 3 {
		t.Fatalf("merged len = %d, want 3", len(merged))
	}
	if merged[0].MessageID != "1" || merged[1].MessageID != "2" || merged[2].MessageID != "3" {
		t.Fatalf("merged ids = %v, want [1 2 3]", []string{merged[0].MessageID, merged[1].MessageID, merged[2].MessageID})
	}
	if len(delta.Added) != 1 || delta.Added[0].MessageID != "3" {
		t.Fatalf("delta.Added = %+v, want only message 3", delta.Added)
	}
}
