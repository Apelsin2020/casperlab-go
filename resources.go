package casperlab

import (
	"context"
	"encoding/json"
	"net/url"
)

type Account struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Balance string `json:"balance"`
}

func (c *Client) Account(ctx context.Context) (Account, error) {
	data, err := request[struct {
		User Account `json:"userData"`
	}](ctx, c, "GET", "auth/user", nil)
	if err == nil && (data.User.ID <= 0 || data.User.Balance == "") {
		return Account{}, ErrResponse
	}
	return data.User, err
}

type Service struct {
	AutoRenew *bool  `json:"auto_renew,omitempty"`
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

func (c *Client) Services(ctx context.Context, f Filter) ([]Service, error) {
	return pages[Service](ctx, c, "services", f)
}
func (c *Client) Service(ctx context.Context, id int64) (Service, error) {
	return byID[Service](ctx, c, "GET", "services", id, "")
}

type VM struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	IP     string `json:"ip_address,omitempty"`
}

type LiveStatus struct {
	Available bool   `json:"available"`
	Status    string `json:"status,omitempty"`
	Uptime    int64  `json:"uptime"`
	Message   string `json:"message,omitempty"`
}

func (c *Client) VMs(ctx context.Context) ([]VM, error) {
	return pages[VM](ctx, c, "vms", Filter{})
}
func (c *Client) VM(ctx context.Context, id int64) (VM, error) {
	return byID[VM](ctx, c, "GET", "vms", id, "")
}
func (c *Client) Live(ctx context.Context, id int64) (LiveStatus, error) {
	return byID[LiveStatus](ctx, c, "GET", "vms", id, "/live")
}

type PowerResult struct {
	Message string `json:"message"`
}

func (c *Client) Start(ctx context.Context, id int64) (PowerResult, error) {
	return byID[PowerResult](ctx, c, "POST", "vms", id, "/start")
}
func (c *Client) Stop(ctx context.Context, id int64) (PowerResult, error) {
	return byID[PowerResult](ctx, c, "POST", "vms", id, "/stop")
}
func (c *Client) Restart(ctx context.Context, id int64) (PowerResult, error) {
	return byID[PowerResult](ctx, c, "POST", "vms", id, "/restart")
}

type Domain struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expires_at,omitempty"`
}
type Availability struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Price     *int64 `json:"price"`
	Error     string `json:"error,omitempty"`
}

func (c *Client) Domains(ctx context.Context) ([]Domain, error) {
	return request[[]Domain](ctx, c, "GET", "domains", nil)
}
func (c *Client) CheckDomain(ctx context.Context, query string) ([]Availability, error) {
	data, err := request[struct {
		Results []Availability `json:"results"`
	}](ctx, c, "GET", "domains/check", url.Values{"q": {query}})
	if err == nil && data.Results == nil {
		return nil, ErrResponse
	}
	return data.Results, err
}

type Invoice struct {
	ID     int64  `json:"id"`
	Number string `json:"number"`
	Amount int64  `json:"amount"`
	Status string `json:"status"`
}
type Transaction struct {
	ID        int64       `json:"id"`
	Type      string      `json:"type"`
	Amount    json.Number `json:"amount"`
	Status    string      `json:"status"`
	CreatedAt string      `json:"created_at"`
}

// Invoices returns up to 500 latest invoices. Pass an empty number to omit the filter.
func (c *Client) Invoices(ctx context.Context, number string) ([]Invoice, error) {
	q := url.Values{}
	if number != "" {
		q.Set("number", number)
	}
	return request[[]Invoice](ctx, c, "GET", "invoices", q)
}
func (c *Client) Transactions(ctx context.Context, f Filter) ([]Transaction, error) {
	return pages[Transaction](ctx, c, "transactions", f)
}
