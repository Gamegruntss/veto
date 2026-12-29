# Veto

A full-stack competitive VALORANT analytics platform providing
insights into professional VCT teams, map performance, veto
tendencies, and agent compositions.

![Veto Dashboard](docs/images/dashboard.png)

## Features

- Regional navigation across Americas, EMEA, and Pacific
- Interactive team selection
- Map performance statistics and visual win-rate indicators
- Map pick, ban, and first-ban analytics
- Agent composition frequency and performance
- Interactive composition filtering by map
- Responsive dashboard layout
- Loading, error, and empty-data states
- Historical data ingestion through the official GRID API

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend and REST API |
| TypeScript | Type-safe frontend development |
| React | Interactive user interface |
| Vite | Frontend build tooling |
| PostgreSQL | Persistent storage and statistical aggregation |
| GraphQL | GRID API communication |
| pgx | PostgreSQL driver |
| Docker Compose | Database infrastructure |
| ESLint | Frontend code quality |
| GitHub Actions | Continuous integration |

## Architecture

```mermaid
flowchart LR
    A[GRID GraphQL API] --> B[Go Data Ingestion]
    B --> C[(PostgreSQL)]
    C --> D[Go REST API]
    D --> E[React Dashboard]
```

Veto separates data ingestion, storage, analytics, and
presentation. Once competitive data is ingested, the dashboard
can retrieve statistics without making additional GRID API requests.

### Backend

- Parameterized data ingestion
- Transactional database writes
- Idempotent database upserts
- Version-controlled SQL migrations
- SQL-driven statistical aggregation
- Generic HTTP handlers and dependency injection
- Data normalization and reliability checks

### Frontend

- Reusable React components
- TypeScript interfaces
- Asynchronous API communication
- Dynamic team and region selection
- Conditional rendering
- Protection against outdated API responses
- Responsive CSS layout

## Dataset

The current development dataset focuses on the 2026 season.

| Metric | Count |
|---|---:|
| Supported regions | 3 |
| Target teams with ingested data | 22 |
| Series records retrieved | 402 |
| Series flagged as potentially unreliable | 16 |

Statistics are subject to the availability and completeness
of GRID's historical data. Passing reliability checks does
not guarantee that a series is complete or accurate.

## Getting Started

### Prerequisites

- Go (version specified in go.mod)
- Node.js 22.18 or newer
- npm
- Docker
- GRID Open Access API key for data ingestion

### Installation

Clone the repository:

```bash
git clone https://github.com/Gamegruntss/veto.git
cd veto
```

Install Go dependencies:

```bash
go mod download
```

Create a `.env` file in the repository root:

```env
GRID_API_KEY=your_api_key
POSTGRES_PASSWORD=your_database_password
```

Start PostgreSQL:

```bash
docker compose up -d
```

Apply the database migrations in numerical order to a newly
initialized database.

### Data Ingestion

Ingest data for a team using its GRID team ID:

```bash
go run . ingest 97
```

This example retrieves NRG's 2026 match history.

Supported team IDs can be found in `frontend/src/teams.ts`.
Additional teams must be ingested to populate their full
available statistics.

### Running the Application

Start the Go backend from the repository root:

```bash
go run . serve
```

In a separate terminal, start the frontend:

```bash
cd frontend
npm ci
npm run dev
```

Open http://localhost:5173 in your browser.

On Windows PowerShell, use `npm.cmd` if npm PowerShell
scripts are restricted.

## REST API

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Server health check |
| GET | `/api/teams/{teamID}/maps` | Map performance statistics |
| GET | `/api/teams/{teamID}/veto` | Map veto statistics |
| GET | `/api/teams/{teamID}/compositions` | Agent composition statistics |

## Testing

Veto includes 15 backend unit and integration tests covering:

- HTTP and GraphQL error handling
- Map name normalization
- Agent composition validation
- Statistical aggregation
- Database transaction rollbacks
- SQL analytics queries
- HTTP endpoint responses
- Empty-data handling

Run backend unit tests:

```bash
go test -v .
```

Run with database integration tests enabled (PowerShell):

```powershell
$env:VETO_DB_TEST = "1"
go test -v .
```

Validate the frontend:

```bash
cd frontend
npm run lint
npm run build
```

## Continuous Integration

GitHub Actions validates the frontend and backend independently.

**Backend pipeline**
- PostgreSQL provisioning
- Database migrations
- Go build
- Unit and integration tests

**Frontend pipeline**
- Dependency installation
- ESLint validation
- TypeScript compilation
- Vite production build

## Roadmap

- [x] Official GRID API integration
- [x] Map performance analytics
- [x] Map veto analytics
- [x] Agent composition analytics
- [x] PostgreSQL persistence
- [x] REST API
- [x] React and TypeScript frontend
- [x] Multi-team and regional navigation
- [x] Automated full-stack CI
- [ ] Tournament and season filtering
- [ ] Data coverage and reliability indicators
- [ ] Automated data ingestion
- [ ] Expanded team and region coverage
- [ ] Cloud deployment

## Data Source

Competitive esports data is provided by GRID through
Riot Games Open Access.

Veto is an independent fan-developed project and is not
affiliated with Riot Games or GRID.

## Author

Ethan Potter

Computer Science and Engineering — UCLA