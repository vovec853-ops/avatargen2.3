# avatargen

Библиотека для генерации аватаров с рандомными цветами по email.

## Установка

```bash
go get github.com/vovec853-ops/avatargen/pkg/avatargen
```

## Использование как библиотека

```go
package main

import (
    "log"
    "github.com/vovec853-ops/avatargen/pkg/avatargen"
)

func main() {
    cfg := avatargen.DefaultConfig()
    cfg.OutputPath = "./"
    cfg.OutputName = "avatar.png"

    gen, err := avatargen.New(cfg)
    if err != nil {
        log.Fatal(err)
    }

    result, err := gen.Generate("test@example.com")
    if err != nil {
        log.Fatal(err)
    }

    log.Println("Color:", result.HexColor)
    log.Println("File:", result.FilePath)
}
```

## CLI

```bash
cd cmd/avatargen
go run main.go -email="test@example.com" -output="./avatar.png"
```

## Тесты

```bash
# Все тесты (unit-тесты без шрифта + интеграционные со шрифтом если найден)
go test ./pkg/avatargen/... -v

# Только unit-тесты (не требуют шрифт)
go test ./pkg/avatargen/... -v -run "TestGetAvatarLetter|TestTruncateText|TestLoadColors|TestGetContrastColor|TestNew_Missing|TestNew_Invalid"
```

## Архитектура

- `pkg/avatargen/` — библиотека (экспортируемый API)
- `cmd/avatargen/` — CLI-приложение
- `assets/` — шрифт и палитра цветов

## Что исправлено

1. **Module path**: `module avatargen` → `module github.com/vovec853-ops/avatargen`
2. **Архитектура**: standalone → библиотека `pkg/avatargen/`
3. **Race condition**: убран `currentColor`, `Generate` возвращает `*Result`
4. **Кэширование**: `New()` загружает шрифт и цвета один раз
5. **Ошибки**: `strconv.Atoi` с проверкой, `fmt.Errorf` с контекстом
6. **Центрирование**: учитываются `ascent`/`descent` метрики шрифта
7. **UTF-8**: `truncateText` работает с рунами
8. **Тесты**: покрывают все проблемные места, skip если нет шрифта
