# deploy.md

Развёртывание на сервере с PostgreSQL, установленным из пакетов
(Ubuntu 26.04), скриптом [`scripts/deploy.sh`](../scripts/deploy.sh).
Вариант с PostgreSQL в контейнере Podman — в [pgsql.md](pgsql.md).

Скрипт за один запуск:

1. удаляет текущую базу и восстанавливает её из `liturgy.dump`;
2. собирает бинарники (CMake → `go build`);
3. копирует бинарники и конфиги в `/opt/orthodoxy-liturgical-service`;
4. при необходимости устанавливает unit systemd и перезапускает сервис;
5. проверяет, что сервис отвечает на заданном порту.

## 1. Требования

```bash
sudo apt install postgresql cmake curl golang-go
systemctl is-active postgresql      # active
```

- Go не ниже версии из строки `go` в `go.mod` (CMake проверяет это сам).
- `pg_restore` не старше сервера, с которого снят дамп. Текущий
  `liturgy.dump` снят с PostgreSQL 18.6, значит нужен PostgreSQL 18 или новее.
- Пользователь с `sudo`, либо запуск от root.
- Дамп не содержит расширений, права суперпользователя для восстановления
  не нужны.

## 2. Запуск

Из клона репозитория, от обычного пользователя с `sudo`. Сборка идёт от этого
пользователя, всё остальное через `sudo`.

```bash
scripts/deploy.sh                               # порт 8080, ./liturgy.dump
PORT=9090 DUMP=/srv/liturgy.dump scripts/deploy.sh
LISTEN_HOST=0.0.0.0 PORT=8080 scripts/deploy.sh # слушать на всех адресах
SKIP_DB=1 scripts/deploy.sh                     # только код, база не трогается
```

### Переменные

| Переменная      | По умолчанию                       | Назначение                                  |
|-----------------|------------------------------------|---------------------------------------------|
| `PORT`          | `8080`                             | порт сервиса                                |
| `LISTEN_HOST`   | `127.0.0.1`                        | адрес, на котором слушает сервис            |
| `DUMP`          | `./liturgy.dump` (корень репозитория) | файл дампа                               |
| `PREFIX`        | `/opt/orthodoxy-liturgical-service`| каталог установки                           |
| `SERVICE`       | `liturgy`                          | имя unit systemd                            |
| `SERVICE_USER`  | `liturgy`                          | системный пользователь сервиса              |
| `BUILD_DIR`     | `./build`                          | каталог сборки CMake                        |
| `SKIP_DB`       | `0`                                | `1` — не трогать базу                       |
| `CHECK_TIMEOUT` | `30`                               | сколько секунд ждать ответа сервиса         |

Имя базы, роль и пароль берутся из `DATABASE_URL` в
`$PREFIX/conf/liturgy.env`. При первой установке этого файла ещё нет, и
тогда они берутся из `.env.example`. Так пароль роли всегда совпадает с тем,
под которым подключается сервис. Чтобы сменить пароль, исправьте
`DATABASE_URL` в `liturgy.env` и запустите скрипт ещё раз.

## 3. Что делает скрипт

1. **Предварительная проверка.** Нужны `go`, `cmake`, `curl`, `psql`,
   `pg_restore`, `systemctl`, запущенный `postgresql` и читаемый дамп.
2. **Сборка** — `cmake -S . -B build` и `cmake --build build`. Она идёт до
   любых изменений: если сборка упала, сервер остаётся как был.
3. **Остановка сервиса**, если он уже установлен: `dropdb` не пройдёт, пока
   к базе есть соединения.
4. **База** (если не `SKIP_DB=1`):
   - роль создаётся, если её нет, и ей ставится пароль из `DATABASE_URL`;
   - `dropdb --if-exists --force` и `createdb -O <роль>`;
   - `pg_restore --no-owner --no-acl --role=<роль> --exit-on-error`, чтобы
     восстановленные объекты принадлежали роли сервиса. Дамп читается через
     stdin, поэтому пользователю `postgres` не нужен доступ к каталогу
     репозитория;
   - проверка, что после восстановления есть таблицы.
5. **Установка** — `cmake --install build`:
   - `bin/` — `liturgy`, `hipcat`;
   - `conf/data/` — шаблоны, правила, i18n, календарь. Старый каталог
     удаляется перед установкой, чтобы не оставались удалённые из
     репозитория файлы;
   - `conf/liturgy.env` создаётся из `.env.example` один раз и больше не
     перезаписывается. Права: `root:liturgy`, `640` (в файле пароль к базе).

   Если системного пользователя `liturgy` нет, он создаётся
   (`--system`, без домашнего каталога, shell `nologin`).
6. **systemd.** Unit `/etc/systemd/system/liturgy.service` записывается,
   только если его нет или он изменился (например, сменился порт), затем
   `daemon-reload`, `enable` и `restart`.
7. **Проверка.** До `CHECK_TIMEOUT` секунд опрашивает
   `http://LISTEN_HOST:PORT/?service=ninth_hour`.
   - HTTP 200 — служба сгенерирована;
   - HTTP 501 — сервер работает, но эта служба на этот день не
     поддерживается. Тоже успех.
   - Нет ответа или HTTP 500 (ошибка базы или шаблона) — ошибка: скрипт
     выводит последние 30 строк журнала сервиса и завершается с кодом 1.

### Unit systemd

```ini
[Unit]
Description=Orthodox liturgical service generator
After=network-online.target postgresql.service
Wants=network-online.target
Requires=postgresql.service

[Service]
User=liturgy
Group=liturgy
WorkingDirectory=/opt/orthodoxy-liturgical-service
ExecStart=/opt/orthodoxy-liturgical-service/bin/liturgy serve -addr 127.0.0.1:8080
Restart=on-failure
RestartSec=3
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes

[Install]
WantedBy=multi-user.target
```

`liturgy` сам находит `conf/` рядом с `bin/`: читает `conf/liturgy.env` и
берёт данные из `conf/data`, если в рабочем каталоге нет `data/`.

## 4. После установки

```bash
systemctl status liturgy
journalctl -u liturgy -f
curl -s -o /dev/null -w '%{http_code}\n' 'http://127.0.0.1:8080/?service=ninth_hour'
psql -h 127.0.0.1 -U liturgy -d liturgy -c '\dt'
```

## 5. Замечания

- В `.env.example` прописаны пути к локальным каталогам с исходниками
  корпуса (`ORTHLIB_DIR` и др.). Для `serve` они не нужны, но в
  `conf/liturgy.env` на сервере их стоит убрать или исправить.
- Приложение реагирует только на `os.Interrupt` (см. `cmd/liturgy/main.go`).
  `systemctl stop` шлёт SIGTERM, и процесс завершается сразу, без
  `srv.Shutdown`. Чтобы остановка была корректной, нужно добавить
  `syscall.SIGTERM` в `signal.NotifyContext`.
- Скрипт удаляет базу без подтверждения. Если в ней есть данные, которых нет
  в дампе, сначала сделайте копию:
  `sudo -u postgres pg_dump -F c -d liturgy > liturgy-$(date +%F).dump`.
