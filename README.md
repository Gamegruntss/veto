# Veto

A full-stack competitive VALORANT analytics platform for exploring professional VCT teams' map performance, veto tendencies, and agent compositions.

**Live demo:** [Veto Dashboard](https://veto-production-95f82e59.up.railway.app/)

![Veto Dashboard](docs/images/dashboard.png)

## Features

- Regional and team selection across Americas, EMEA, and Pacific
- Map performance statistics with visual win-rate indicators
- Map pick, ban, and first-ban analytics
- Agent composition frequency, win rates, and filtering by map
- Data coverage and reliability indicators for incomplete historical records
- Responsive dashboard with loading, error, and empty-data states
- Historical data ingestion through the official GRID Open Access API

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend, ingestion CLI, and REST API |
| TypeScript, React, Vite | Interactive frontend and build tooling |
| PostgreSQL, pgx | Persistent storage and SQL-driven analytics |
| GraphQL | GRID API communication |
| Docker, Docker Compose | Reproducible builds and local infrastructure |
| GitHub Actions | Automated testing and build validation |
| Railway | Cloud deployment and PostgreSQL hosting |

## Architecture

```mermaid
flowchart LR
    A[GRID GraphQL API] --> B[Go Ingestion CLI]
    subgraph R[Railway]
        C[(PostgreSQL)] --> D[Go REST API]
        D --> E[React Dashboard]
    end
    B --> C
    E --> F[Browser]
```

Veto separates ingestion, storage, analytics, and presentation. The ingestion CLI retrieves and normalizes historical data; the API reads aggregated statistics from PostgreSQL without making additional requests to GRID. In production, the Go server serves both the compiled React frontend and the REST API.

### Backend

- Parameterized ingestion and SQL queries
- Transactional writes and idempotent upserts
- Version-controlled SQL migrations
- SQL-driven statistical aggregation
- Generic HTTP handlers and dependency injection
- Data normalization and series reliability checks

### Frontend

- Reusable React components and TypeScript interfaces
- Asynchronous API communication with protection against stale responses
- Interactive team, region, and composition filters
- Responsive CSS layout and visual win-rate indicators

## Dataset

The current historical snapshot focuses on the 2026 season.

| Metric | Count |
|---|---:|
| Supported regions | 3 |
| Target teams with ingested data | 22 |
| Series records retrieved | 402 |
| Series flagged as potentially unreliable | 16 |

Coverage varies across teams. Reliability and coverage indicators describe the retrieved data, not the completeness of the entire competitive season. Passing reliability checks does not guarantee that a series is complete or accurate. Data is refreshed through manual ingestion; live match updates are not currently supported.

## Getting Started

### Prerequisites

- Go (version specified in `go.mod`)
- Node.js 22.18 or newer and npm (for local frontend development)
- Docker with Docker Compose
- GRID Open Access API key (only for data ingestion)

### Local setup

Clone the repository and install Go dependencies:

```bash
git clone https://github.com/Gamegruntss/veto.git
cd veto
go mod download
```

Create a `.env` file in the repository root:

```env
POSTGRES_PASSWORD=your_database_password
GRID_API_KEY=your_api_key
```

The GRID API key is only required for ingestion. Never commit `.env` or database backups.

Start PostgreSQL:

```bash
docker compose up -d postgres
```

Once PostgreSQL is ready, apply the migrations in numerical order to a newly initialized database:

```bash
for migration in migrations/*.sql; do
  docker compose exec -T postgres psql -U veto -d veto -v ON_ERROR_STOP=1 < "$migration" || exit 1
done
```

On Windows PowerShell, run the equivalent:

```powershell
Get-ChildItem migrations/*.sql | Sort-Object Name | ForEach-Object {
    Get-Content $_.FullName | docker compose exec -T postgres psql -U veto -d veto -v ON_ERROR_STOP=1
    if ($LASTEXITCODE -ne 0) { throw "Migration failed: $($_.Name)" }
}
```

### Data ingestion

Ingest a team's historical data using its GRID team ID:

```bash
go run . ingest 97
```

This example retrieves NRG's 2026 match history. Supported team IDs are listed in `frontend/src/teams.ts`. Ingest additional teams to populate their available statistics.

### Run with Docker Compose

After initializing the database:

```bash
docker compose up -d --build
```

Open http://localhost:8080. The container includes both the Go backend and compiled frontend.

To stop the services while retaining the local database volume:

```bash
docker compose down
```

### Frontend development

For hot reloading instead of the containerized app, run only the PostgreSQL service, then start the Go backend from the repository root:

```bash
go run . serve
```

In another terminal:

```bash
cd frontend
npm ci
npm run dev
```

Open http://localhost:5173. On Windows PowerShell, use `npm.cmd` if npm PowerShell scripts are restricted.

## REST API

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | HTTP server health check |
| GET | `/api/teams/{teamID}/maps` | Map performance statistics |
| GET | `/api/teams/{teamID}/veto` | Map veto statistics |
| GET | `/api/teams/{teamID}/compositions` | Agent composition statistics |
| GET | `/api/teams/{teamID}/coverage` | Data coverage and reliability metrics |

## Testing

Veto includes backend unit and database integration tests covering HTTP and GraphQL errors, map normalization, composition validation, statistical aggregation, transaction rollbacks, SQL queries, coverage metrics, and API responses.

Run backend unit tests:

```bash
go test -count=1 -v .
```

Run integration tests against the initialized local database (PowerShell):

```powershell
$env:VETO_DB_TEST = "1"
go test -count=1 -v .
```

Validate the frontend:

```bash
cd frontend
npm ci
npm run lint
npm run build
```

## CI/CD and Deployment

GitHub Actions validates pull requests targeting `main` and changes pushed to `main`.

- **Change detection:** Path-based filtering skips unrelated backend or frontend checks.
- **Backend:** Starts PostgreSQL, applies migrations, builds Go, and runs unit and integration tests.
- **Frontend:** Installs dependencies, runs ESLint, and creates a production build.
- **Container:** Validates the multi-stage Docker image using cached build layers.
- **Efficiency:** Go, npm, and Docker caching reduce repeated work; superseded workflow runs are canceled.

Railway builds and deploys the application from `main` after successful CI checks. The application connects to PostgreSQL over a private network using `DATABASE_URL` and listens on the configured `PORT`. The `/health` endpoint is used for deployment health checks. Database administration uses an SSH tunnel rather than a public database endpoint.

The hosted dashboard may experience cold starts or availability limits under Railway's free-tier hosting.

## Roadmap

- [x] GRID API integration and historical ingestion
- [x] Map, veto, and composition analytics
- [x] PostgreSQL persistence and migrations
- [x] REST API and responsive regional dashboard
- [x] Data coverage and reliability indicators
- [x] Automated testing and selective CI/CD
- [x] Containerized cloud deployment
- [ ] Tournament and season filtering
- [ ] Automated data ingestion
- [ ] Expanded team and region coverage

## Data Source

Competitive esports data is sourced from [GRID Open Access](https://grid.gg/riot-open-access/). Veto is an independent, non-commercial student project and is not affiliated with or endorsed by Riot Games or GRID. Access to and use of source data are subject to the applicable provider terms.

## Author

**Ethan Potter** — Computer Science and Engineering, UCLA
