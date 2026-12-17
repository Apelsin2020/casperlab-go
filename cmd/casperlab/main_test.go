package main

import (
	"bytes"
	"context"
	lab "github.com/Apelsin2020/casperlab-go"
	"strings"
	"testing"
)

func TestNoConfirmation(t *testing.T) {
	for _, action := range []string{"start", "stop", "restart"} {
		var out bytes.Buffer
		err := run(context.Background(), []string{"vps", action, "42", "--json"}, "test", &out)
		if err == nil || !strings.Contains(err.Error(), "--yes") || out.Len() != 0 {
			t.Fatal(err)
		}
	}
}

func TestTable(t *testing.T) {
	var out bytes.Buffer
	err := table(&out, []lab.VM{{ID: 9007199254740993, Name: "test\n\x1b", Status: "running"}}, "id name status")
	if err != nil || !strings.Contains(out.String(), "9007199254740993") || strings.Contains(out.String(), "\x1b") || strings.Count(out.String(), "\n") != 2 {
		t.Fatal(out.String(), err)
	}
}

func TestOffline(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"version"}, "", &out); err != nil || strings.TrimSpace(out.String()) != lab.Version {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"balance"}, "", &out); err == nil {
		t.Fatal("missing token")
	}
}
