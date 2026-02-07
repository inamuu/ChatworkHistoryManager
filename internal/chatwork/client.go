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

const defaultBaseURL = "https://api.chatwork.com/v2"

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
	if err := c.getJSON(ctx, "/rooms", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) ListMessages(ctx context.Context, roomID int, force bool) ([]Message, error) {
	q := url.Values{}
	if force {
		q.Set("force", "1")
	} else {
		q.Set("force", "0")
	}
	var out []Message
	if err := c.getJSON(ctx, fmt.Sprintf("/rooms/%d/messages", roomID), q, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return err
	}
	u.Path = u.Path + path
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-ChatWorkToken", c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Chatwork API error payload is not guaranteed; keep it simple.
		return fmt.Errorf("chatwork api: %s: %s", resp.Status, string(body))
	}
	if out == nil {
		return nil
	}
	if len(body) == 0 {
		return errors.New("chatwork api: empty response body")
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("chatwork api: decode json: %w", err)
	}
	return nil
}

func ParseMessageID(s string) (int64, bool) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}
