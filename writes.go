package casperlab

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type CancellationPreview struct {
	Cancellable   bool  `json:"cancellable"`
	Refund        int64 `json:"refund"`
	RetentionDays *int  `json:"retention_days,omitempty"`
}
type ChangeResult struct {
	Message string `json:"message"`
	Refund  *int64 `json:"refund,omitempty"`
}
type Renewal struct {
	ID        int64 `json:"id"`
	AutoRenew bool  `json:"auto_renew"`
}

func (c *Client) SetAutoRenew(ctx context.Context, id int64, enabled bool) (Renewal, error) {
	if id < 1 {
		return Renewal{}, errors.New("invalid service ID")
	}
	return send[Renewal](ctx, c, "PUT", fmt.Sprintf("services/%d", id), nil, map[string]bool{"auto_renew": enabled})
}
func (c *Client) CancelPreview(ctx context.Context, id int64) (CancellationPreview, error) {
	return byID[CancellationPreview](ctx, c, "GET", "services", id, "/cancel")
}
func (c *Client) CancelService(ctx context.Context, id, confirmID int64) (ChangeResult, error) {
	if id != confirmID {
		return ChangeResult{}, errors.New("service ID confirmation mismatch")
	}
	return byID[ChangeResult](ctx, c, "DELETE", "services", id, "")
}
func (c *Client) DeleteVM(ctx context.Context, id, confirmID int64) (ChangeResult, error) {
	if id != confirmID {
		return ChangeResult{}, errors.New("VM ID confirmation mismatch")
	}
	return byID[ChangeResult](ctx, c, "DELETE", "vms", id, "")
}

type DNSRecord struct {
	Type      string `json:"type"`
	Subdomain string `json:"subdomain"`
	Content   string `json:"content"`
	TTL       *int   `json:"ttl,omitempty"`
	Priority  *int   `json:"priority,omitempty"`
}

func (r DNSRecord) valid() bool {
	return strings.TrimSpace(r.Type) != "" && strings.TrimSpace(r.Subdomain) != "" && strings.TrimSpace(r.Content) != ""
}
func (r DNSRecord) identity() DNSRecord {
	r.TTL = nil
	r.Priority = nil
	return r
}

func (c *Client) DNSRecords(ctx context.Context, domainID int64) ([]DNSRecord, error) {
	result, err := byID[struct {
		Records []DNSRecord `json:"records"`
	}](ctx, c, "GET", "domains", domainID, "/dns")
	if err == nil && result.Records == nil {
		return nil, ErrResponse
	}
	return result.Records, err
}

func (c *Client) writeDNS(ctx context.Context, method string, domainID int64, r DNSRecord, old *DNSRecord) (ChangeResult, error) {
	if domainID < 1 || !r.valid() || (old != nil && !old.valid()) {
		return ChangeResult{}, errors.New("expected domain ID and DNS type, subdomain, content")
	}
	payload := struct {
		DNSRecord
		Old *DNSRecord `json:"old,omitempty"`
	}{r, old}
	return send[ChangeResult](ctx, c, method, fmt.Sprintf("domains/%d/dns", domainID), nil, payload)
}
func (c *Client) CreateDNS(ctx context.Context, domainID int64, r DNSRecord) (ChangeResult, error) {
	return c.writeDNS(ctx, "POST", domainID, r, nil)
}
func (c *Client) UpdateDNS(ctx context.Context, domainID int64, old, r DNSRecord) (ChangeResult, error) {
	key := old.identity()
	return c.writeDNS(ctx, "PUT", domainID, r, &key)
}
func (c *Client) DeleteDNS(ctx context.Context, domainID int64, r DNSRecord) (ChangeResult, error) {
	return c.writeDNS(ctx, "DELETE", domainID, r.identity(), nil)
}
