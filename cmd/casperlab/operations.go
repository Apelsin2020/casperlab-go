package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	lab "github.com/Apelsin2020/casperlab-go"
	"io"
	"os"
)

func operation(ctx context.Context, args []string, token string, out io.Writer) error {
	enc := json.NewEncoder(out)
	if args[0] == "operations" && len(args) == 1 {
		return enc.Encode(lab.Operations())
	}
	if args[0] != "execute" || len(args) < 2 {
		return errors.New("expected execute NAME")
	}
	fs := flag.NewFlagSet("execute", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	file := fs.String("input", "", "JSON file or -")
	confirm := fs.String("confirm", "", "operation name")
	raw := fs.Bool("show-sensitive", false, "include sensitive response")
	if fs.Parse(args[2:]) != nil || fs.NArg() != 0 {
		return errors.New("invalid arguments")
	}
	params := map[string]any{}
	if *file != "" {
		f := os.Stdin
		if *file != "-" {
			var err error
			f, err = os.Open(*file)
			if err != nil {
				return err
			}
			defer f.Close()
		}
		dec := json.NewDecoder(f)
		dec.UseNumber()
		if dec.Decode(&params) != nil || params == nil || dec.Decode(new(any)) != io.EOF {
			return errors.New("expected one JSON object")
		}
	}
	if args[1] == "vps_console" && !*raw {
		return errors.New("console credentials require --show-sensitive and protected output")
	}
	if !*raw {
		switch args[1] {
		case "get_domain_contact", "billing_profiles", "get_chat", "storage_password", "webhook_secret", "invoice_link", "pay_invoice", "download_ssl", "download_attachment", "download_invoice", "download_act", "download_reconciliation", "download_spend", "download_transactions", "list_documents", "send_chat", "create_migration":
			return errors.New("use --show-sensitive and protected output for private data")
		case "list_stagings", "list_cron", "error_pages", "hosting_info", "download_site_export", "download_database_dump", "download_hosting_backup", "download_file", "read_file", "domain_logs", "reset_hosting_password", "hosting_app_login", "phpmyadmin", "dump_database", "prepare_hosting_backup", "list_site_exports", "get_git", "configure_git", "deploy_git", "hosting_apps", "install_hosting_app", "update_web_stats":
			return errors.New("use --show-sensitive and protected output for hosting data")
		}
	}
	client, err := lab.New(token)
	if err != nil {
		return err
	}
	result, err := client.Execute(ctx, args[1], params, *confirm)
	if err != nil {
		return err
	}
	if !*raw {
		switch args[1] {
		case "vps_app":
			if app, ok := result.(map[string]any); ok {
				delete(app, "text")
			}
		case "clone_vps", "set_user_data", "reset_vps_password", "reinstall_vps":
			return enc.Encode(map[string]any{"success": true, "response_hidden": true})
		case "create_webhook", "rotate_webhook_secret", "order_vps", "order_ssl", "renew_ssl", "get_delivery", "create_database", "create_mailbox":
			return enc.Encode(map[string]any{"success": true, "response_hidden": true})
		}
	}
	return enc.Encode(result)
}
