package chatwork

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	defaultBaseURL       = "https://api.chatwork.com/v2"
	maxResponseBodyBytes = 32 << 20
)

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		baseURL: defaultBaseURL,
		token:   token,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) ListRooms(ctx context.Context) ([]Room, error) {
	var out []Room
	if _, err := c.getJSON(ctx, "/rooms", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

type MessageListResult struct {
	Messages          []Message
	Limited           bool
	LimitationSummary string
}

func (c *Client) ListMessages(ctx context.Context, roomID int, force bool) (MessageListResult, error) {
	q := url.Values{}
	if force {
		q.Set("force", "1")
	} else {
		q.Set("force", "0")
	}
	var out []Message
	header, err := c.getJSON(ctx, fmt.Sprintf("/rooms/%d/messages", roomID), q, &out)
	if err != nil {
		return MessageListResult{}, err
	}
	return MessageListResult{
		Messages:          out,
		Limited:           header.Get("Chatwork-Message-Limitation") == "true",
		LimitationSummary: header.Get("Chatwork-Message-Limitation-Summary"),
	}, nil
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, out any) (http.Header, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, err
	}
	u.Path = u.Path + path
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-ChatWorkToken", c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes+1))
	if err != nil {
		return resp.Header, fmt.Errorf("chatwork api: read response: %w", err)
	}
	if len(body) > maxResponseBodyBytes {
		return resp.Header, fmt.Errorf("chatwork api: response exceeds %d bytes", maxResponseBodyBytes)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Chatwork API error payload is not guaranteed; keep it simple.
		return resp.Header, fmt.Errorf("chatwork api: %s: %s", resp.Status, string(body))
	}
	if out == nil || resp.StatusCode == http.StatusNoContent {
		return resp.Header, nil
	}
	if len(body) == 0 {
		return resp.Header, errors.New("chatwork api: empty response body")
	}
	if err := json.Unmarshal(body, out); err != nil {
		return resp.Header, fmt.Errorf("chatwork api: decode json: %w", err)
	}
	return resp.Header, nil
}

func ParseMessageID(s string) (int64, bool) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}
