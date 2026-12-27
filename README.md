# Veto

A competitive VALORANT analytics platform built in Go, designed to provide insights into professional VCT teams, map performance, veto tendencies, and agent compositions.

Veto retrieves official esports data through the GRID API, stores it in PostgreSQL, and provides structured statistical analysis.

## Features

### Map Analytics
- Maps played, won, and lost
- Map win rates
- Map performance rankings

### Veto Analytics
- Map pick frequency
- Map ban frequency
- First-ban tendencies
- Veto data coverage reporting

### Composition Analytics
- Agent composition frequency by map
- Composition-specific win rates
- Composition data coverage reporting

### Data Management
- Official GRID GraphQL API integration
- Persistent PostgreSQL storage
- Idempotent data ingestion
- Transactional database writes
- Data normalization and reliability checks
- Version-controlled SQL migrations

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend development |
| PostgreSQL | Data storage and statistical aggregation |
| GraphQL | GRID API communication |
| pgx | PostgreSQL driver |
| Docker Compose | Local database infrastructure |
| GitHub Actions | Continuous integration |
| Git & GitHub | Version control and development workflow |

## Architecture

The application separates data ingestion from analytics retrieval.

```mermaid
flowchart TD
    A[GRID API] --> B[Go Data Ingestion]
    B --> C[PostgreSQL]
    C --> D[SQL Analytics]
    D --> E[CLI]
```

Once data has been ingested, statistics can be retrieved without making additional requests to the GRID API.

## Getting Started

### Prerequisites

- Go (version specified in go.mod)
- Docker Desktop
- GRID Open Access API key

### Installation

Clone the repository:

```bash
git clone https://github.com/Gamegruntss/veto.git
cd veto
```

Install dependencies:

```bash
go mod download
```

Create a `.env` file in the project root:

```env
GRID_API_KEY=your_api_key
POSTGRES_PASSWORD=your_database_password
```

Start PostgreSQL:

```bash
docker compose up -d
```

Apply the SQL migrations in numerical order from the `migrations/` directory.

### Usage

Ingest competitive match data:

```bash
go run . ingest
```

Retrieve statistics from PostgreSQL:

```bash
go run . stats
```

### Example Output

```text
NRG - 2026 Map Statistics

Map            Played     Wins   Losses   Win Rate
Haven              14       10        4     71.43%
Breeze             13       10        3     76.92%
Lotus              13       10        3     76.92%
Pearl              13        8        5     61.54%
```

## Testing

Veto includes unit and database integration tests covering:

- HTTP and GraphQL error handling
- Map name normalization
- Agent composition validation
- Statistical aggregation
- Database transaction rollbacks
- SQL analytics queries

Run unit tests:

```bash
go test -v ./...
```

Run tests with database integration enabled (PowerShell):

```powershell
$env:VETO_DB_TEST = "1"
go test -v ./...
```

Database integration tests use transactions and rollbacks to
prevent test data from persisting.

## Continuous Integration

GitHub Actions automatically:

- Builds the application
- Provisions a PostgreSQL container
- Applies database migrations
- Runs unit and database integration tests

The workflow runs on pushes and pull requests.

## Roadmap

- [x] GRID API integration
- [x] Map performance analytics
- [x] Map veto analytics
- [x] Agent composition analytics
- [x] PostgreSQL persistence
- [x] SQL-driven analytics
- [x] Automated integration testing
- [ ] REST API
- [ ] Multi-team and regional support
- [ ] Tournament and date filtering
- [ ] Interactive web dashboard
- [ ] Cloud deployment

## Data Source

Competitive esports data is provided by GRID through Riot
Games Open Access.

The current development dataset focuses on NRG's 2026 season.
Statistics are subject to the availability and completeness
of the underlying match data.

Veto is an independent fan-developed project and is not
affiliated with Riot Games.

## Author

Ethan Potter

Computer Science and Engineering — UCLA