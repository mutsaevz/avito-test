[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/xR-tWBKa)

# Сервис бронирования переговорок

HTTP API по спецификации [`api.yaml`](api.yaml): переговорки, расписания, слоты, брони, JWT через `/dummyLogin`, PostgreSQL, Docker Compose.

## Ограничения по сроку

Уложиться во все формулировки задания **не удалось из‑за дедлайна**: приоритет отдан **основному функционалу** (бизнес‑сценарии, тесты, покрытие, compose, документация API). Ниже перечислено, что **сознательно упрощено или не сделано** — чтобы проверяющему не пришлось искать это по коду.

**Не реализовано (доп. задание из ТЗ):**

- **`/register` и `/login`** с пользователями в БД — эндпоинты отвечают **501**; для проверки сценариев используется обязательный **`/dummyLogin`** с фиксированными UUID для ролей admin/user.

**Из дополнительных пунктов не сделано или сделано не в том виде, как в ТЗ:**

- **Кодогенерация Swagger** из аннотаций (например, swaggo) — вместо этого отдаётся тот же **`api.yaml`** и **Swagger UI** на `/docs` (статическая спека, без генерации из Go‑комментариев).
- **CI в GitHub Actions** и **бейджи** в шапке README.
- **Нагрузочное тестирование** и отчёт по нему.
- **Конфиг линтера** (`.golangci.yml` и т.п.) в репозитории.
- **Внешний «Conference Service»** с моком и проработкой сбоев — при `createConferenceLink: true` подставляется **тестовая ссылка** без HTTP‑вызова и отдельного описания сценариев отказа.

**Сделано из доп. блока:**

- **`Makefile`**: `make up`, `make down`, `make test`, `make seed` и др. (см. `make help`). Команды выполняйте **из корня репозитория**, где лежат `go.mod` и `docker-compose.yaml`.

Если что‑то из списка критично для оценки — готов дообсудить или доработать отдельно.

---

## Архитектура (три слоя)

1. **Транспорт** — `internal/transport/http`: Chi, JWT‑middleware, ответы в духе OpenAPI, `GET /_info` → 200.
2. **Сервис** — `internal/service`: роли, «одно расписание на комнату», слоты 30 минут, бронь/отмена, идемпотентная отмена.
3. **Репозиторий** — `internal/repository/postgres`: pgx, SQL под сценарии API.

Домен и чистые функции — **`internal/domain`** (в т.ч. стабильный UUID слота, интервалы по дню в UTC).

## Слоты и нагрузка

Слоты **не материализуются на годы вперёд** при создании расписания. На запрос списка слотов на дату: читается расписание → строятся 30‑минутные интервалы только за эти сутки (UTC) → для каждого интервала считается **детерминированный UUID v5** и выполняется **`INSERT ... ON CONFLICT DO NOTHING`** → в выдачу попадают свободные слоты (в т.ч. через `NOT EXISTS` по активной брони). Так соблюдаются **стабильные UUID в БД** и умеренный объём данных на горячем эндпоинте `/rooms/{roomId}/slots/list`.

## Запуск

```bash
docker compose up --build
# или: make up
```

API: **http://localhost:8080**, миграции применяются при старте приложения. Свой DSN для контейнера API можно задать через **`APP_DATABASE_URL`** (см. `docker-compose.yaml`).

Демо‑данные в БД (после `make up`):

```bash
make seed
```

## OpenAPI и Swagger UI

- Спека: http://localhost:8080/openapi.yaml  
- UI: http://localhost:8080/docs  

`/docs` тянет статику с CDN (`unpkg`); нужен доступ в интернет. В контейнере спека лежит в **`/app/api.yaml`** (`OPENAPI_PATH`); локально — файл **`api.yaml`** в корне при запуске из него.

## Docker и сеть

Если при сборке падает **`go mod download`** (`unexpected EOF`, таймаут) — чаще всего **сеть или прокси к `proxy.golang.org`**. В `Dockerfile` добавлены запасной **GOPROXY**, **повторы** загрузки и кэш BuildKit. Повторите сборку позже или с другой сетью/VPN.

## Тесты и покрытие

Юнит‑тесты и общее покрытие (**ориентир >40%** по проекту):

```bash
go test ./... -coverprofile=cov.out -covermode=atomic
go tool cover -func=cov.out
# или: make test / make test-cover
```

Интеграционные (нужен PostgreSQL, `DATABASE_URL` в формате `host=… user=…`):

```bash
make integration
# или вручную, см. Makefile / переменные POSTGRES_*
```

Сценарии: создание комнаты → расписание → бронь; отмена брони (`internal/integration`, build tag **`integration`**).

## Принятые решения по ТЗ

- **`/dummyLogin`**: фиксированные UUID — admin `aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa`, user `bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb`.
- **`DATABASE_URL`** в compose — строка **key=value** (libpq), хост БД внутри сети — `db`.
- Вопросы, на которые в ТЗ нет однозначного ответа, решались в пользу простоты и проверяемости тестами; детали — в коде и комментариях к миграциям.
# avito-test
# avito-test
# avito-test
# avito-test
# avito-test
# avito-test
