package chatwork

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestListRoomsDecodesCurrentFieldTypes(t *testing.T) {
	t.Parallel()

	client := NewClient("token")
	client.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`[{"room_id":123,"name":"room","type":"group","role":"admin","sticky":true,"unread_num":10,"mention_num":1,"mytask_num":2,"message_num":3,"file_num":4,"task_num":5,"icon_path":"https://example.com/icon.png","last_update_time":1720000000}]`)),
		}, nil
	})}

	rooms, err := client.ListRooms(context.Background())
	if err != nil {
		t.Fatalf("ListRooms() error = %v", err)
	}
	if len(rooms) != 1 {
		t.Fatalf("rooms len = %d, want 1", len(rooms))
	}
	if !rooms[0].Sticky {
		t.Fatal("Sticky = false, want true")
	}
	if rooms[0].LastTime != 1720000000 {
		t.Fatalf("LastTime = %d, want 1720000000", rooms[0].LastTime)
	}
}

func TestListMessagesNoContent(t *testing.T) {
	t.Parallel()

	client := NewClient("token")
	client.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.URL.Query().Get("force"); got != "0" {
			t.Errorf("force = %q, want 0", got)
		}
		return &http.Response{
			StatusCode: http.StatusNoContent,
			Status:     "204 No Content",
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("")),
		}, nil
	})}

	result, err := client.ListMessages(context.Background(), 123, false)
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(result.Messages) != 0 {
		t.Fatalf("messages len = %d, want 0", len(result.Messages))
	}
}

func TestListMessagesReturnsLimitation(t *testing.T) {
	t.Parallel()

	client := NewClient("token")
	client.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.Header.Get("X-ChatWorkToken"); got != "token" {
			t.Errorf("X-ChatWorkToken = %q, want token", got)
		}
		if got := r.URL.Query().Get("force"); got != "1" {
			t.Errorf("force = %q, want 1", got)
		}
		header := make(http.Header)
		header.Set("Chatwork-Message-Limitation", "true")
		header.Set("Chatwork-Message-Limitation-Summary", "plan limit")
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     header,
			Body:       io.NopCloser(strings.NewReader(`[{"message_id":"1","body":"hello"}]`)),
		}, nil
	})}

	result, err := client.ListMessages(context.Background(), 123, true)
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	if len(result.Messages) != 1 {
		t.Fatalf("messages len = %d, want 1", len(result.Messages))
	}
	if !result.Limited {
		t.Fatal("Limited = false, want true")
	}
	if result.LimitationSummary != "plan limit" {
		t.Fatalf("LimitationSummary = %q, want plan limit", result.LimitationSummary)
	}
}
