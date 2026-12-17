package casperlab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func mock(t *testing.T, reply func(*http.Request) (int, string)) *Client {
	t.Helper()
	c, err := New("test-token")
	if err != nil {
		t.Fatal(err)
	}
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		auth := "Bearer test-token"
		if r.URL.Query().Has("signature") {
			auth = ""
		}
		if r.URL.Host != "lk.casperlab.ru" || r.URL.Scheme != "https" || r.Header.Get("Authorization") != auth || r.Header.Get("Accept") != "application/json" {
			t.Fatal("unexpected request")
		}
		status, body := reply(r)
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{"Retry-After": {"10"}, "Location": {"https://example.org/"}}}, nil
	})
	return c
}

func TestPages(t *testing.T) {
	calls := 0
	c := mock(t, func(r *http.Request) (int, string) {
		calls++
		if r.Method != "GET" || r.URL.Path != "/api/services" || r.URL.Query().Get("search") != "тест & +" || r.URL.Query().Get("page") != fmt.Sprint(calls) {
			t.Fatal("invalid page request")
		}
		return 200, fmt.Sprintf(`{"current_page":%d,"last_page":2,"next_page_url":"https://example.org","data":[{"id":%d,"access_details":"secret"}]}`, calls, calls)
	})
	rows, err := c.Services(context.Background(), Filter{Search: "тест & +"})
	if err != nil || len(rows) != 2 || rows[1].ID != 2 {
		t.Fatal(rows, err)
	}
	raw, _ := json.Marshal(rows)
	if strings.Contains(string(raw), "secret") {
		t.Fatal("unexpected credential in output")
	}
}

func TestPower(t *testing.T) {
	calls := 0
	action := ""
	c := mock(t, func(r *http.Request) (int, string) {
		calls++
		if r.Method != "POST" || r.URL.Path != "/api/vms/42/"+action {
			t.Fatal("invalid power request")
		}
		return 200, `{"message":"ok"}`
	})
	for name, fn := range map[string]func(context.Context, int64) (PowerResult, error){"start": c.Start, "stop": c.Stop, "restart": c.Restart} {
		action = name
		result, err := fn(context.Background(), 42)
		if err != nil || result.Message != "ok" {
			t.Fatal(result, err)
		}
	}
	if _, err := c.Stop(context.Background(), -1); err == nil || calls != 3 {
		t.Fatal("invalid id reached API")
	}
}

func TestHTTPFailures(t *testing.T) {
	for _, code := range []int{302, 401, 403, 422, 429, 503} {
		calls := 0
		c := mock(t, func(*http.Request) (int, string) { calls++; return code, "test-token" })
		_, err := c.Restart(context.Background(), 1)
		var e *APIError
		if !errors.As(err, &e) || e.Status != code || e.RetryAfter != "10" || calls != 1 || strings.Contains(err.Error(), "test-token") {
			t.Fatal(err)
		}
	}
}

func TestMalformed(t *testing.T) {
	for _, body := range []string{"null", "html", "{}", `{"current_page":2,"last_page":2,"data":[]}`} {
		c := mock(t, func(*http.Request) (int, string) { return 200, body })
		if _, err := c.VMs(context.Background()); !errors.Is(err, ErrResponse) {
			t.Fatal(body, err)
		}
	}
}

func TestAccount(t *testing.T) {
	c := mock(t, func(r *http.Request) (int, string) {
		if r.URL.Path != "/api/auth/user" {
			t.Fatal("invalid account path")
		}
		return 200, `{"userData":{"id":42,"balance":"100.10"}}`
	})
	a, err := c.Account(context.Background())
	if err != nil || a.Balance != "100.10" {
		t.Fatal(a, err)
	}
}

func TestToken(t *testing.T) {
	for _, s := range []string{"", "a b", "a\nb"} {
		if _, err := New(s); err == nil {
			t.Fatal("accepted invalid token")
		}
	}
}
