# AGENTS.md

Стек: Go 1.23, `net/http`, `html/template`, PostgreSQL 16, golang-migrate 4.18.3.
Запуск: `docker compose up -d`; адрес http://localhost:8080.
Проверка: `go test ./...`, `docker compose config --quiet`, `git diff --check`,
затем сценарий `docs/testing.md`. Сборка: `docker build -t troykins/qt-ebpf-monitor:dev .`.

Структура:
- `cmd/web/` — маршруты и обработчики;
- `internal/actions/` — функции и проверки;
- `internal/storage/` — PostgreSQL и миграции;
- `internal/procstat/` — замеры `/proc`;
- `templates/`, `static/` — интерфейс;
- `grafana/provisioning/` — панель;
- `docs/` — документация и скриншоты.

Правила:
- структуру базы менять только новой миграцией, старые миграции не править;
- опубликованные теги образов не перезаписывать, в Compose не добавлять `build`;
- `name: mispisit-troykin` и том `dbdata` сохранять;
- папку `backup`, пароли и токены в репозиторий не добавлять;
- после изменения кода обновить зависимую документацию и пройти `docs/testing.md`;
- новые зависимости не добавлять без необходимости; UI собирать серверными шаблонами Go.
