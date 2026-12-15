# Журнал лабораторных работ и трекер задач

Студент создаёт профиль, добавляет учебные задачи и меняет их статус между `todo` и `done`. По профилю можно получить число задач, число выполненных и процент выполнения.

Преподаватель создаёт предмет, записывает студентов и добавляет лабораторные. Студент отмечает сдачу, преподаватель выставляет оценку от 2 до 5. Отчёты показывают сдачи и оценки по студенту, предмету и отдельной лабораторной.

## Запуск

Откройте папку `go-task-tracker` в VS Code или GoLand. Для запуска нужен Docker с Compose v2. Встроенная сборка Docker использует собственный Go. Для локальной сборки и навигации средствами Go IDE нужен Go SDK версии 1.25 или новее.

Из корня проекта запустите:

```powershell
docker compose up --build -d
docker compose ps -a
powershell -ExecutionPolicy Bypass -File .\scripts\demo.ps1
powershell -ExecutionPolicy Bypass -File .\scripts\demo-academic.ps1
```

| Сервис | HTTP в Docker | Swagger UI в Docker | Порт HTTP при отладке |
| --- | --- | --- | --- |
| `task` | `127.0.0.1:8080` | [Профили и задачи](http://127.0.0.1:8080/docs/index.html) | `18080` |
| `academic` | `127.0.0.1:8081` | [Предметы и лабораторные](http://127.0.0.1:8081/docs/index.html) | `18081` |
| `stats` | `127.0.0.1:8082` | [Отчёты](http://127.0.0.1:8082/docs/index.html) | `18082` |

У каждого сервиса свой файл описания по пути `/swagger.json`. Скрипт `demo.ps1` создаёт профиль и две задачи в `task`, завершает одну и ждёт, пока `stats` покажет `Progress: 1 of 2 (50%)`. Повторный запрос читает счётчики из Redis.

`demo-academic.ps1` создаёт предмет и две лабораторные для двух студентов. После трёх сдач и двух оценок он проверяет сводки `3/4` по предмету, `2/2` и `1/2` по студентам, средний балл `4.5`, а также ошибки ролей и повторные запросы.

```powershell
docker compose logs --tail=30 task-service academic-service stats-service
```

В логах ищите `task_event_published`, `task_event_processed` и `stats_read` с `cache_hit: true`. По окончании показа, включая просмотр баз, выполните `docker compose down`. Данные PostgreSQL и Kafka хранятся в именованных томах.

### Как показать событие в Kafka UI

После запуска Compose откройте [Kafka UI](http://127.0.0.1:8083). Выберите `local` → **Topics** → `task.events` → **Messages**.

1. Создайте задачу через `POST /tasks` в Swagger `task` и скопируйте её `id`.
2. Вызовите `PATCH /tasks/{id}/status` с `{"status":"done"}`.
3. Откройте свежие сообщения топика. Раскройте запись с ключом, равным `id` задачи. В JSON события `TaskStatusChanged` проверьте `task_id`, `status: "done"` и `version: 2` для первого изменения статуса.

Если проект уже запущен, отдельно поднять интерфейс можно командой `docker compose up -d kafka-ui`.

## Отладка в VS Code

Для отладки нужны расширение Go, Delve и Docker Desktop. Если Go-сервисы трекера уже запущены в Docker, остановите их командой `docker compose stop task-service academic-service stats-service`. Затем из корня проекта запустите инфраструктуру.

```powershell
docker compose up -d --wait task-db academic-db stats-db kafka redis kafka-ui
```

В VS Code выберите **Run and Debug → Tracker: all services** и нажмите F5. Для отладки отдельных сервисов в том же меню есть **Task Service**, **Academic Service** и **Stats Service**. Swagger каждого сервиса открывается по тому же пути `/docs/index.html` на порту для отладки из таблицы выше.

Локальные Go-сервисы используют тот же стенд PostgreSQL, Kafka и Redis. Если имена топиков переопределены в Compose через `.env`, передайте те же `KAFKA_TASK_TOPIC` и `KAFKA_ACADEMIC_TOPIC` в окружение VS Code.

## Архитектура

Три Go-сервиса находятся в каталогах [task](task/), [academic](academic/) и [stats](stats/). Каждый сервис собирается как отдельный Go-модуль. Его `main.go` читает `cfg`, открывает хранилище и передаёт приложение в `bootstrap.AppRun`. VS Code выбирает `config.yaml`, а Docker — `config.docker.yaml`. В обоих случаях путь передаётся через `configPath`, а `DATABASE_URL` поступает из окружения. Общий код PostgreSQL, Kafka, конфигурации и запуска лежит в библиотечном модуле [internal](internal/go.mod).

```text
task/ · academic/ · stats/
├── cmd/app/main.go
├── config/config.go
├── config.yaml
├── config.docker.yaml
├── Dockerfile
├── .dockerignore
├── go.mod
├── go.sum
└── internal/
    ├── bootstrap/    запуск и отдельные файлы инициализации
    ├── api/          обработчики gRPC
    ├── services/     правила приложения
    ├── pb/           сгенерированный код gRPC, HTTP-маршруты и Swagger
    ├── models/       модели сервиса
    └── storage/      PostgreSQL и Redis в stats
```

Исходные контракты лежат в [api/task_api](api/task_api/), [api/academic_api](api/academic_api/) и [api/stats_api](api/stats_api/). Генератор размещает серверы и нужные клиенты в `internal/pb` каждого сервиса. Для каждого сервиса генератор создаёт собственные HTTP-маршруты рядом с кодом gRPC и собственную спецификацию в `internal/pb/swagger`.

- **task-service** хранит профили и личные задачи. Свой HTTP-шлюз публикует операции профилей и задач. Привязки HTTP и gRPC объявлены в контрактах `.proto`.
- **academic-service** хранит предметы, записи на предметы, лабораторные, сдачи и оценки. По gRPC вызывает `TaskService.GetUser`, чтобы проверить роль профиля. Назначение создаётся для каждой пары «лабораторная и записанный студент», независимо от порядка записи и создания лабораторной.
- **stats-service** строит отчёты по собственной копии состояний задач и лабораторных. По gRPC получает сведения о профиле, предмете или лабораторной от сервиса, которому они принадлежат.
- **PostgreSQL** запускается в трёх контейнерах. У каждого собственный том, база и роль. `task-db` хранит профили и задачи в `task_db`, `academic-db` хранит учебный журнал в `academic_db`, `stats-db` хранит состояния для отчётов в `stats_db`. `DATABASE_URL` указывает на контейнер своего Go-сервиса. При запуске `NewPGStorage` вызывает `initTables`. Если в старой таблице профилей ещё нет столбца `role`, `task` добавляет его со значением `student`.
- **Kafka** передаёт личные задачи через `task.events`, а состояние назначений, сдач и оценок через `academic.events`. Оба сервиса сохраняют изменения и запись в outbox в одной транзакции. `stats-service` принимает только версии новее сохранённой и подтверждает Kafka offset после обработки. Изменения видны в отчёте после обработки сообщения.

При сборке приложения `stats` функция `bootstrap.InitProcessors` создаёт два процессора, а `bootstrap.InitConsumers` подключает их к потребителям Kafka. Потребитель читает JSON, процессор проверяет ключ и данные события и вызывает сервис статистики. При ошибке записи потребитель повторяет обработку. После успешной записи он подтверждает позицию в Kafka.

Брокеры и имена топиков задаются в секции `kafka` файлов `config.yaml`. Docker Compose задаёт одинаковые имена отправителям, потребителям и брокеру. Для переименования топиков при запуске через Compose укажите `KAFKA_TASK_TOPIC` и `KAFKA_ACADEMIC_TOPIC` в окружении или в `.env`.
- **Redis** кэширует счётчики личных задач по ключу `stats:{user_id}` на 60 секунд. При промахе или недоступности Redis сервис считает значения в PostgreSQL. После обработки события о личной задаче сервис удаляет ключ. Отчёты по лабораторным читаются из PostgreSQL.
- **Zap** пишет структурированные JSON-логи в stdout. Интерцептор фиксирует gRPC-метод, код ответа и длительность. Фоновые обработчики фиксируют ID события и задачи.

Сообщение в `task.events` содержит `event_id`, `type`, `task_id`, `user_id`, `status` и `version`. В `academic.events` передаётся состояние назначения, включая статус, оценку и версию. Возможен повтор при сбое между отправкой сообщения и отметкой в outbox. Проверка версии защищает проекцию от повторного применения.

Настройки Compose рассчитаны на локальную демонстрацию. Три HTTP-шлюза, PostgreSQL, Kafka и Redis доступны с хоста через loopback. Запросы передают ID действующего профиля явно. Сервис проверяет роль и владельца предмета. Вход по паролю или токену в этом учебном стенде отсутствует.

## HTTP API

Адрес выбирается по колонке gRPC. `TaskService` принимает HTTP-запросы на `8080`, `AcademicService` на `8081`, `StatsService` на `8082`.

| Метод и путь | gRPC | Вход | Успешный ответ |
|---|---|---|---|
| `POST /users` | `TaskService.CreateUser` | JSON `{"name":"Student","role":"student"}`, роль по умолчанию `student` | 201, профиль |
| `GET /users` | `TaskService.ListUsers` | — | 200, `{"users":[...]}` |
| `GET /users/{id}` | `TaskService.GetUser` | ID в пути | 200, профиль |
| `POST /tasks` | `TaskService.CreateTask` | JSON `{"user_id":"…","title":"Read Go arrays"}` | 201, задача со статусом `todo` |
| `GET /tasks?user_id=…&status=…` | `TaskService.ListTasks` | ID пользователя, необязательный статус | 200, `{"tasks":[...]}` |
| `GET /tasks/{id}` | `TaskService.GetTask` | ID в пути | 200, задача |
| `PATCH /tasks/{id}/status` | `TaskService.UpdateTaskStatus` | ID в пути, JSON `{"status":"done"}` | 200, задача с новым статусом |
| `GET /users/{id}/stats` | `StatsService.GetUserStats` | ID в пути | 200, профиль и прогресс |

Профиль содержит `id`, `name` и `role`. Задача содержит `id`, `user_id`, `title`, `status` и `version`. Статистика личных задач содержит `user`, `total`, `done` и `percent`. Имена полей в JSON записаны в snake_case. ProtoJSON сериализует `int64` строками, например `"total":"2"`. Ошибки валидации возвращают HTTP 400, отсутствующая запись — 404.

| Метод и путь | gRPC | Что делает |
|---|---|---|
| `POST /courses` | `AcademicService.CreateCourse` | Создаёт предмет по `teacher_id` и `title`. |
| `GET /courses` | `AcademicService.ListCourses` | Показывает предметы, поддерживает фильтр `student_id`. |
| `GET /courses/{id}` | `AcademicService.GetCourse` | Возвращает предмет по ID. |
| `PUT /courses/{course_id}/students/{student_id}` | `AcademicService.EnrollStudent` | Записывает студента по запросу владельца предмета. В теле передаётся `teacher_id`. |
| `POST /courses/{course_id}/labs` | `AcademicService.CreateLab` | Добавляет лабораторную. В теле передаются `teacher_id` и `title`. |
| `GET /courses/{course_id}/labs` | `AcademicService.ListLabs` | Возвращает список лабораторных по предмету. |
| `GET /labs/{id}` | `AcademicService.GetLab` | Возвращает лабораторную по ID. |
| `PUT /labs/{lab_id}/students/{student_id}/submission` | `AcademicService.SubmitLab` | Отмечает назначенную работу сданной. |
| `PUT /labs/{lab_id}/students/{student_id}/grade` | `AcademicService.GradeLab` | Сохраняет оценку после сдачи. В теле передаются `teacher_id` и `grade`. |
| `GET /students/{id}/stats` | `StatsService.GetStudentStats` | Показывает работы и оценки студента. |
| `GET /courses/{id}/stats` | `StatsService.GetCourseStats` | Считает сдачи по всем назначениям предмета. |
| `GET /labs/{id}/stats` | `StatsService.GetLabStats` | Показывает статусы студентов и оценки по лабораторной. |

В академических отчётах `total` — число назначенных работ, `submitted` включает сданные и уже оценённые работы, `graded` содержит число оценённых. `average_grade` появляется после первой оценки. `works` перечисляет работы со статусами `assigned`, `submitted` и `graded`.

## Как показать базы в терминале VS Code

У каждого контейнера PostgreSQL собственный именованный том. Go-сервисы создают таблицы при запуске в своём `internal/storage/pgstorage/pgstorage.go`.

| Контейнер | База | Роль | Порт на хосте |
| --- | --- | --- | --- |
| `task-db` | `task_db` | `task_app` | `15432` |
| `academic-db` | `academic_db` | `academic_app` | `15433` |
| `stats-db` | `stats_db` | `stats_app` | `15434` |

После запуска демосценариев выполни команды из PowerShell.

```powershell
docker compose exec task-db psql -U task_app -d task_db -c 'SELECT id, title, status, version FROM tasks;'
docker compose exec academic-db psql -U academic_app -d academic_db -c 'SELECT id, status, grade FROM lab_works;'
docker compose exec stats-db psql -U stats_app -d stats_db -c 'SELECT task_id, status, version FROM task_state;'
docker compose exec stats-db psql -U stats_app -d stats_db -c 'SELECT id, status, grade FROM lab_work_state;'
```

Сравни идентификаторы задач между `task_db` и `stats_db`, а лабораторных работ между `academic_db` и `stats_db`. Версии и оценки в `stats_db` обновляются после обработки событий Kafka.


## Что открыть преподавателю

В VS Code нажми **Ctrl+P**, введи путь из таблиц ниже и нажми **Enter**. Сочетание **Ctrl+F** найдёт имя метода. **Ctrl+Shift+F** ищет его во всём проекте. С настроенным расширением Go клавиша **F12** переходит к определению, **Shift+F12** показывает обращения к выбранному символу.

1. Покажи `docker-compose.yaml` и `docker compose ps -a`. Назови три процесса Go и порт HTTP.
2. Запусти личное демо. Открой `api/task_api/task.proto` на `rpc UpdateTaskStatus`, затем `task/internal/storage/pgstorage/update.go` на `UpdateTaskStatus`. Покажи, что возвращает PATCH и когда фиксируется запись в outbox.
3. Открой `stats/internal/storage/pgstorage/update.go` на `ApplyTaskEvent`. Свяжи проверку версии с одинаковым `event_id` в логах отправителя и потребителя. В `stats/internal/services/statsService/get_user_stats.go` покажи вычисление процента и лог `cache_hit`.
4. Запусти академическое демо. В `academic/internal/storage/pgstorage/add.go` покажи `assignWorks` и `ChangeWork` в `academic/internal/storage/pgstorage/update.go`, а в `stats/internal/services/statsService/academic_stats.go` — расчёт отчёта `labReport`. Покажи в PostgreSQL одну и ту же оценку у владельца данных и в отчётной базе.

## Разбор файлов для защиты

### Запуск и сборка

| Файл | Как объяснить его на примере |
|---|---|
| [docker-compose.yaml](docker-compose.yaml) | Открой `task-db.volumes`, затем `task-service.environment`. Первое подключает постоянное хранилище, второе передаёт процессу адрес `task_db`. `depends_on` связывает старт с готовностью своей базы и Kafka. |
| [task/Dockerfile](task/Dockerfile) | Собирает `task/cmd/app`. Compose передаёт `task/` как контекст сервиса, а общий модуль `internal/` как дополнительный контекст сборки. |
| [task/cmd/app/main.go](task/cmd/app/main.go) | В `main` загружается `cfg`. Затем `main` создаёт хранилище и сервис задач. `AppRun` запускает gRPC на 50051, HTTP-шлюз на 8080 и отправителя outbox. |
| [academic/cmd/app/main.go](academic/cmd/app/main.go) | `main` открывает `academic_db`. `InitAcademicApp` подготавливает gRPC-клиент профилей и API журнала. `AppRun` запускает gRPC на 50053, HTTP-шлюз на 8081 и отправителя событий. |
| [stats/cmd/app/main.go](stats/cmd/app/main.go) | `main` открывает `stats_db` и Redis. `InitStatsApp` собирает gRPC-клиенты, процессоры и потребителей Kafka. `AppRun` запускает gRPC на 50052, HTTP-шлюз на 8082 и чтение двух топиков. |
| [internal/bootstrap/server.go](internal/bootstrap/server.go) | `ServiceLogger` настраивает логгер, а `NewRuntime` создаёт контекст остановки для сервера. `NewGRPCServer` записывает имя RPC, код ответа и длительность. Пул PostgreSQL открывает [internal/storage/pgstorage/pool.go](internal/storage/pgstorage/pool.go). |
| [task/go.mod](task/go.mod) | Каждый сервис задаёт имя модуля, версию Go и зависимости. Локальная ссылка `../internal` подключает общие пакеты. |
| [task/go.sum](task/go.sum) | Контрольные суммы модулей и их файлов `go.mod`. Go использует их при проверке скачанных зависимостей. |
| [task/.dockerignore](task/.dockerignore) | Исключает из контекста сборки Docker, например, `.env`, `.git` и локальные `.exe`. |
| [.gitignore](.gitignore) | Указывает Git пропускать локальные файлы вроде `.idea/`, `.env` и `bin/`. |
| [README.md](README.md) | Инструкция запуска, таблица HTTP-маршрутов и этот разбор для защиты. |

**Проверь себя.** Как Dockerfile подключает общий Go-модуль при сборке отдельного сервиса?

### Контракт API и генерация

| Файл | Как объяснить его на примере |
|---|---|
| [api/task_api/task.proto](api/task_api/task.proto) | Ручной контракт. Найди `rpc UpdateTaskStatus`: параметр имеет тип `UpdateTaskStatusRequest`, результат — `Task`. `google.api.http` связывает RPC с `PATCH /tasks/{id}/status`. Номера полей — идентификаторы при передаче protobuf. |
| [task/internal/pb/task_api/task.pb.go](task/internal/pb/task_api/task.pb.go) | Сгенерированные Go-типы сообщений. Найди `type UpdateTaskStatusRequest` и `GetStatus()` — так обработчик получает поле из запроса. |
| [task/internal/pb/task_api/task_grpc.pb.go](task/internal/pb/task_api/task_grpc.pb.go) | Сгенерированные клиенты, серверные интерфейсы и диспетчеризация RPC. Найди `TaskService_UpdateTaskStatus_FullMethodName` и `_TaskService_UpdateTaskStatus_Handler`: один задаёт имя вызова, другой передаёт запрос реализации. |
| [task/internal/pb/task_api/task.pb.gw.go](task/internal/pb/task_api/task.pb.gw.go) | Сгенерированные HTTP-маршруты. `request_TaskService_UpdateTaskStatus_0` читает JSON и `id` из URL, вызывает gRPC-клиент и передаёт его ответ шлюзу. |
| [scripts/generate.sh](scripts/generate.sh) | Вызывает `protoc` с четырьмя плагинами и путями поиска импортов. Используется после изменения `.proto`; готовые результаты лежат в `internal/pb/` каждого модуля. |
| [api/google/api/annotations.proto](api/google/api/annotations.proto) | Объявляет `google.api.http` как расширение параметров protobuf-метода. Благодаря этому компилятор понимает аннотацию над RPC. |
| [api/google/api/http.proto](api/google/api/http.proto) | Определяет тип `HttpRule` и его поля, в том числе `get`, `patch` и `body`. Именно такой объект задан у `UpdateTaskStatus`. |
| [api/google/REVISION](api/google/REVISION) | Фиксирует ревизию Google APIs, из которой взяты определения. |
| [api/google/LICENSE](api/google/LICENSE) | Лицензия Apache 2.0 для этих сторонних файлов. |

**Проверь себя.** Если поменять HTTP-путь, в каком файле ты сделаешь правку и чем обновишь Go-код?

### HTTP, gRPC и ошибки

| Файл | Как объяснить его на примере |
|---|---|
| [internal/bootstrap/gateway.go](internal/bootstrap/gateway.go) | Каждый сервис передаёт `NewHTTPServer` свой gRPC-адрес, функцию регистрации своих HTTP-маршрутов и свою спецификацию. Общий код настраивает JSON и выдаёт HTTP 201 через `createdStatus`. |
| [task/internal/api/task_service_api/tasks.go](task/internal/api/task_service_api/tasks.go) | `TaskServiceAPI.UpdateTaskStatus` получает protobuf-запрос, передаёт ID и статус в `taskService.TaskService` и возвращает protobuf-задачу. `rpcError` из `task_api.go` переводит ошибку ввода в `InvalidArgument`, отсутствие задачи — в `NotFound`. |
| [academic/internal/api/academic_service_api/labs.go](academic/internal/api/academic_service_api/labs.go) | `AcademicServiceAPI` принимает запросы журнала. Например, `GradeLab` достаёт ID и оценку, вызывает прикладной сервис и формирует `LabWork`. `rpcError` переводит в том числе отказ в правах и попытку оценить работу до сдачи. |
| [stats/internal/api/stats_service_api/get_user_stats.go](stats/internal/api/stats_service_api/get_user_stats.go) | `GetUserStats` передаёт ID в сервис и преобразует отчёт в protobuf. Клиент профилей находится в [stats/internal/clients/profile.go](stats/internal/clients/profile.go). |
| [stats/internal/api/stats_service_api/academic_stats.go](stats/internal/api/stats_service_api/academic_stats.go) | HTTP/gRPC-обработчики передают ID в сервис и преобразуют полученный отчёт в protobuf. Проверка роли и расчёт отчёта находятся в [stats/internal/services/statsService/academic_stats.go](stats/internal/services/statsService/academic_stats.go). |
| [internal/validation/input.go](internal/validation/input.go) | `ParseID` принимает строку и возвращает нормализованный ненулевой UUID или ошибку. `RequiredText` удаляет краевые пробелы, проверяет текст и ограничение длины в символах. |

**Проверь себя.** Каким путём неправильный статус из HTTP-запроса превращается в HTTP 400?

### Личные задачи и доставка событий

| Файл | Как объяснить его на примере |
|---|---|
| [task/internal/models/models.go](task/internal/models/models.go) | Внутренние модели пользователя и задачи, роли, статусы и ошибки. `Task.Version` обозначает версию задачи. Контракты Kafka описаны в [internal/models/events.go](internal/models/events.go). |
| [task/internal/services/taskService/tasks.go](task/internal/services/taskService/tasks.go) | `CreateTask` проверяет ID и заголовок, создаёт задачу `todo` версии 1. `UpdateTaskStatus` проверяет ID и статус. Правила ролей и статусов лежат в [task/internal/services/taskService/validate.go](task/internal/services/taskService/validate.go). |
| [task/internal/storage/pgstorage/update.go](task/internal/storage/pgstorage/update.go) | `UpdateTaskStatus` блокирует строку `FOR UPDATE`, меняет статус, увеличивает версию и вызывает `appendEvent` внутри `pgx.BeginFunc`. Ошибка откатывает обе записи. Повтор того же статуса возвращает задачу без нового события. |
| [task/internal/storage/pgstorage/outbox.go](task/internal/storage/pgstorage/outbox.go) | `Outbox` задаёт запрос к `task_db.outbox`. `published_at IS NULL` находит ожидающие события, `ORDER BY position LIMIT 1` выбирает следующее. |
| [internal/producer/outbox.go](internal/producer/outbox.go) | `publishNext` передаёт событие в Kafka через `WriteMessages`. Блокировка строки и отметка `published_at` находятся в [internal/storage/pgstorage/outbox.go](internal/storage/pgstorage/outbox.go). |
| [scripts/demo.ps1](scripts/demo.ps1) | `Invoke-Tracker` посылает HTTP-запросы. Скрипт создаёт две задачи, завершает одну, опрашивает статистику до 50% и повторяет GET для проверки кэша по логам. |

**Проверь себя.** Зачем в одной транзакции писать и в `tasks`, и в `outbox`?

### Журнал лабораторных

| Файл | Как объяснить его на примере |
|---|---|
| [academic/internal/models/models.go](academic/internal/models/models.go) | `Course` описывает предмет, `Lab` — лабораторную, `Work` — работу конкретного студента. У одной лабораторной может быть много `Work`. `Grade` имеет тип указателя, чтобы представить отсутствие оценки. |
| [academic/internal/services/academicService/courses.go](academic/internal/services/academicService/courses.go) и [academic/internal/services/academicService/labs.go](academic/internal/services/academicService/labs.go) | `CreateCourse` проверяет роль преподавателя. `EnrollStudent` проверяет роль студента. `GradeLab` проверяет ID и диапазон балла 2–5. |
| [academic/internal/storage/pgstorage/add.go](academic/internal/storage/pgstorage/add.go) и [academic/internal/storage/pgstorage/update.go](academic/internal/storage/pgstorage/update.go) | `AddLab` и `EnrollStudent` вызывают `assignWorks`. `ChangeWork` фиксирует сдачу или оценку и сохраняет событие в одной транзакции. |
| [scripts/demo-academic.ps1](scripts/demo-academic.ps1) | Создаёт профили, предмет, две лабораторные, сдачи и оценки. `Assert-RequestError` проверяет ошибки, `Wait-Report` ждёт нужные числа. Четыре назначения дают три сдачи и две оценки, 5 и 4. |

**Проверь себя.** Если преподаватель попробует поставить 5 до сдачи, какие две функции пройдёт запрос и где он остановится?

### Статистика и Redis

| Файл | Как объяснить его на примере |
|---|---|
| [stats/internal/models/models.go](stats/internal/models/models.go) | `Counts` содержит `Total` и `Done`. Модель и проверка событий задач лежат в [internal/models/events.go](internal/models/events.go). |
| [stats/internal/consumer/consume.go](stats/internal/consumer/consume.go) | `Consumer.Consume` читает события задач или лабораторных, разбирает JSON и передаёт событие соответствующему процессору. Ошибка применения ведёт к повтору. `CommitMessages` подтверждает позицию после обработки. Повреждённое сообщение возвращает ошибку. |
| [stats/internal/storage/pgstorage/update.go](stats/internal/storage/pgstorage/update.go) | `ApplyTaskEvent` вставляет состояние или обновляет его при большей входящей версии. `Counts` из `get.go` считает строки пользователя и строки `done` в `task_state`. |
| [stats/internal/storage/redisstorage/counts.go](stats/internal/storage/redisstorage/counts.go) | `GetCounts` возвращает счётчики, признак попадания и ошибку. `SetCounts` пишет JSON с TTL по ключу `stats:<user_id>`, `DeleteCounts` сбрасывает ключ. |
| [stats/internal/services/statsService/get_user_stats.go](stats/internal/services/statsService/get_user_stats.go) и [stats/internal/services/statsService/events.go](stats/internal/services/statsService/events.go) | `GetUserStats` читает Redis и вычисляет процент. `HandleTaskEvent` обновляет проекцию и удаляет старый ключ. Блокировка `cacheMu` согласует чтение и обновление кэша. |
| [stats/internal/services/statsService/academic_stats.go](stats/internal/services/statsService/academic_stats.go) | Сервис читает работы через `ListLabWorks` и считает отчёт. В `submitted` входят оценённые работы, а средний балл учитывает только выставленные оценки. |

**Проверь себя.** Почему после успешного PATCH отчёт иногда ещё показывает предыдущее значение?

### Создание баз и таблиц

| Файл | Как объяснить его на примере |
|---|---|
| [docker-compose.yaml](docker-compose.yaml) | Контейнеры `task-db`, `academic-db`, `stats-db` создают базы и роли из `POSTGRES_DB` и `POSTGRES_USER` при первом запуске. |
| [task/internal/storage/pgstorage/pgstorage.go](task/internal/storage/pgstorage/pgstorage.go) | `initTables` создаёт `users`, `tasks` и `outbox`. Для старой схемы добавляет `users.role` со значением `student`. |
| [academic/internal/storage/pgstorage/pgstorage.go](academic/internal/storage/pgstorage/pgstorage.go) | `initTables` создаёт `courses`, `enrollments`, `labs`, `lab_works` и `outbox`. Ограничения связывают оценку со статусом `graded`. |
| [stats/internal/storage/pgstorage/pgstorage.go](stats/internal/storage/pgstorage/pgstorage.go) | `initTables` создаёт `task_state` и `lab_work_state` с индексами для отчётов. |

**Проверь себя.** Почему после `docker compose down` и нового запуска видны те же задачи?

### Как ответить про конкретную строку

Возьми `WHERE task_state.version < EXCLUDED.version` из `stats/internal/storage/pgstorage/update.go`. Кто сюда приходит? Потребитель Kafka через `HandleTaskEvent`. Что сравниваем? Слева версия уже сохранённой задачи, справа версия из входящего события. Что произойдёт при повторе версии 2? Условие `2 < 2` ложно, поэтому PostgreSQL оставит строку прежней. Так можно разобрать другую строку по четырём вопросам: кто её вызывает, какие значения сюда пришли, что изменится, что случится при ошибке или повторе.

| Строка или выражение | Пример ответа |
|---|---|
| `func (r *PostgresRepository) UpdateTaskStatus(...)` | Это метод репозитория. Через получатель `r` он получает пул соединений. Сервис передаёт контекст, ID и новый статус, а в ответ получает задачу или ошибку. |
| `if err != nil { return … }` | Предыдущая операция завершилась ошибкой. Посмотри, кто получает эту ошибку следующим: например, транспорт переводит отсутствие задачи в gRPC `NotFound`, а Gateway возвращает HTTP 404. |
| `defer taskStorage.Close()` | В `task/cmd/app/main.go` эта строка закрывает пул PostgreSQL при выходе из `main`, включая остановку сервиса и панику при запуске. |
| `ctx, cancel := context.WithTimeout(...)` | Контекст передаёт срок ожидания вниз по цепочке вызовов. `defer cancel()` освобождает связанные ресурсы при выходе из функции. |
| `WHERE id = $1::text::uuid FOR UPDATE` | `$1` — параметр запроса. PostgreSQL приводит ID к UUID и блокирует выбранную строку для обновления до конца транзакции. |
| `if rabota.Grade != nil` | У этой работы есть оценка. Только тогда она входит в число оценённых и в сумму для среднего балла. |
| `CommitMessages(ctx, message)` | Потребитель сообщает Kafka, до какой позиции дошла обработка. Если процесс остановится до подтверждения, сообщение может прийти ещё раз. |

**Проверь себя.** Найди в `ChangeWork` выражение `rabota.Version++`. Когда выполнение доходит до него, а когда метод возвращается раньше?

## Go-тесты и покрытие

### Модульные тесты

Тесты лежат рядом с кодом `taskService`, `academicService` и `statsService`. Файлы `*_service_test.go` создают сервис и его моки перед каждым сценарием через `SetupTest`. Остальные `*_test.go` проверяют конкретные операции. Эти проверки запускаются без Docker.

```powershell
go -C task test -cover -v ./internal/services/taskService
go -C academic test -cover -v ./internal/services/academicService
go -C stats test -cover -v ./internal/services/statsService
```

Если изменился интерфейс зависимости, установите [Mockery](https://vektra.github.io/mockery/v3/installation/) командой `go install github.com/vektra/mockery/v3@v3.8.0`. Затем в папке соответствующего модуля пересоздайте `mocks/mocks.go` с Go 1.25.

```powershell
$env:GOTOOLCHAIN = 'go1.25.0'
mockery --config .mockery.yaml
```

### Сквозные тесты

Из корня проекта в PowerShell при запущенном Docker Desktop выполните

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File ./scripts/test-coverage.ps1
```

В среде с GNU Make ту же проверку запускает `make cov`. Скрипт поднимает отдельный Compose-проект с тестовыми PostgreSQL, Kafka и Redis, выполняет Go-тесты и собирает счётчики процессов трёх сервисов. После прогона он удаляет ресурсы этого Compose-проекта.

[Сценарии](task/integration/tracker_test.go) проверяют профиль и задачи, сдачу и оценку лабораторных, отчёты после доставки событий Kafka и Swagger. Строка `Total` показывает долю выполненных операторов рукописного Go-кода в `task`, `academic`, `stats` и `internal`. Сгенерированные Go-пакеты protobuf и gRPC Gateway показаны строкой `Generated`. Если `Total` ниже 60%, скрипт завершается с ошибкой.

Чтобы проверить уже поднятый тестовый стенд, выполните

```powershell
$env:TRACKER_TEST_TASK_URL = 'http://127.0.0.1:8080'
$env:TRACKER_TEST_ACADEMIC_URL = 'http://127.0.0.1:8081'
$env:TRACKER_TEST_STATS_URL = 'http://127.0.0.1:8082'
go -C task test -count=1 -v ./integration
```

Тесты создают записи через API. При обычном `go -C task test ./...` без указанных переменных интеграционные сценарии пропускаются.

## Генерация после изменения API

Сгенерированные файлы включены в проект. Чтобы обновить их, установите `protoc` и плагины ниже. Добавьте в `PATH` папку с `protoc` и каталог `GOBIN` либо `GOPATH/bin` с плагинами.

```powershell
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.27.3
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.27.3
```

Из корня проекта в Git Bash выполните `bash ./scripts/generate.sh`. В среде с GNU Make можно запустить `make generate-api`.

Файлы Google API для компиляции лежат в `api/google` вместе с лицензией и номером ревизии.

- [gRPC-Gateway: правила привязки HTTP](https://grpc-ecosystem.github.io/grpc-gateway/docs/tutorials/adding_annotations/)
- [Apache Kafka: пример одиночного брокера](https://github.com/apache/kafka/blob/3.9.1/docker/examples/docker-compose-files/single-node/plaintext/docker-compose.yml)
- [Docker Compose: порядок запуска](https://docs.docker.com/compose/how-tos/startup-order/)
