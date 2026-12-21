## Today

```mermaid
flowchart TD
    A["Model.Init"] -->|loadCmd| B["Source.List по очереди"]
    B -->|все элементы| C["Проверки библиотеки, сессий, дубликатов и истории"]
    C -->|itemsLoadedMsg| D["Model.Update"]
    D -->|первое дерево| E["Model.View"]
    B -->|первая ошибка прерывает загрузку| D
```

## After

```mermaid
flowchart TD
    A["Model.Init (changed)"] -->|независимые команды| B["Source.List (changed)"]
    B -->|sourceLoadedMsg| D["Model.Update (changed)"]
    D -->|первая порция и прогресс| E["Model.View (changed)"]
    D -->|все ответы в исходном порядке| C["Проверки библиотеки, сессий, дубликатов и истории"]
    C -->|itemsLoadedMsg| D
    B -.->|удалено прерывание при первой ошибке| D
```

## Names

| Identifier | Location | Type | Values | Default |
|---|---|---|---|---|
| Model.Init, Model.loadCmd | internal/tui/app.go | methods | startup and reload commands | Init starts load |
| Source.List | internal/sources/source.go | method | items and error | configured sources |
| sourceLoadedMsg (new) | internal/tui/app.go | message | generation, source index, items, error | one per source |
| Model.loadGeneration (new) | internal/tui/app.go | uint64 | monotonically increasing | 0 |
| Model.loading | internal/tui/app.go | bool | pending work | true |
| itemsLoadedMsg | internal/tui/app.go | message | final items, error, new generation field | empty |
| Model.Update, Model.View | internal/tui/app.go | methods | receive messages, render state | loading screen |

## Why

Пользователь долго ждёт появления информации при запуске. Сейчас даже готовые данные скрыты до конца всех проверок. Длительность каждого этапа ещё предстоит измерить.

## What Changes

- При запуске показывать число ответивших источников и дерево по мере появления данных. Разрешить навигацию, поиск, просмотр и выход.
- После последнего ответа один раз выполнить общие проверки в фоне. Пока данные неполны, скрывать неподтверждённые статусы и блокировать изменения.
- Показать ошибку конкретного источника, сохранив доступ к полученным данным. Повторить загрузку можно клавишей r.

## Capabilities

### New Capabilities

- `startup-loading` — поэтапная загрузка дерева при открытии TUI.

### Modified Capabilities

Нет ранее описанных возможностей.

## Impact

Риск yellow. Затронуты TUI, тестовый стенд и описание потока данных в ARCHITECTURE.md. Форматы файлов, CLI, индекс проектов, состав адаптеров и постоянные кеши остаются прежними. Откат через возврат прежней загрузки одним сообщением, миграций нет.

**Приёмка.** При заблокированном источнике виден результат быстрого, поиск и выход работают. Задержка общей проверки тоже не скрывает дерево. После успешной загрузки порядок и метки совпадают с исходными. Старые ответы не меняют новое дерево.

**На согласование.** Показать неполное дерево в режиме просмотра. При ошибке источника оставить изменения заблокированными до успешной перезагрузки. Обычные последующие загрузки могут по-прежнему обновлять дерево целиком.
