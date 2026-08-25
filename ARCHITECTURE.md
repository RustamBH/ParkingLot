# Parking MVP — Архитектура

## 📐 Общая диаграмма (Mermaid)

```mermaid
graph TB
    subgraph CLIENTS["📱 Клиенты"]
        A1[🚗 Камеры]
        A2[📱 Мобильное приложение]
        A3[🖥 Панель администратора]
    end

    subgrouth GATEWAY["🌐 API Gateway"]
        B1[Nginx :80]
        B2[SSL Termination]
        B3[Rate Limiting]
    end

    subgraph API["⚡ Parking API Go"]
        subgraph HANDLERS["HTTP Handlers"]
            C1[Entry Handler]
            C2[Exit Handler]
            C3[Nearby Handler]
            C4[History Handler]
        end

        subgraph USECASE["Use Cases"]
            D1[Entry UseCase]
            D2[Exit UseCase]
            D3[FindNearby UseCase]
            D4[CalculateCost]
        end

        subgraph REPOSITORIES["Repositories"]
            E1[Parking Repo]
            E2[Ticket Repo]
            E3[Rate Repo]
            E4[Event Repo]
            E5[Photo Repo]
        end
    end

    subgraph INFRASTRUCTURE["🔧 Инфраструктура"]
        F1[PostgreSQL 15 + PostGIS]
        F2[Redis 7]
        F3[Kafka 3.5]
    end

    subgraph DATA["💾 Данные"]
        G1[parking_zones]
        G2[tickets]
        G3[parking_rates]
        G4[events]
        G5[camera_photos]
    end

    subgraph KAFKA_TOPICS["📨 Kafka Topics"]
        H1[parking-events]
        H2[payment-events]
        H3[photo-events]
    end

    subgraph DEPLOY["☁️ Yandex Cloud Deploy"]
        I1[VM Instance]
        I2[Managed K8s]
        I3[ClickHouse Analytics]
    end

    %% Клиенты → API
    A1 --> B1
    A2 --> B1
    A3 --> B1

    %% Nginx → API
    B1 --> C1
    B1 --> C2
    B1 --> C3
    B1 --> C4

    %% Handlers → UseCases
    C1 --> D1
    C2 --> D2
    C3 --> D3
    C4 --> D4

    %% UseCases → Repositories
    D1 --> E1
    D1 --> E2
    D1 --> E4
    D1 --> E5
    D2 --> E2
    D2 --> E3
    D2 --> E4
    D3 --> E1
    D4 --> E3

    %% Repositories → DB
    E1 --> F1
    E2 --> F1
    E3 --> F1
    E4 --> F1
    E5 --> F1

    %% Repositories → Redis
    E1 -.-> F2
    E2 -.-> F2

    %% Kafka
    E4 --> H1
    H1 --> H2
    H1 --> H3

    %% Kafka → External
    H2 --> I3
    H3 --> A1

    %% Deploy
    I1 --> API
    I2 --> API
```

## 📦 Слои приложения (Clean Architecture)

```
┌──────────────────────────────────────────────────────────────┐
│                        CLIENTS                               │
│  🚗 Камеры  📱 Приложение  🖥 Панель админа  📡 IoT шлюзы   │
└────────────────────────────┬─────────────────────────────────┘
                             │ HTTPS
┌────────────────────────────▼─────────────────────────────────┐
│                    API GATEWAY (Nginx)                       │
│         SSL · Rate Limit · Load Balance · Gzip               │
└────────────────────────────┬─────────────────────────────────┘
                             │
┌────────────────────────────▼─────────────────────────────────┐
│                   HTTP HANDLERS                              │
│  POST /entry   POST /exit   GET /nearby   GET /history       │
└────────────────────────────┬─────────────────────────────────┘
                             │
┌────────────────────────────▼─────────────────────────────────┐
│                  USE CASES (Business Logic)                  │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────┐   │
│  │  Entry       │  │  Exit        │  │  FindNearby      │   │
│  │  - Check spots│  │  Calc cost   │  │  PostGIS query   │   │
│  │  - Create    │  │  - Update    │  │  - Radius search │   │
│  │    ticket    │  │    free spots│  └──────────────────┘   │
│  │  - Event     │  │  - Exit      │                         │
│  │  - Photo     │  │    ticket    │                         │
│  └──────────────┘  └──────────────┘                         │
│  ┌──────────────┐  ┌──────────────┐                         │
│  │  CalcCost    │  │  RateEngine  │                         │
│  │  - Minute    │  │  - Minute    │                         │
│  │  - Hourly    │  │  - Hourly    │                         │
│  │  - Daily     │  │  - Daily     │                         │
│  │  - Nightly   │  │  - Nightly   │                         │
│  └──────────────┘  └──────────────┘                         │
└────────────────────────────┬─────────────────────────────────┘
                             │
┌────────────────────────────▼─────────────────────────────────┐
│                  REPOSITORIES (Data Access)                  │
│  ┌─────────────┐┌────────────┐┌──────────┐┌──────────────┐  │
│  │ ParkingRepo ││ TicketRepo ││ RateRepo ││ EventRepo    │  │
│  └──────┬──────┘└─────┬──────┘└────┬─────┘└──────┬───────┘  │
│         │             │            │             │           │
│  ┌──────┴──────┐┌────┴─────┐      │             │           │
│  │ PhotoRepo   ││ Cache    │      │             │           │
│  │             ││ (Redis)  │      │             │           │
│  └─────────────┘└──────────┘      │             │           │
└───────────────────────────────────┼─────────────┼───────────┘
                                    │             │
┌───────────────────────────────────┼─────────────┼───────────┐
│                   INFRASTRUCTURE  │             │           │
│  ┌─────────────────────┐  ┌──────┴───┐  ┌─────┴──────┐    │
│  │ PostgreSQL 15       │  │  Redis   │  │   Kafka    │    │
│  │ + PostGIS (4326)    │  │  Cache   │  │  Events    │    │
│  │                     │  │          │  │            │    │
│  │ parking_zones       │  │ nearby   │  │ entry      │    │
│  │ tickets             │  │ rates    │  │ exit       │    │
│  │ parking_rates       │  │ tickets  │  │ payment    │    │
│  │ events              │  │ cache    │  │ photo      │    │
│  │ camera_photos       │  │          │  └────────────┘    │
│  └─────────────────────┘  └──────────┘                     │
└─────────────────────────────────────────────────────────────┘
```

## 🗄 Схема базы данных (PostgreSQL + PostGIS)

```
┌─────────────────────────────────────────────────────────────┐
│                    parking_zones                            │
│  ┌──────────┬────────────┬─────────┬─────────┬──────────┐  │
│  │ id (PK)  │ name       │ address │ latitude│longitude │  │
│  │ BIGSERIAL│ VARCHAR    │ TEXT    │ float8  │ float8   │  │
│  ├──────────┼────────────┼─────────┼─────────┼──────────┤  │
│  │ total_sp │ free_spots │ created │ updated │ geo_point│  │
│  │ INT      │ INT        │ TIMEST  │ TIMEST  │ GEOG4326 │  │
│  └──────────┴────────────┴─────────┴─────────┴──────────┘  │
│         Index: GIST on geography(ST_MakePoint(lon, lat))    │
└──────────────────────┬──────────────────────────────────────┘
                       │ 1:N
┌──────────────────────▼──────────────────────────────────────┐
│                      tickets                                │
│  ┌──────────┬────────────┬────────────┬──────────────────┐  │
│  │ id (PK)  │ number     │ parking_id │ plate_number     │  │
│  │ BIGSERIAL│ VARCHAR64  │ BIGINT FK  │ VARCHAR20        │  │
│  ├──────────┼────────────┼────────────┼──────────────────┤  │
│  │ entry_time│ exit_time │ rate_type │ total_cost       │  │
│  │ TIMESTAMPTZ│TIMESTAMPT│ VARCHAR20 │ DECIMAL10,2      │  │
│  ├──────────┼────────────┼────────────┼──────────────────┤  │
│  │ is_active│ photo_url │ created_at │ updated_at       │  │
│  │ BOOLEAN  │ TEXT       │ TIMESTAMPT │ TIMESTAMPT       │  │
│  └──────────┴────────────┴────────────┴──────────────────┘  │
│  Indexes: plate_number, parking_id, is_active, created_at   │
└──────────────────────┬──────────────────────────────────────┘
                       │ 1:N
┌──────────────────────▼──────────────────────────────────────┐
│                 parking_rates                               │
│  ┌──────────┬────────────┬────────────┬──────────────────┐  │
│  │ id (PK)  │ parking_id │ rate_type  │ rate_per_unit    │  │
│  │ BIGSERIAL│ BIGINT FK  │ VARCHAR20  │ DECIMAL10,2      │  │
│  ├──────────┼────────────┼────────────┼──────────────────┤  │
│  │ unit     │ is_active  │ created_at │ updated_at       │  │
│  │ VARCHAR20│ BOOLEAN    │ TIMESTAMPT │ TIMESTAMPT       │  │
│  └──────────┴────────────┴────────────┴──────────────────┘  │
│  rate_type: minute | hourly | daily | nightly               │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│                 camera_photos                               │
│  ┌──────────┬────────────┬────────────┬──────────────────┐  │
│  │ id (PK)  │ ticket_id  │ camera_id  │ photo_url        │  │
│  │ BIGSERIAL│ BIGINT FK  │ VARCHAR64  │ TEXT             │  │
│  ├──────────┼────────────┼────────────┼──────────────────┤  │
│  │ captured_at │ created_at                      │      │  │
│  │ TIMESTAMPT │ TIMESTAMPT                     │      │  │
│  └──────────┴────────────┴────────────┴──────────────────┘  │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│                      events                                 │
│  ┌──────────┬────────────┬───────────────────────────────┐  │
│  │ id (PK)  │ type       │ payload (JSONB)               │  │
│  │ BIGSERIAL│ VARCHAR20  │ JSONB                         │  │
│  ├──────────┼────────────┼───────────────────────────────┤  │
│  │ created_at                      │                      │  │
│  │ TIMESTAMPT                     │                      │  │
│  └──────────┴────────────┴───────────────────────────────┘  │
│  type: entry | exit | photo | payment                       │
└─────────────────────────────────────────────────────────────┘
```

## 🔄 Flow: Заезд на парковку

```
┌────────┐     ┌────────┐     ┌────────┐     ┌────────┐
│  Camera│     │  API   │     │  DB    │     │ Kafka  │
└────┬───┘     └────┬───┘     └────┬───┘     └───┬────┘
     │              │              │              │
     │ 1. Photo     │              │              │
     │ ──────────►  │              │              │
     │              │              │              │
     │              │ 2. POST /entry              │
     │              │    {plate, parking_id}      │
     │              │ ──────────►                  │
     │              │              │              │
     │              │ 3. Check spots    │          │
     │              │ ───────────────► │          │
     │              │              │              │
     │              │ 4. Create ticket      │     │
     │              │ ◄─────────────── │     │
     │              │              │              │
     │              │ 5. Update free_spots      │
     │              │ ───────────────► │          │
     │              │              │              │
     │              │ 6. Save ticket      │      │
     │              │ ◄─────────────── │          │
     │              │              │              │
     │              │ 7. Save event         │    │
     │              │ ─────────────────────────► │
     │              │              │              │
     │ 8. Response  │              │              │
     │ ◄──────────  │              │              │
     │ {ticket_no}  │              │              │
     │              │              │              │
     │ 9. Save photo            8. Consume     │
     │ ◄──────────  │              │    9. Process
     │              │              │              │
```

## 🔄 Flow: Выезд с парковки

```
┌────────┐     ┌────────┐     ┌────────┐     ┌────────┐
│  API   │     │  DB    │     │Kafka   │     │Analytics│
└────┬───┘     └────┬───┘     └───┬────┘     └───┬────┘
     │              │              │              │
     │ 1. POST /exit│              │              │
     │ {ticket_no}  │              │              │
     │ ──────────►  │              │              │
     │              │              │              │
     │ 2. Get ticket│              │              │
     │ ◄──────────── │              │              │
     │              │              │              │
     │ 3. Get rate  │              │              │
     │ ◄──────────── │              │              │
     │              │              │              │
     │ 4. Calculate │              │              │
     │    cost      │              │              │
     │              │              │              │
     │ 5. Update    │              │              │
     │    ticket    │              │              │
     │ ───────────── │              │              │
     │              │              │              │
     │ 6. Update    │              │              │
     │    free_spots│              │              │
     │ ───────────── │              │              │
     │              │              │              │
     │ 7. Response  │              │              │
     │ ◄──────────  │              │              │
     │ {cost, dur}  │              │              │
     │              │              │              │
     │              │ 8. Event     │              │
     │              │ ─────────────────────────►  │
     │              │              │    9. Store  │
     │              │              │    in ClickH │
     │              │              │              │
```

## 📊 Масштабирование (1M мест)

```
                        ┌─────────────────┐
                        │   Load Balancer  │
                        │  (Yandex LB)    │
                        └────────┬────────┘
                                 │
              ┌──────────────────┼──────────────────┐
              │                  │                  │
    ┌─────────▼────────┐ ┌──────▼───────┐ ┌────────▼────────┐
    │   API Pod #1     │ │ API Pod #2   │ │ API Pod #N      │
    │   (Go 1.22)      │ │ (Go 1.22)    │ │ (Go 1.22)       │
    └────────┬─────────┘ └──────┬───────┘ └────────┬────────┘
             │                  │                  │
             └──────────────────┼──────────────────┘
                                │
              ┌─────────────────┼─────────────────┐
              │                 │                 │
    ┌─────────▼─────────┐ ┌────▼────┐  ┌─────────▼────────┐
    │ PostgreSQL Primary│ │ Redis   │  │   Kafka Cluster  │
    │ (Yandex YDB)      │ │ Cluster │  │  (3 nodes)       │
    └────────┬──────────┘ └─────────┘  └────────┬─────────┘
             │                                   │
    ┌────────▼──────────┐                       │
    │ PostgreSQL Read   │                       │
    │ Replicas (3x)     │                       │
    └────────┬──────────┘                       │
             │                                   │
    ┌────────▼──────────┐            ┌──────────▼────────┐
    │ ClickHouse        │            │   Yandex Storage  │
    │ (Analytics)       │            │   (Photo S3)      │
    └───────────────────┘            └───────────────────┘
```

## 🏷 Tech Stack

| Компонент       | Технология                          |
|-----------------|-------------------------------------|
| Язык            | Go 1.22+                            |
| HTTP фреймворк  | net/http (std)                      |
| БД              | PostgreSQL 15 + PostGIS             |
| Кэш             | Redis 7                             |
| Events          | Apache Kafka 3.5                    |
| Reverse Proxy   | Nginx                               |
| Container       | Docker + Docker Compose             |
| CI/CD           | GitHub Actions / GitLab CI          |
| Мониторинг      | Prometheus + Grafana                |
| Логирование     | structured JSON logs                |
| Деплой          | Yandex Cloud (VM / K8s)             |
| Объектное хранилище | Yandex Object Storage (фото)    |
