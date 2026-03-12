# loglinter

Статический анализатор Go для проверки лог-сообщений. Совместим с `golangci-lint`.

Поддерживает логгеры `log/slog` и `go.uber.org/zap`. Проверяет каждое лог-сообщение по четырём правилам:

| Правило | Описание |
|---|---|
| `lowercase` | Сообщение должно начинаться со строчной буквы |
| `english-only` | Сообщения должны быть только на английском языке |
| `no-special-chars` | Запрещены эмодзи, повторяющаяся пунктуация и спецсимволы |
| `no-sensitive-data` | Запрещены ключевые слова вроде `password`, `token`, `api_key` |


---

## Установка

### Standalone-бинарник

```bash
git clone https://github.com/ArtemFedorov2004/linter
cd linter
go build -o loglinter ./cmd/loglinter
```

### Плагин для golangci-lint

Собрать `.so` файл:

```bash
git clone https://github.com/ArtemFedorov2004/linter
cd linter
go build -buildmode=plugin -o loglinter.so ./plugin
```

Подключить в `.golangci.yml`:

```yaml
linters:
  enable:
    - loglinter

linters-settings:
  custom:
    loglinter:
      path: ./loglinter.so
      description: "Проверка лог-сообщений"
      original-url: "github.com/artemfedorov/loglinter"
```

---

## Использование

### Standalone-бинарник

```bash
# Проверить все пакеты рекурсивно
./loglinter ./...

# Проверить конкретный пакет
./loglinter ./internal/server

# С кастомными паттернами чувствительных данных
./loglinter \
  -sensitive-pattern "card.?number" \
  -sensitive-pattern "\bssn\b" \
  ./...
```

### Через golangci-lint

```bash
golangci-lint run ./...
```

---

## Правила

### 1. `lowercase` — сообщение начинается со строчной буквы

```go
// ❌ Неправильно
slog.Info("Starting server on port 8080")
slog.Error("Failed to connect to database")

// ✅ Правильно
slog.Info("starting server on port 8080")
slog.Error("failed to connect to database")
```

### 2. `english-only` — только английский язык

```go
// ❌ Неправильно
slog.Info("запуск сервера")
slog.Error("ошибка подключения к базе данных")

// ✅ Правильно
slog.Info("starting server")
slog.Error("failed to connect to database")
```

### 3. `no-special-chars` — без спецсимволов и эмодзи

Запрещены: `! @ # $ % ^ . ? & * + = [ ] { } < > \ | ~ \``.

```go
// ❌ Неправильно
slog.Info("server started! 🚀")
slog.Error("connection failed!!!")
slog.Warn("something went wrong...")

// ✅ Правильно
slog.Info("server started")
slog.Error("connection failed")
slog.Warn("something went wrong")
```

### 4. `no-sensitive-data` — без чувствительных данных

Встроенные ключевые слова: `password`, `passwd`, `token`, `secret`, `api_key`, `apikey`, `private_key`, `privatekey`, `access_key`, `accesskey`, `credential`, `session`.

Проверяются как строковые литералы, так и конкатенация строк:

```go
// ❌ Неправильно — литерал
slog.Info("user password: admin123")
slog.Debug("api_key=supersecret")

// ❌ Неправильно — конкатенация
slog.Info("user password: " + password)
slog.Info("api_key=" + apiKey)

// ✅ Правильно
slog.Info("user authenticated successfully")
slog.Debug("api request completed")
```

#### Кастомные паттерны

Можно добавить свои паттерны через флаг `-sensitive-pattern`. Флаг принимает регулярное выражение и может повторяться несколько раз:

```bash
./loglinter \
  -sensitive-pattern "card.?number" \
  -sensitive-pattern "\bssn\b" \
  -sensitive-pattern "cvv" \
  ./...
```

---

## Разработка

### Запустить тесты

```bash
go test ./...
```

### Сборка

```bash
# Standalone-бинарник
go build -o loglinter ./cmd/loglinter

# Плагин для golangci-lint
go build -buildmode=plugin -o loglinter.so ./plugin
```

---

## Пример вывода

Выполним комманду

```bash
golangci-lint run ./testdata/src/examples
```

Получим следующий вывод

```
testdata/src/examples/examples.go:11:2: [lowercase] log message should start with a lowercase letter: "Failed to connect to database" (loglinter)
        slog.Error("Failed to connect to database")
        ^
testdata/src/examples/examples.go:12:2: [lowercase] log message should start with a lowercase letter: "Starting server on port 8080" (loglinter)
        zap.L().Info("Starting server on port 8080")
        ^
testdata/src/examples/examples.go:13:2: [lowercase] log message should start with a lowercase letter: "Failed to connect" (loglinter)
        zap.L().Error("Failed to connect")
        ^
testdata/src/examples/examples.go:15:2: [english-only] log message should be in English only: "ошибка подключения к базе данных" (loglinter)
        slog.Info("ошибка подключения к базе данных")
        ^
testdata/src/examples/examples.go:16:2: [english-only] log message should be in English only: "запуск сервера" (loglinter)
        zap.L().Info("запуск сервера")
        ^
testdata/src/examples/examples.go:17:2: [english-only] log message should be in English only: "ошибка подключения" (loglinter)
        zap.L().Warn("ошибка подключения")
        ^
testdata/src/examples/examples.go:19:2: [no-special-chars] log message should not contain special characters: "warning: something went wrong..." (loglinter)
        slog.Warn("warning: something went wrong...")
        ^
testdata/src/examples/examples.go:20:2: [no-special-chars] log message should not contain emoji: "server started! 🚀" (loglinter)
        zap.L().Info("server started! 🚀")
        ^
testdata/src/examples/examples.go:21:2: [no-special-chars] log message should not contain special characters: "connection failed!!!" (loglinter)
        zap.L().Error("connection failed!!!")
        ^
testdata/src/examples/examples.go:22:2: [no-special-chars] log message should not contain special characters: "something went wrong..." (loglinter)
        zap.L().Warn("something went wrong...")
        ^
testdata/src/examples/examples.go:24:2: [no-special-chars] log message should not contain special characters: "api_key=supersecret" (loglinter)
        slog.Debug("api_key=supersecret")
        ^
testdata/src/examples/examples.go:25:2: [no-sensitive-data] log message may contain sensitive data (found keyword "password"): "user password: admin123" (loglinter)
        zap.L().Info("user password: admin123")
        ^
testdata/src/examples/examples.go:26:2: [no-special-chars] log message should not contain special characters: "api_key=supersecret" (loglinter)
        zap.L().Debug("api_key=supersecret")
        ^
testdata/src/examples/examples.go:27:2: [no-sensitive-data] log message may contain sensitive data (found keyword "token"): "token: abc123" (loglinter)
        zap.L().Warn("token: abc123")
        ^
testdata/src/examples/examples.go:32:2: [no-sensitive-data] log message may contain sensitive data (found keyword "token"): "token: abc123" (loglinter)
        slog.Info("token: " + "abc123")
        ^
testdata/src/examples/examples.go:33:2: [no-special-chars] log message should not contain special characters: "api_key=" (loglinter)
        zap.L().Info("api_key=" + apiKey)
        ^
testdata/src/examples/examples.go:34:2: [no-sensitive-data] log message may contain sensitive data (found keyword "secret"): "secret value exposed" (loglinter)
        slog.Warn("secret" + " value exposed")
```

---

## CI/CD

GitHub Actions конфигурация находится в `.github/workflows/ci.yml`. При каждом push и pull request в ветку `main` автоматически запускаются тесты (`go test ./...`), сборка бинарника и плагина.