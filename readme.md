# golog-lint 

`golog-lint` — это статический анализатор (линтер) для Go, который проверяет сообщения в логах (`log/slog`, `log`, `uber-go/zap`) на соответствие стандартам разработки и безопасности.

Инструмент помогает поддерживать чистоту логов, единый стиль и предотвращает утечку чувствительных данных.

## 🚀 Возможности

Линтер анализирует первый аргумент функций логирования (например, `Info`, `Errorf`, `Debug`) и проверяет его по 4 правилам:

1. **Lower case**: Сообщение должно начинаться со строчной буквы (например, `"server started"`, а не `"Server started"`).
2. **English only**: Сообщение должно быть написано только на английском языке.
3. **No special chars**: Запрещены спецсимволы и эмодзи (разрешены буквы, цифры, пробелы, точки, запятые, дефисы и подчеркивания).
4. **Security**: Проверка на наличие чувствительных данных (ключевые слова: `password`, `token`, `secret`, `api_key`).

## 🛠 Установка

### Способ №1: Установка через Go (рекомендуется для CLI)

```sh
go install github.com/woundmee/golog-lint/cmd/linter@latest
```
После этого команда linter (или имя бинарника) будет доступна в терминале.

### Способ №2: Сборка из исходников

```sh
git clone https://github.com/woundmee/golog-lint.git
cd golog-lint
go build -o golog-lint ./cmd/linter/main.go
```

## 💻 Использование

###### 1. Как консольная утилита (CLI)
Запустите линтер, указав путь к пакетам вашего проекта:

```sh
./golog-lint ./...
```
Пример вывода:
```log
/path/to/project/main.go:12:13: log message should start with a lowercase letter
/path/to/project/auth.go:45:13: log message contains potentially sensitive data: password
```

###### 2. Как плагин для golangci-lint
Это наиболее удобный способ интеграции в существующие проекты.

**Шаг 1. Соберите плагин**
Плагин должен быть собран с теми же зависимостями, что и сам `golangci-lint`.

```sh
go build -buildmode=plugin -o loglinter.so plugin/main.go
```

**Шаг 2. Настройте .golangci.yml**
Добавьте следующие настройки в конфигурационный файл вашего проекта:

```yml
linters-settings:
  custom:
    loglinter:
      path: loglinter.so
      description: "Checks log messages for style and security"
      original-url: https://github.com/woundmee/golog-lint

linters:
  enable:
    - loglinter
```

**Шаг 3. Запустите golangci-lint**

```sh
golangci-lint run ./...
```

## 🧪 Тестирование
Проект содержит unit-тесты, использующие `golang.org/x/tools/go/analysis/analysistest`.

Чтобы запустить тесты:

```sh
go test ./pkg/analyzer/...
```

## 🤝 Помощь и развитие
Если вы нашли ошибку или хотите предложить улучшение:
- Создайте Issue.
- Сделайте Fork репозитория.
- Отправьте Pull Request.
