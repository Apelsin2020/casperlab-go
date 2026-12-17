package main

import (
	"context"
	"io"
	"strings"
	"testing"
)

func TestManagementRefusesUnconfirmed(t *testing.T) {
	for _, cmd := range []string{"services cancel 3 --yes", "vps delete 4 --confirm-id=4", "vps delete 3 --yes --confirm-id=4", "services auto-renew 4 off", "dns delete 2 {}", "dns update 3 {} {}"} {
		err := run(context.Background(), strings.Fields(cmd), "test", io.Discard)
		if err == nil || !strings.Contains(err.Error(), "require") {
			t.Fatal(cmd, err)
		}
	}
}
