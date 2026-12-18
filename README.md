# Бэкенд: требования

Эта папка — зона бэкенд-разработчика. Стек не зафиксирован (вопрос № 12). Всё, что нужно, чтобы подключиться без переделок, уже лежит в репозитории:

| Что | Где |
|---|---|
| Контракт API (единственный источник правды) | [`contracts/openapi.yaml`](../contracts/openapi.yaml) |
| Формат сообщений от шлюзов (MQTT) | [`contracts/uplink/*.schema.json`](../contracts/uplink/), примеры — `contracts/uplink/examples/` |
| Цепочка данных, метрики, качество значений | [`docs/02-data-flow.md`](../docs/02-data-flow.md) |
| Сущности и связи | [`docs/03-domain-model.md`](../docs/03-domain-model.md) |
| Статусы, тревоги, уставки, гистерезис | [`docs/04-rules.md`](../docs/04-rules.md) |
| Расход, прогноз, обнаружение заправок, заявки | [`docs/05-forecast-refills.md`](../docs/05-forecast-refills.md) |
| Эталонная реализация правил с тестами (TypeScript, без зависимостей) | [`packages/domain`](../packages/domain/) |
| Архитектурные решения (предложены, ждут согласования) | [`docs/adr/`](../docs/adr/) |

Если бэкенд будет на Node.js, `@tg/domain` можно импортировать напрямую. На другом стеке — портировать функции по тестам `packages/domain/test` как спецификации.

## 1. API

- Реализовать все методы `contracts/openapi.yaml`, префикс `/api/v1`.
- Ошибки — RFC 9457 Problem Details (`application/problem+json`), типы ошибок — в описании схемы `Problem`.
- Права — по расширению `x-roles` у каждого метода. **Клиент получает только объекты своей организации**: фильтрация на сервере во всех методах, включая отчёты, тревоги, заявки, графики. Чужой объект для клиента — `404`.
- Время — UTC (ISO 8601 с `Z`). Сутки в отчёте по расходу — по часовому поясу объекта.
- Для проверки соответствия контракту можно использовать валидацию ответов по `openapi.yaml` в тестах (например, Schemathesis или аналог).

## 2. Приём данных от шлюзов

- Брокер MQTT на сервере с TLS. У каждого шлюза свой логин (равен `gatewayId`) и пароль или клиентский сертификат; ACL: шлюз пишет только в `tg/v1/{gatewayId}/#`. Пример конфигурации ACL — `infra/mosquitto/cloud/`.
- Подписка на `tg/v1/+/telemetry`, `tg/v1/+/status`, `tg/v1/+/event` (QoS 1).
- Каждое сообщение проверяется JSON-схемой; невалидные — в журнал с причиной, не в базу.
- `gw` в сообщении должен совпадать с `gatewayId` в топике и с логином клиента MQTT.
- Сопоставление `gw + dev` → резервуар или датчик давления — по настройкам объекта (`Tank.dev`, `PressureSensor.dev`).
- **Дедупликация**: по `(gw, seq)` для сообщений и по `(gw, dev, m, ts)` для измерений. Повторная отправка той же пачки после обрыва связи — норма (доставка «хотя бы один раз»).
- `backfill: true` — архив после обрыва связи: сохранить так же, как обычные данные; на статус «нет связи» не влияет.
- **«Нет связи»** — по времени **получения** последнего сообщения любого топика шлюза, не по `ts` в данных (ADR 0010). Last Will (`status` с `online: false`) включает «нет связи» сразу.
- `on_battery = 1` → статус «нет электросети»; событие `power_lost` — немедленное.
- Настроечные метрики (`capacity_m3`, `calibration_type`, `height_m`) обновляют `Tank.deviceCapacityM3`, `calibrationType`, `heightM`.

## 3. Вычисления

| Что | Когда | Эталон |
|---|---|---|
| Статус объекта | при приёме данных и по таймеру (для «нет связи»), например раз в 30 с | `computeSiteStatus` |
| Тревоги (задержка, гистерезис, жизненный цикл) | при приёме значений по порядку `ts` | `stepThreshold`, `applyConditionChange` |
| Обнаружение заправок | при приёме или по таймеру по последним часам ряда `volume_m3` | `detectRefills`, `groupSiteRefills` |
| Закрытие заявки по заправке | после обнаружения завершённой заправки | `matchRefillToRequest` |
| Расход и прогноз | по таймеру (например, раз в 10 мин) с кэшем | `computeConsumption`, `computeDaysLeft` |
| Уведомления администраторам | при создании заявки | — |

Значения с качеством, отличным от `ok`, в расчётах не участвуют.

## 4. Хранилище (предложение, ADR 0006)

PostgreSQL + TimescaleDB. Набросок схемы:

```sql
CREATE TABLE organizations (
  id text PRIMARY KEY,
  name text NOT NULL,
  type text NOT NULL CHECK (type IN ('owner', 'client')),
  contact_phone text
);

CREATE TABLE users (
  id text PRIMARY KEY,
  login text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  full_name text NOT NULL,
  phone text,
  role text NOT NULL CHECK (role IN ('admin', 'client')),
  organization_id text NOT NULL REFERENCES organizations (id),
  is_active boolean NOT NULL DEFAULT true
);

CREATE TABLE sites (
  id text PRIMARY KEY,
  name text NOT NULL,
  address text NOT NULL,
  client_id text NOT NULL REFERENCES organizations (id),
  timezone text NOT NULL DEFAULT 'Asia/Vladivostok',
  trans_gaz_phone text NOT NULL,
  settings jsonb NOT NULL
);

CREATE TABLE gateways (
  gateway_id text PRIMARY KEY,
  site_id text UNIQUE REFERENCES sites (id),
  last_seen_at timestamptz,          -- время получения последнего сообщения
  last_status jsonb
);

CREATE TABLE tanks (
  id text PRIMARY KEY,
  site_id text NOT NULL REFERENCES sites (id),
  name text NOT NULL,
  dev text NOT NULL,
  line_address int NOT NULL,
  device_capacity_m3 double precision,
  capacity_override_m3 double precision,
  calibration_type int,
  height_m double precision,
  setpoints jsonb NOT NULL,
  UNIQUE (site_id, dev)
);

-- pressure_sensors — аналогично tanks, плюс device_unit

CREATE TABLE measurements (
  ts timestamptz NOT NULL,
  site_id text NOT NULL,
  dev text NOT NULL,
  metric text NOT NULL,
  value double precision,
  quality text NOT NULL,
  received_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (site_id, dev, metric, ts)  -- дедупликация: INSERT ... ON CONFLICT DO NOTHING
);
SELECT create_hypertable('measurements', by_range('ts', INTERVAL '7 days'));

CREATE TABLE uplink_messages (
  gateway_id text NOT NULL,
  seq bigint NOT NULL,
  received_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (gateway_id, seq)
);

CREATE MATERIALIZED VIEW measurements_1h WITH (timescaledb.continuous) AS
SELECT time_bucket(INTERVAL '1 hour', ts) AS bucket, site_id, dev, metric,
       avg(value) AS avg, min(value) AS min, max(value) AS max, count(*) AS count
FROM measurements
WHERE quality = 'ok'
GROUP BY bucket, site_id, dev, metric;

-- alarms, refill_requests, refill_events, site_events, notifications — по docs/03-domain-model.md
```

Хранение: архив не меньше 1 года. Например, сырые данные — 90 дней со сжатием, часовые агрегаты — от 1 года.

## 5. Безопасность

- Пароли — только хеш (argon2id или bcrypt). Ограничение частоты попыток входа (ответ `429`).
- Сессия в cookie `HttpOnly`, `Secure`, `SameSite=Lax`; для изменяющих запросов — проверка `Origin`. Если выбран JWT — описать в ADR и поменять `securitySchemes` в контракте.
- Журнал действий пользователей: квитирование тревог, действия с заявками, изменение настроек.
- Секреты (пароли базы, брокера) — только из переменных окружения.
- Выдача и отзыв учётных данных шлюзов для брокера MQTT; в v1 можно вручную.

## 6. Как проверить без оборудования

```bash
pnpm install
cp .env.example .env
pnpm infra:up            # брокеры MQTT в Docker (или без Docker: pnpm broker:dev)
pnpm infra:up:db         # TimescaleDB (профиль db), если нужна база из репозитория

# Поток данных как от реального шлюза «Западная, 14»:
pnpm sim --site zapadnaya-14 --mode uplink --scenario normal --speed 1
# 10 объектов в разных состояниях, ускорение ×60:
pnpm sim --mode uplink --scenario multi-site --speed 60
# Сценарии: normal, low-level, refill, overfill, pressure-high, pressure-low, sensor-fault, link-loss, power-loss, multi-site
# Архив за 30 дней для загрузки в базу (каждая строка — сообщение telemetry):
pnpm sim --site zapadnaya-14 --history 30d --out history.ndjson
```

Подписаться на всё, что шлёт симулятор: `mosquitto_sub -h localhost -p 1883 -u backend -P backend-dev-password -t 'tg/v1/#' -v`.

Статус «нет связи» проверяется сценарием `link-loss` со скоростью `--speed 1`: при ускорении 10 минут тишины длятся 10 секунд.

## 7. Переключение фронтенда на настоящий бэкенд

```bash
cd apps/web
VITE_API_MODE=real VITE_API_URL=http://localhost:8080 pnpm dev
```

Vite проксирует `/api` на `VITE_API_URL`, поэтому cookie сессии работает как на одном домене.

Готово к переключению, когда:

- [ ] работают `POST /auth/login`, `GET /auth/me`, `POST /auth/logout`;
- [ ] `GET /counters`, `GET /sites`, `GET /sites/{id}` отдают данные в формате контракта;
- [ ] `GET /sites/{id}/timeseries` и `/events` работают на данных симулятора;
- [ ] заявки: создание, принятие, отмена, автоматическое закрытие по заправке (сценарий `refill`);
- [ ] тревоги: срабатывание по сценариям `low-level`, `pressure-high`, квитирование с комментарием;
- [ ] клиент не видит чужие объекты ни в одном методе;
- [ ] отчёты `/reports/refills` и `/reports/consumption`.

## 8. Открытые вопросы к бэкенду

№ 11 (MQTT или HTTPS), № 12 (стек, аутентификация, формат идентификаторов), № 13 (файлы отчётов на фронте или на сервере) — в [`docs/open-questions.md`](../docs/open-questions.md).
