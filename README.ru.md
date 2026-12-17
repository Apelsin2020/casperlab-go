# CasperLab CLI и SDK для Go

[Релиз 1.0.0](CHANGELOG.md) · [Безопасность](SECURITY.md) · [MIT](LICENSE)

Утилита для работы с [API кабинета](https://lk.casperlab.ru/docs/api) из терминала и скриптов. Для запуска готового файла установка Go не требуется.

## Первый запуск в PowerShell 7.1+

Создайте в кабинете персональный токен с правом `vps:read`. Откройте каталог с утилитой и введите токен по запросу.

```powershell
$env:CASPERLAB_API_TOKEN = Read-Host -MaskInput
.\casperlab-windows-amd64.exe vps list
.\casperlab-windows-amd64.exe vps list --json
Remove-Item Env:CASPERLAB_API_TOKEN
```

## Команды

| Пример | Что делает | Право |
| --- | --- | --- |
| `balance`, `account` | Баланс и данные аккаунта | `billing:read` |
| `invoices list`, `transactions list` | Счета и операции | `billing:read` |
| `services list`, `services info 123` | Список услуг и карточка услуги | `services:read` |
| `vps list`, `vps info 123`, `vps live 123` | Список VPS, карточка и текущее состояние | `vps:read` |
| `domains list`, `domains check example.ru` | Домены и проверка доступности | `domains:read` |
| `vps start 123 --yes`, `vps stop 123 --yes`, `vps restart 123 --yes` | Управление питанием | `vps:write` |

Команды управления питанием с флагом `--yes` выполняются сразу. Используйте ID из `vps list`. При обрыве связи проверьте состояние через `vps live` перед повтором команды.

Для услуг, VPS и транзакций утилита загружает все страницы. Для доменов и счетов кабинет отдаёт до 500 последних записей. Более старый счёт можно найти командой `invoices list НОМЕР`.

## Разработка

Для сборки из исходников нужен Go 1.22 или новее. Из корня модуля выполните `go build -o casperlab.exe ./cmd/casperlab`. [Пример работы с SDK](examples/list-vms/main.go) запускается командой `go run ./examples/list-vms`.

## Изменения и удаление (1.0.0)

Отмена услуги VPS уничтожает привязанную машину. Удаление VPS также может отменить услугу. Выберите одну операцию. Сначала проверьте расчёт возврата. После сетевого сбоя проверьте результат перед повтором. Ниже приведены независимые вызовы. Для отмены услуги и удаления VPS повторите соответствующий ID. Автопродление и отмена требуют `services:write`, предпросмотр — `services:read`. Для удаления VPS нужен `vps:write`, для чтения и записи DNS — `domains:read` и `domains:write`.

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

Для поиска DNS-записи используйте исходные type, subdomain и content. При записи можно передать ttl и priority. Пример JSON `{"type":"A","subdomain":"www","content":"192.0.2.1"}`.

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

## Операции в 1.0.0

[Каталог операций и прав токена](OPERATIONS.md) охватывает заказ VPS и смену тарифа, резервные копии, снапшоты, Firewall, базы и почту хостинга, домены, SSL, тикеты и вебхуки. Для записи подтвердите точное имя операции. Проверьте ID и стоимость перед заказом. Восстановление перезаписывает данные. После тайм-аута проверьте состояние до повтора. Ответы могут содержать секреты, не записывайте их в журнал.

Для полного ответа при заказе, создании БД, почты и выдаче секрета вебхука используйте --show-sensitive с выводом в защищённое хранилище.

```go
result, err := client.Execute(ctx, "list_backups", map[string]any{"vm_id": 7}, "")
// _, err = client.Execute(ctx, "create_snapshot", map[string]any{"vm_id": 7, "name": "before"}, "create_snapshot")
```

```sh
casperlab operations
echo '{"vm_id":7}' | casperlab execute list_backups --input -
# casperlab execute create_snapshot --input snapshot.json --confirm create_snapshot
```

## Инфраструктура в 0.4.0

Добавлены 30 операций. В [каталоге](OPERATIONS.md) указаны параметры и права для мониторинга, дисков, IP и PTR, копий в другом дата-центре, управления оплатой услуг и проверки скидок. Для disk_quote укажите прибавку в ГБ, для grow_disk и grow_system_disk задайте итоговый размер. Расширение необратимо. set_alerts заменяет все пять настроек. Удаление диска и восстановление копии требуют confirm=true и подтверждения имени операции. Перед списанием проверьте цену, после сбоя проверьте состояние услуги.

```sh
echo '{"vm_id":7,"size_gb":20}' | casperlab execute disk_quote --input -
```

## Управление VPS в 0.5.0

[Каталог](OPERATIONS.md) включает 18 новых операций. Перед переустановкой или Rescue выберите один источник из node_images или node_iso_images. Для клона и переустановки нужен публичный SSH-ключ или пароль. Переустановка уничтожает данные. Сброс сети и переустановка требуют confirm=true и имени операции. Сверяйте стоимость клона и хранения образа. Для set_speed скопируйте mbps, monthly и charge из одного предложения vps_traffic. Не записывайте в журнал пароли, user_data, вывод приложения или данные консоли.

Для vps_console нужны --show-sensitive и --confirm vps_console. Передавайте результат напрямую в доверенный клиент noVNC. Срок сеанса 120 секунд.

```sh
echo '{"vm_id":7}' | casperlab execute node_images --input -
```

## Хостинг в 0.6.0

Добавлены 84 маршрута. См. [каталог](OPERATIONS.md) для прав и параметров. Укажите service_id хостинга. Для записи повторите имя операции. Перед восстановлением явно выберите web, db, mail, cron и dns. Проверьте стоимость тарифа и опций. Git-деплой и загрузка могут перезаписать файлы. Используйте пути внутри web/. Файлы передаются в памяти, содержимое кодируется в base64. Временные ссылки и пароли храните вне журналов.

Для файлов и ответов с секретами укажите --show-sensitive и направьте вывод в защищённое хранилище.

```sh
echo '{"service_id":7}' | casperlab execute hosting_domains --input -
```

## Домены, мониторинг, финансы и поддержка в 0.7.0

В [каталог](OPERATIONS.md) добавлены 52 операции. Для записи укажите точное имя операции в подтверждении. Перед оплатой проверьте счёт и платёжный профиль. После тайм-аута проверьте invoice_status до повтора. Перенос домена и приватность WHOIS могут быть платными.

Для download_attachment используйте stored_name из сообщения. Скачивания в SDK возвращают base64. Архив download_ssl может содержать закрытый ключ. Для webhook_secret нужен доступ webhooks:write. Храните файлы и пароли вне журналов.

Для конфиденциальных ответов нужен --show-sensitive. Защитите файл вывода. В invoice.json хранится поле base64.

```sh
echo '{"months":3,"group":"category"}' | casperlab execute spend_report --input -
echo '{"invoice_id":7}' | casperlab execute download_invoice --input - --show-sensitive > invoice.json
```
