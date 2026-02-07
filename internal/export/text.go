package export

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/inamuu/ChatworkHistoryManager/internal/chatwork"
	"github.com/inamuu/ChatworkHistoryManager/internal/storage"
)

// WriteRoomText writes exported text.
//
// Behavior:
// - if messages.txt does not exist, write all messages (full export)
// - if messages.txt exists, append only delta (added/updated) to avoid overwriting
func WriteRoomText(outDir string, roomID int, merged []chatwork.Message, delta storage.MergeDelta) error {
	p := storage.RoomMessagesTextPath(outDir, roomID)

	if _, err := os.Stat(p); err != nil {
		if os.IsNotExist(err) {
			return writeRoomTextFull(p, merged)
		}
		return err
	}
	return appendRoomTextDelta(p, delta)
}

func writeRoomTextFull(path string, msgs []chatwork.Message) error {
	tmp := path + ".tmp"
	var sb strings.Builder
	writeMessages(&sb, msgs, "")
	if err := os.WriteFile(tmp, []byte(sb.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func appendRoomTextDelta(path string, delta storage.MergeDelta) error {
	updates := make([]chatwork.Message, 0, len(delta.Added)+len(delta.Updated))
	updates = append(updates, delta.Added...)
	updates = append(updates, delta.Updated...)

	// Ensure stable order for appended chunks.
	sort.Slice(updates, func(i, j int) bool {
		if updates[i].SendTime != updates[j].SendTime {
			return updates[i].SendTime < updates[j].SendTime
		}
		ai, aok := chatwork.ParseMessageID(updates[i].MessageID)
		bi, bok := chatwork.ParseMessageID(updates[j].MessageID)
		if aok && bok {
			return ai < bi
		}
		return updates[i].MessageID < updates[j].MessageID
	})

	// Nothing new; keep file intact.
	if len(updates) == 0 {
		return nil
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	var sb strings.Builder
	sb.WriteString("\n")
	sb.WriteString("==== cwbackup append @ ")
	sb.WriteString(time.Now().Format(time.RFC3339))
	sb.WriteString(" ====\n\n")

	// Mark updated messages to avoid confusion (we don't rewrite old entries).
	updatedIDs := map[string]struct{}{}
	for _, m := range delta.Updated {
		updatedIDs[m.MessageID] = struct{}{}
	}

	for _, m := range updates {
		prefix := ""
		if _, ok := updatedIDs[m.MessageID]; ok {
			prefix = "[UPDATED] "
		}
		writeMessages(&sb, []chatwork.Message{m}, prefix)
	}

	_, err = f.WriteString(sb.String())
	return err
}

func writeMessages(sb *strings.Builder, msgs []chatwork.Message, prefix string) {
	for _, m := range msgs {
		t := time.Unix(m.SendTime, 0).Local().Format(time.RFC3339)
		author := m.Account.Name
		if author == "" {
			author = fmt.Sprintf("account:%d", m.Account.AccountID)
		}
		fmt.Fprintf(sb, "%s[%s] %s (%s)\n", prefix, t, author, m.MessageID)
		sb.WriteString(m.Body)
		if !strings.HasSuffix(m.Body, "\n") {
			sb.WriteByte('\n')
		}
		sb.WriteByte('\n')
	}
}
