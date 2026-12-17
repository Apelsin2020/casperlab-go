# CasperLab Go SDK and CLI

[Release 1.0.0](CHANGELOG.md) · [Security](SECURITY.md) · [MIT](LICENSE)

List cloud services, check domain availability, inspect billing and control virtual servers with the [CasperLab API](https://lk.casperlab.ru/docs/api). The CLI and Go client use the Go standard library.

[Руководство на русском](README.ru.md) · [Go example](examples/list-vms/main.go)

## Quick start

From the module directory with Go 1.22 or later, build the CLI and supply a personal token from the portal. For a first run, grant only `vps:read`.

```bash
go build -o casperlab ./cmd/casperlab
read -rsp 'API token: ' CASPERLAB_API_TOKEN
export CASPERLAB_API_TOKEN
./casperlab vps list
./casperlab vps list --json
unset CASPERLAB_API_TOKEN
```

On PowerShell 7, use `go build -o casperlab.exe ./cmd/casperlab` and set `$env:CASPERLAB_API_TOKEN = Read-Host -MaskInput`. Run `.\casperlab.exe help` to see all commands.

## Commands

| Command after `casperlab` | Token permission |
| --- | --- |
| `account`, `balance`, `transactions list`, `invoices list [NUMBER]` | `billing:read` |
| `services list`, `services info ID` | `services:read` |
| `vps list`, `vps info ID`, `vps live ID` | `vps:read` |
| `domains list`, `domains check example.ru` | `domains:read` |
| `vps start ID --yes`, `vps stop ID --yes`, `vps restart ID --yes` | `vps:write` |

Use the VM ID from `vps list` for power commands. The CLI requires `--yes` and submits the command immediately. The SDK methods act directly. Check `vps live ID` after a timeout before deciding whether to repeat an operation.

Use `--json` on API commands for scripts. Results contain selected fields and can include names, IP addresses and financial information. Errors go to stderr with exit code 1. Services, VMs and transactions load all pages in memory. Domains and invoices return up to 500 latest records. Supply an invoice number for older invoices.

## Go SDK

Run `go run ./examples/list-vms` with the environment variable set. Pass a context to every method to set an overall deadline. Each HTTP request has a 30-second timeout. There are no automatic retries or redirects. Use `errors.As` with `*casperlab.APIError` to inspect HTTP status and Retry-After.

```go
client, err := casperlab.New(os.Getenv("CASPERLAB_API_TOKEN"))
if err != nil {
    return err
}
services, err := client.Services(ctx, casperlab.Filter{Status: "active"})
if err != nil {
    return err
}
for _, service := range services {
    fmt.Println(service.ID, service.Name)
}
```

## Development

Run `go test ./...` and `go vet ./...`. Tests use simulated responses. Run `pwsh -File build.ps1` to produce Windows x64, Linux x64/arm64 and macOS x64/arm64 binaries plus SHA-256 checksums in `dist/`.

## Changes and deletion (1.0.0)

Cancellation of a VPS service destroys the linked VM. Deleting a VM can also cancel its service. Use one operation only. Check the cancellation preview first. Never automatically retry a write after a timeout. The calls below are independent. For cancellation or VM deletion supply the same ID twice. Autopay and cancellation need `services:write`, the preview needs `services:read`. VM deletion requires `vps:write`. DNS reads and changes use `domains:read` and `domains:write`.

```
client.SetAutoRenew(ctx, serviceID, false)
client.CancelPreview(ctx, serviceID)
client.CancelService(ctx, serviceID, confirmedServiceID)
client.DeleteVM(ctx, vmID, confirmedVMID)
client.DNSRecords(ctx, domainID)
client.CreateDNS(ctx, domainID, record)
client.UpdateDNS(ctx, domainID, old, record)
client.DeleteDNS(ctx, domainID, record)
```

Use the exact original DNS type, subdomain and content for matching. New records can include ttl and priority. Example JSON `{"type":"A","subdomain":"www","content":"192.0.2.1"}`.

```text
casperlab services auto-renew ID on|off --yes
casperlab services cancel-preview ID
casperlab services cancel ID --yes --confirm-id=ID
casperlab vps delete ID --yes --confirm-id=ID
casperlab dns list DOMAIN_ID
casperlab dns create DOMAIN_ID RECORD_JSON --yes
casperlab dns update DOMAIN_ID OLD_JSON NEW_JSON --yes
casperlab dns delete DOMAIN_ID RECORD_JSON --yes
```

## Operations in 1.0.0

See the [operation and token scope reference](OPERATIONS.md) for VPS orders and plans, backups, snapshots, firewall, hosting databases and email, domains, SSL, tickets and webhooks. Confirm writes with the exact operation name. Check IDs and prices before ordering. Restores overwrite data. Check state after timeouts before retrying. Keep responses out of logs as they can contain secrets.

Use --show-sensitive for full order, hosting creation and webhook secret responses. Send these directly to secure storage.

```go
result, err := client.Execute(ctx, "list_backups", map[string]any{"vm_id": 7}, "")
// _, err = client.Execute(ctx, "create_snapshot", map[string]any{"vm_id": 7, "name": "before"}, "create_snapshot")
```

```sh
casperlab operations
echo '{"vm_id":7}' | casperlab execute list_backups --input -
# casperlab execute create_snapshot --input snapshot.json --confirm create_snapshot
```

## Infrastructure in 0.4.0

The [catalog](OPERATIONS.md) adds 30 operations for monitoring, disks, IPs, PTR, offsite backups, billing and offers. Use additional GB for disk_quote and the final size for grow_disk or grow_system_disk. Growth is irreversible. set_alerts replaces all five settings. Disk deletion and offsite restore require confirm=true and operation confirmation. Verify prices and check remote state before retrying.

```sh
echo '{"vm_id":7,"size_gb":20}' | casperlab execute disk_quote --input -
```

## VPS management in 0.5.0

See the [catalog](OPERATIONS.md) for 18 new operations. Choose one node image for reinstall or rescue. Provide a public SSH key or password for clones and reinstalls. Reinstallation erases data. Both reinstall and network reset require confirm=true and operation confirmation. Check clone and image storage fees. Pass mbps, monthly and charge from one vps_traffic offer to set_speed. Keep passwords, user_data, app output and console sessions out of logs.

vps_console requires --show-sensitive and --confirm vps_console. Pipe directly to a trusted noVNC integration. The session expires in 120 seconds.

```sh
echo '{"vm_id":7}' | casperlab execute node_images --input -
```

## Hosting in 0.6.0

See the [catalog](OPERATIONS.md) for all 84 additions. Use the hosting service_id and confirm writes by name. Select web, db, mail, cron and dns explicitly for restores. Review plan and add-on charges. Deployment and uploads can overwrite files. Use paths under web/. File transfers are buffered in memory with base64 content. Keep passwords and signed links out of logs.

Use --show-sensitive for secret or file responses. Redirect them to a protected destination.

```sh
echo '{"service_id":7}' | casperlab execute hosting_domains --input -
```

## Domains, monitoring, billing and support in 0.7.0

The [catalog](OPERATIONS.md) adds 52 operations. Confirm writes with the exact operation name. Review the invoice and billing profile before paying. After a timeout check invoice_status before retrying. Domain transfer and WHOIS privacy can incur charges.

Use the message attachment's stored_name for download_attachment. SDK downloads return base64. The download_ssl archive may include a private key. Reading webhook_secret requires webhooks:write. Keep files and passwords out of logs.

Use --show-sensitive for private responses. Protect the output file. invoice.json contains a base64 field.

```sh
echo '{"months":3,"group":"category"}' | casperlab execute spend_report --input -
echo '{"invoice_id":7}' | casperlab execute download_invoice --input - --show-sensitive > invoice.json
```
