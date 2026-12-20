# Выкладка бэкенда

Workflow `.github/workflows/ci-cd.yml` на каждый push и pull request проверяет `gofmt`, `go vet`
и `go test -race`. После push в `master` он собирает бинарник под Linux и выкладывает его на RU-сервер
(79.174.13.168).

Бэкенд стоит только на RU, потому что база — один файл `quotes.json`. Если поднять его и на NL, цитаты
на серверах разойдутся. Сайт на NL проксирует `/api` на RU (блок в `besocrates/deploy/server/nginx-site.conf`).

Выкладка устроена так же, как у фронта и VPN-панели. Бинарник уходит по SSH в команду `besocrates-api-deploy`.
Она кладёт его новым релизом в `/opt/besocrates-api/releases/<время>`, переключает ссылку `current`
и перезапускает службу. Потом ждёт до 15 секунд ответа `/api/health`. Если ответа нет, она сама возвращает
прежнюю версию и завершает выкладку с ошибкой. Откат вручную — `besocrates-api-deploy --rollback`.

## Один раз на сервере

```bash
install -m 755 besocrates-api-deploy /usr/local/bin/besocrates-api-deploy
install -m 644 besocrates-api.service /etc/systemd/system/besocrates-api.service
install -m 600 besocrates-api.env.example /etc/besocrates-api.env   # и вписать пароль и TOKEN_SECRET
systemctl daemon-reload && systemctl enable besocrates-api
```

Служба слушает только `127.0.0.1:8080`, снаружи до неё доходят лишь через nginx. Цитаты лежат
в `/var/lib/private/besocrates-api/quotes.json` (служба работает под временным пользователем systemd), бэкап — копия этого файла.

Ключ для GitHub отдельный, по нему можно только выложить новую версию:

```bash
ssh-keygen -t ed25519 -N "" -C "github-besocrates-api" -f besocrates_api
# на сервере, одной строкой в /root/.ssh/authorized_keys:
command="/usr/local/bin/besocrates-api-deploy",restrict ssh-ed25519 AAAA… github-besocrates-api
```

## В GitHub

Settings → Environments → окружение `api-ru`:

| Где | Имя | Что |
|---|---|---|
| секрет | `DEPLOY_HOST` | `79.174.13.168` |
| секрет | `DEPLOY_SSH_KEY` | приватный ключ `besocrates_api` (весь файл) |
| секрет | `DEPLOY_KNOWN_HOSTS` | вывод `ssh-keyscan -t ed25519 79.174.13.168` |
| переменная | `API_URL` | адрес сайта, например `https://besocrates.example`, необязательно |

Пароль админки и `TOKEN_SECRET` в GitHub не нужны: они живут только в `/etc/besocrates-api.env` на сервере.
