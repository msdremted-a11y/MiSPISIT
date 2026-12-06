# Разработка

Стек: Go 1.23, стандартный `net/http`, `html/template`, PostgreSQL 16,
`golang-migrate` 4.18.3. Для сборки достаточно Docker; Go на компьютере не нужен.

## Сборка и запуск

    docker build -t troykins/qt-ebpf-monitor:dev .
    docker compose up -d db
    docker run --rm --network mispisit-troykin_default -p 8080:8080 -e DATABASE_URL=postgres://app:app@db:5432/app?sslmode=disable troykins/qt-ebpf-monitor:dev

Grafana при разработке запускается отдельно: `docker compose up -d dashboard`.
Проверка пакетов: `go test ./...`. Форматирование: `gofmt -w cmd internal`.
Функциональная проверка обязательна по [testing.md](testing.md).

Публикация release-образа (после авторизации в Docker Hub):

    docker buildx build --platform linux/amd64 -t troykins/qt-ebpf-monitor:0.0.7 --push .

Опубликованные теги не перезаписываются. В production Compose нет `build`:
преподаватель скачивает готовый образ.

## Структура

    cmd/web/                  HTTP-сервер, маршруты и обработчики
    internal/actions/         три функции, проверка данных, уведомления
    internal/storage/         SQL-запросы и запуск миграций
    internal/storage/migrations/  необратимо опубликованные SQL-шаги
    internal/procstat/        замеры /proc
    templates/, static/       серверные страницы и оформление
    grafana/provisioning/     источник и панель Grafana
    docs/, docs/images/       документация и её скриншоты
    qt-client/                клиент вне контейнерной проверки

## Правила совместной работы

- Ошибки и предложения: Issues репозитория GitHub. В задаче указать цель,
  критерии готовности и примерный объём.
- Для изменения создать ветку `feature/<краткое-имя>`, для учебного выпуска —
  `labN`. Коммиты небольшие, сообщение начинается с сути изменения.
- Pull Request направляется в `main`; описать изменение и перечислить проверки.
  Ветки `lab1`–`lab7` после слияния не удалять.
- Схему менять только новой миграцией; опубликованные SQL-файлы не исправлять.
- Пароли, токены, папку `backup` и локальные файлы не коммитить.
- Перед PR выполнить `go test ./...`, `docker compose config --quiet`,
  `git diff --check` и сценарий проверки.
