package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"text/tabwriter"
	"unicode"

	lab "github.com/Apelsin2020/casperlab-go"
)

const help = `casperlab [command] [--json]
  account | balance
  services list | services info ID | services cancel-preview ID
  services auto-renew ID on|off --yes
  services cancel ID --yes --confirm-id=ID (may destroy the linked VPS)
  vps delete ID --yes --confirm-id=ID
  dns list DOMAIN_ID
  dns create|delete DOMAIN_ID RECORD_JSON --yes
  dns update DOMAIN_ID OLD_JSON NEW_JSON --yes
  vps list | vps info ID | vps live ID
  vps start ID --yes | vps stop ID --yes | vps restart ID --yes
  domains list | domains check NAME
  invoices list [NUMBER] | transactions list
  operations | execute NAME [--input FILE|-] [--confirm NAME] [--show-sensitive]
  version | help

Set CASPERLAB_API_TOKEN before calling the API.`

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Getenv("CASPERLAB_API_TOKEN"), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "casperlab:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, token string, out io.Writer) error {
	if len(args) > 0 && (args[0] == "operations" || args[0] == "execute") {
		return operation(ctx, args, token, out)
	}
	var asJSON, yes bool
	var confirmID int64
	var words []string
	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		case "--yes":
			yes = true
		case "-h", "--help":
			_, err := fmt.Fprintln(out, help)
			return err
		default:
			if raw, ok := strings.CutPrefix(arg, "--confirm-id="); ok {
				var err error
				confirmID, err = strconv.ParseInt(raw, 10, 64)
				if err != nil || confirmID <= 0 {
					return errors.New("invalid confirmation ID")
				}
				continue
			}
			if strings.HasPrefix(arg, "-") {
				return fmt.Errorf("unknown option %q", arg)
			}
			words = append(words, arg)
		}
	}
	if len(words) == 0 || words[0] == "help" {
		_, err := fmt.Fprintln(out, help)
		return err
	}
	if words[0] == "version" {
		_, err := fmt.Fprintln(out, lab.Version)
		return err
	}
	if token == "" {
		return errors.New("set CASPERLAB_API_TOKEN")
	}
	client, err := lab.New(token)
	if err != nil {
		return err
	}
	var value any
	var columns string
	cmd := strings.Join(words, " ")
	usage := errors.New("invalid arguments (see casperlab help)")
	switch cmd {
	case "account":
		value, err = client.Account(ctx)
		columns = "id name balance"
	case "balance":
		account, e := client.Account(ctx)
		if e != nil {
			return e
		}
		if !asJSON {
			_, e = fmt.Fprintln(out, account.Balance)
			return e
		}
		value = map[string]string{"balance": account.Balance}
	case "services list":
		value, err = client.Services(ctx, lab.Filter{})
		columns = "id name type status expires_at auto_renew"
	case "vps list":
		value, err = client.VMs(ctx)
		columns = "id name status ip_address"
	case "domains list":
		value, err = client.Domains(ctx)
		columns = "id name status expires_at"
	case "transactions list":
		value, err = client.Transactions(ctx, lab.Filter{})
		columns = "id type amount status created_at"
	case "invoices list":
		value, err = client.Invoices(ctx, "")
		columns = "id number amount status"
	default:
		if len(words) >= 3 && (words[0] == "dns" || words[1] == "auto-renew" || words[1] == "cancel" || words[1] == "cancel-preview" || words[1] == "delete") {
			value, columns, err = management(ctx, client, words, yes, confirmID)
			break
		}
		if len(words) != 3 || strings.TrimSpace(words[2]) == "" {
			return usage
		}
		action := strings.Join(words[:2], " ")
		arg := words[2]
		switch action {
		case "domains check":
			value, err = client.CheckDomain(ctx, arg)
			columns = "name available price error"
		case "invoices list":
			value, err = client.Invoices(ctx, arg)
			columns = "id number amount status"
		default:
			id, e := strconv.ParseInt(arg, 10, 64)
			if e != nil || id <= 0 {
				return errors.New("expected a positive numeric ID")
			}
			switch action {
			case "services info":
				value, err = client.Service(ctx, id)
				columns = "id name type status expires_at auto_renew"
			case "vps info":
				value, err = client.VM(ctx, id)
				columns = "id name status ip_address"
			case "vps live":
				value, err = client.Live(ctx, id)
				columns = "available status uptime message"
			case "vps start", "vps stop", "vps restart":
				if !yes {
					return errors.New("power actions require explicit confirmation with --yes")
				}
				columns = "message"
				switch words[1] {
				case "start":
					value, err = client.Start(ctx, id)
				case "stop":
					value, err = client.Stop(ctx, id)
				case "restart":
					value, err = client.Restart(ctx, id)
				}
			default:
				return usage
			}
		}
	}
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(out).Encode(value)
	}
	return table(out, value, columns)
}

// Project tagged SDK fields in a fixed order, preserving exact numeric values.
func table(out io.Writer, value any, columns string) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if raw[0] != '[' {
		raw = append(append([]byte{'['}, raw...), ']')
	}
	var rows []map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&rows); err != nil {
		return err
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fields := strings.Fields(columns)
	fmt.Fprintln(w, strings.ToUpper(strings.Join(fields, "\t")))
	for _, row := range rows {
		cells := make([]string, len(fields))
		for i, key := range fields {
			cells[i] = "-"
			if v := row[key]; v != nil {
				cells[i] = strings.Map(func(r rune) rune {
					if unicode.IsControl(r) {
						return ' '
					}
					return r
				}, fmt.Sprint(v))
			}
		}
		fmt.Fprintln(w, strings.Join(cells, "\t"))
	}
	return w.Flush()
}
