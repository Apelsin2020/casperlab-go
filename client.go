// Package casperlab provides a synchronous client for the CasperLab portal API.
package casperlab

import (
	"bytes"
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

const Version = "1.0.0"

type Client struct {
	token string
	http  *http.Client
}

func New(token string) (*Client, error) {
	if token == "" {
		return nil, errors.New("missing CasperLab API token")
	}
	for _, r := range token {
		if r < 33 || r > 126 {
			return nil, errors.New("invalid CasperLab API token")
		}
	}
	return &Client{token: token, http: &http.Client{
		Timeout:       30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

// APIError preserves the HTTP status and Retry-After header without logging response bodies.
type APIError struct {
	Status     int
	RetryAfter string
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("CasperLab API: HTTP %d %s", e.Status, http.StatusText(e.Status))
	switch e.Status {
	case 401:
		return msg + " (check your token)"
	case 403:
		return msg + " (check token permissions)"
	case 429:
		if e.RetryAfter != "" {
			return msg + fmt.Sprintf(" (Retry-After: %q)", e.RetryAfter)
		}
	}
	return msg
}

var ErrResponse = errors.New("unexpected CasperLab API response")

func request[T any](ctx context.Context, c *Client, method, path string, params url.Values) (T, error) {
	return send[T](ctx, c, method, path, params, nil)
}

func send[T any](ctx context.Context, c *Client, method, path string, params url.Values, payload any) (T, error) {
	var zero T
	var body io.Reader
	contentType := "application/json"
	if up, ok := payload.(uploadBody); ok {
		body = bytes.NewReader(up.raw)
		contentType = up.contentType
	} else if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return zero, err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://lk.casperlab.ru/api/"+path, body)
	if err != nil {
		return zero, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", contentType)
	}
	req.URL.RawQuery = params.Encode()
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "casperlab-go/"+Version)
	resp, err := c.http.Do(req)
	if err != nil {
		return zero, errors.New("CasperLab request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return zero, &APIError{resp.StatusCode, resp.Header.Get("Retry-After")}
	}
	const limit = 32 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return zero, err
	}
	var result *T
	if len(data) > limit || json.Unmarshal(data, &result) != nil || result == nil {
		return zero, ErrResponse
	}
	return *result, nil
}

type page[T any] struct {
	Current int `json:"current_page"`
	Last    int `json:"last_page"`
	Data    []T `json:"data"`
}

type Filter struct{ Status, Search string }

func pages[T any](ctx context.Context, c *Client, path string, f Filter) ([]T, error) {
	q := url.Values{}
	if f.Search != "" {
		q.Set("search", f.Search)
	}
	if f.Status != "" {
		q.Set("status", f.Status)
	}
	rows := []T{}
	for i := 1; ; i++ {
		q.Set("page", strconv.Itoa(i))
		p, err := request[page[T]](ctx, c, "GET", path, q)
		if err != nil {
			return nil, err
		}
		if p.Current != i || p.Last < 1 || p.Data == nil || (len(p.Data) == 0 && i < p.Last) {
			return nil, ErrResponse
		}
		rows = append(rows, p.Data...)
		if i >= p.Last {
			return rows, nil
		}
	}
}

func byID[T any](ctx context.Context, c *Client, method, group string, id int64, suffix string) (T, error) {
	if id <= 0 {
		var zero T
		return zero, errors.New("expected a positive ID")
	}
	return request[T](ctx, c, method, group+"/"+strconv.FormatInt(id, 10)+suffix, nil)
}
