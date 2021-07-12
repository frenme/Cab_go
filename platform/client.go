package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	base  string
	http  *http.Client
	tries int
	pause time.Duration
}

func NewClient(base string, timeout time.Duration) *Client {
	return &Client{
		base:  strings.TrimRight(base, "/"),
		http:  &http.Client{Timeout: timeout},
		tries: 3,
		pause: 100 * time.Millisecond,
	}
}

func (c *Client) Get(ctx context.Context, path string, out interface{}) error {
	return c.do(ctx, http.MethodGet, path, nil, out, c.tries)
}

func (c *Client) Post(ctx context.Context, path string, in, out interface{}) error {
	return c.do(ctx, http.MethodPost, path, in, out, 1)
}

func (c *Client) do(ctx context.Context, method, path string, in, out interface{}, tries int) error {
	var payload []byte
	if in != nil {
		buf, err := json.Marshal(in)
		if err != nil {
			return err
		}
		payload = buf
	}
	var last error
	for attempt := 0; attempt < tries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return Unavailable("upstream unavailable")
			case <-time.After(c.pause * time.Duration(attempt)):
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		if id := RequestID(ctx); id != "" {
			req.Header.Set("X-Request-ID", id)
		}
		resp, err := c.http.Do(req)
		if err != nil {
			last = Unavailable("upstream unavailable")
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if err != nil || resp.StatusCode >= http.StatusInternalServerError {
			last = Unavailable("upstream unavailable")
			continue
		}
		if resp.StatusCode >= http.StatusBadRequest {
			var failure struct {
				Error string `json:"error"`
			}
			if json.Unmarshal(body, &failure) != nil || failure.Error == "" {
				failure.Error = "upstream refused"
			}
			return &Error{Status: resp.StatusCode, Msg: failure.Error}
		}
		if out == nil {
			return nil
		}
		return json.Unmarshal(body, out)
	}
	return last
}

func Query(key, value string) string {
	return key + "=" + url.QueryEscape(value)
}
