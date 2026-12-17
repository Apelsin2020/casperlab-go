package casperlab

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestWrites(t *testing.T) {
	ctx := context.Background()
	var calls []string
	var body map[string]any
	c := mock(t, func(r *http.Request) (int, string) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		body = nil
		if r.Body != nil {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
		}
		return 200, `{"message":"ok","records":[],"id":2,"cancellable":true}`
	})
	if _, err := c.CancelService(ctx, 2, 3); err == nil {
		t.Fatal("confirmation")
	}
	if _, err := c.DeleteVM(ctx, 3, 2); err == nil {
		t.Fatal("confirmation")
	}
	if _, err := c.SetAutoRenew(ctx, 2, false); err != nil || body["auto_renew"] != false {
		t.Fatal(err, body)
	}
	c.CancelPreview(ctx, 2)
	c.CancelService(ctx, 2, 2)
	c.DeleteVM(ctx, 3, 3)
	ttl := 600
	r := DNSRecord{Type: "A", Subdomain: "@", Content: "192.0.2.1", TTL: &ttl}
	c.DNSRecords(ctx, 1)
	c.CreateDNS(ctx, 1, r)
	c.UpdateDNS(ctx, 1, r, r)
	if body["ttl"] != float64(600) || len(body["old"].(map[string]any)) != 3 {
		t.Fatal(body)
	}
	c.DeleteDNS(ctx, 1, r)
	if len(body) != 3 {
		t.Fatal(body)
	}
	want := []string{"PUT /api/services/2", "GET /api/services/2/cancel", "DELETE /api/services/2", "DELETE /api/vms/3", "GET /api/domains/1/dns", "POST /api/domains/1/dns", "PUT /api/domains/1/dns", "DELETE /api/domains/1/dns"}
	if len(calls) != len(want) {
		t.Fatal(calls)
	}
	for i, path := range want {
		if calls[i] != path {
			t.Fatal(calls)
		}
	}
}
