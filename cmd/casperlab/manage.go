package main

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	lab "github.com/Apelsin2020/casperlab-go"
)

func management(ctx context.Context, c *lab.Client, args []string, yes bool, confirmID int64) (any, string, error) {
	id, err := strconv.ParseInt(args[2], 10, 64)
	if err != nil || id < 1 {
		return nil, "", errors.New("expected a positive numeric ID")
	}
	cmd := args[0] + " " + args[1]
	if cmd == "services cancel-preview" && len(args) == 3 {
		result, err := c.CancelPreview(ctx, id)
		return result, "cancellable refund retention_days", err
	}
	if cmd == "dns list" && len(args) == 3 {
		result, err := c.DNSRecords(ctx, id)
		return result, "type subdomain content priority ttl", err
	}
	if !yes {
		return nil, "", errors.New("changes require --yes")
	}
	if (cmd == "services cancel" || cmd == "vps delete") && len(args) == 3 {
		if confirmID != id {
			return nil, "", errors.New("destructive command requires --confirm-id=ID matching the target")
		}
		if cmd == "services cancel" {
			result, err := c.CancelService(ctx, id, confirmID)
			return result, "message refund", err
		}
		result, err := c.DeleteVM(ctx, id, confirmID)
		return result, "message refund", err
	}
	if cmd == "services auto-renew" && len(args) == 4 && (args[3] == "on" || args[3] == "off") {
		result, err := c.SetAutoRenew(ctx, id, args[3] == "on")
		return result, "id auto_renew", err
	}
	if ((cmd == "dns create" || cmd == "dns delete") && len(args) == 4) || (cmd == "dns update" && len(args) == 5) {
		var first, second lab.DNSRecord
		if json.Unmarshal([]byte(args[3]), &first) != nil || (len(args) == 5 && json.Unmarshal([]byte(args[4]), &second) != nil) {
			return nil, "", errors.New("expected DNS record JSON")
		}
		var result lab.ChangeResult
		switch cmd {
		case "dns create":
			result, err = c.CreateDNS(ctx, id, first)
		case "dns update":
			result, err = c.UpdateDNS(ctx, id, first, second)
		case "dns delete":
			result, err = c.DeleteDNS(ctx, id, first)
		}
		return result, "message", err
	}
	return nil, "", errors.New("invalid arguments (see casperlab help)")
}
