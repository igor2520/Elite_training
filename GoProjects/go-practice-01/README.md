# Практическая работа № 1: 
# Фактические результаты проверок работы программы

| Входные минуты | Вычисленные полные часы | Оставшиеся минуты |
| :--- | :--- | :--- |
| 0 минут | 0 ч. | 0 мин. |
| 45 минут | 0 ч. | 45 мин. |
| 60 минут | 1 ч. | 0 мин. |
| 150 минут | 2 ч. | 30 мин. |
| 360 минут | 6 ч. | 0 мин. |
| 1440 минут | 24 ч. | 0 мин. |

# Практическая работа № 2: Анализ статусов задач

В рамках второй практики была добавлена новая программа для обработки списка задач и подсчета их статусов.

**Что реализовано:**
- Функция `statusLabel` для перевода кодов статусов (`new`, `in_progress`, `done`) в понятные русские подписи с использованием `switch`.
- Функция `countStatus` для подсчета количества задач с определенным статусом.
- Использование срезов (`slice`), циклов `for range` и словаря (`map`) для сбора статистики.
- Вывод задач с нумерацией и фиксированный вывод статистики.

**Файл программы:** `cmd/task-summary/main.go`

**Команда для запуска:**
```bash
go run ./cmd/task-summary
```

# Практическая работа № 3: Модель задачи

В рамках третьей практики была реализована структура задачи с методами и функция поиска элемента по указателю.

**Что реализовано:**
- Структура `Task` с полями `ID`, `Title`, `Status` и `Priority`.
- Метод `Summary()` с получателем по значению для форматированного вывода информации о задаче.
- Методы `Complete()` и `SetPriority(priority int) bool` с получателем-указателем (`*Task`) для изменения состояния исходного объекта и проверки корректности приоритета (от 1 до 3).
- Функция `findTaskByID(tasks []Task, id int) *Task`, возвращающая указатель на элемент исходного среза или `nil` при отсутствии совпадений.
- Изменение найденной задачи по указателю, безопасная проверка на `nil` и подсчет завершенных задач.

**Файл программы:** `cmd/task-model/main.go`

**Команда для запуска:**
```bash
go run ./cmd/task-model
```

# Практическая работа № 4: Интерфейсы, ошибки и консольное приложение

В рамках четвёртой практики реализовано консольное приложение для управления задачами с использованием интерфейсов, хранения в памяти и обработки ошибок.

**Что реализовано:**
- Интерфейс `TaskStore`, определяющий контракт для операций над задачами (`Add`, `Get`, `Complete`, `Delete`, `List`).
- Реализация хранилища в памяти `MemoryStore` с сохранением уникальности выданных ID при удалении и возвратом безопасной копии среза в `List()`.
- Эталонные ошибки `ErrNotFound` и `ErrInvalid`, их оборачивание через `%w` и проверка с помощью `errors.Is`.
- Интерактивное консольное меню на базе `bufio.Scanner` с валидацией ввода (`strconv.Atoi`, `strings.TrimSpace`) и использованием `defer` при завершении работы.

**Файл программы:** `cmd/task-cli/main.go`

**Команда для запуска:**
```bash
go run ./cmd/task-cli
```

## Практическая работа № 5: Пакеты, Git, JSON и первые тесты

**Что было сделано:**
*   Код разбит на пакеты: `cmd/task-cli-json` (интерфейс), `internal/tasks` (модель и логика), `internal/persistence` (работа с файлами).
*   Реализовано сохранение и загрузка задач в JSON-файл (`Load` и `Save`).
*   Добавлен счетчик `NextID`, чтобы ID не повторялись после удаления задач.
*   Реализована защита от повреждения файла: запись происходит во временный файл, который затем переименовывается.
*   Путь к файлу настраивается через переменную окружения `TASKS_FILE` (по умолчанию `tasks.json`).
*   Написаны табличные тесты для проверки чтения/записи, отсутствия файла и некорректного JSON.

**Инструкция запуска:**
```bash
# Запуск CLI (создастся файл tasks.json в корне проекта)
go run ./cmd/task-cli-json

# Запуск тестов
go test ./... -v
```

# Практическая работа № 6: PostgreSQL

## Инструкция запуска
1. Запуск базы данных: `docker compose up -d`
2. Выполнение скриптов (по порядку):
   `docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/01_schema.sql`
   `docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/02_seed.sql`
   `docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/independent.sql`

## Назначение таблиц
* **projects** — хранит информацию о проектах (id, name, created_at).
* **tasks** — хранит задачи (id, project_id, title, status, priority, created_at).
Связь: **один-ко-многим** (у одного проекта может быть много задач).

## Результат JOIN-запроса (из independent.sql)
```text
   project_name   | task_count 
------------------+------------
 Учебный бэкенд   |          3
 Мобильный клиент |          1
(2 rows)
```


## Практическая работа № 7: Работа с PostgreSQL через GORM (`cmd/task-db`)

Консольное приложение для управления проектами и задачами в базе данных `tasks_lab` с использованием ORM GORM.

### Требования
* Go 1.23+
* Запущенный контейнер PostgreSQL из ПР № 6 с применёнными скриптами `01_schema.sql` и `02_seed.sql`.

### Настройка подключения и запуск

Задайте переменную окружения `TASKS_DSN` с параметрами подключения (пример для локальной учебной базы без секретов):

**PowerShell (Windows):**
```powershell
\$env:TASKS_DSN = 'host=127.0.0.1 port=55432 user=student password=local_training_only dbname=tasks_lab sslmode=disable'
```

**Bash (macOS/Linux):**
```bash
export TASKS_DSN='host=127.0.0.1 port=55432 user=student password=local_training_only dbname=tasks_lab sslmode=disable'
```

### Примеры команд

```bash
# Список проектов
go run ./cmd/task-db projects

# Все задачи (с подгрузкой названия проекта)
go run ./cmd/task-db list

# Задачи конкретного проекта
go run ./cmd/task-db by-project 1

# Получение задачи по ID
go run ./cmd/task-db get 1

# Создание новой задачи (projectID, название, приоритет 1–3)
go run ./cmd/task-db create 1 "Изучить GORM" 2

# Отметка задачи выполненной
go run ./cmd/task-db complete 5

# Удаление задачи
go run ./cmd/task-db delete 5
```

### Проверка и тесты
```bash
go test ./cmd/task-db
go vet ./cmd/task-db
```


## Практическая работа № 8: HTTP-сервер на стандартной библиотеке (`cmd/task-http`)

HTTP-сервер для управления задачами в памяти на базе стандартного пакета `net/http` (Go 1.22+).

### Запуск сервера

Из корня проекта выполните:
```bash
go run ./cmd/task-http
```
Сервер запустится по адресу `http://localhost:8080`. При перезапуске сервера данные в памяти очищаются.

### Примеры запросов и ответов

**1. Проверка состояния (`GET /health`):**
```bash
curl -i http://localhost:8080/health
```
Ответ:
```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"status":"ok"}
```

**2. Создание задачи (`POST /tasks`):**
```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Study HTTP","priority":2}'
```
Ответ:
```http
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8

{"id":1,"title":"Study HTTP","status":"new","priority":2}
```

**3. Получение списка задач (`GET /tasks`):**
```bash
curl -i http://localhost:8080/tasks
```
Ответ:
```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

[{"id":1,"title":"Study HTTP","status":"new","priority":2}]
```

### Тестирование и проверки
```bash
go test -v ./internal/httpdemo
go vet ./internal/httpdemo
```
