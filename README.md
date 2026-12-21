# Veto

Veto is an independent VALORANT esports analytics platform designed to help viewers explore professional teams, map pools, agent compositions, and competitive tendencies using official esports data provided by GRID.

## Planned Features

- Regional team browsing for VCT Americas, EMEA, and Pacific
- Historical team and match statistics
- Map win rates and play frequencies
- Map pick and ban tendencies
- Agent composition analysis
- Composition-specific win rates
- Head-to-head team comparisons

## Tech Stack

| Technology | Purpose | Status |
|---|---|---|
| Go | Backend development | Implemented |
| GraphQL | GRID API integration | Implemented |
| GitHub Actions | Continuous integration | Implemented |
| Go Testing | Automated testing | Implemented |
| PostgreSQL | Data persistence | Planned |
| React | Frontend | Planned |
| TypeScript | Frontend development | Planned |
| Docker | Containerization | Planned |

## Getting Started

### Prerequisites

- Go
- Git
- GRID Open Access API key

API keys can be obtained through
[Riot Games Open Access powered by GRID](https://grid.gg/riot-open-access/).

### Installation

Clone the repository:

```bash
git clone https://github.com/Gamegruntss/veto.git
cd veto
```

Configure the `GRID_API_KEY` environment variable with your API key.

Run the application:

```bash
go run .
```

### Testing

Run all automated tests:

```bash
go test -v ./...
```

Tests use local mock HTTP servers and do not require a GRID API key.

## Project Structure

```text
veto/
├── .github/workflows/
│   └── ci.yml     # Continuous integration workflow
├── main.go        # Application entry point
├── grid.go        # GRID API client
├── grid_test.go   # API client tests
├── models.go     # Data structures
├── go.mod         # Go module configuration
└── README.md
```

## Development Status

Veto is currently in early development. The initial GRID API client,
JSON deserialization, error handling, automated testing, and continuous
integration infrastructure have been implemented.

Development is currently focused on historical VCT match retrieval
and team analytics.

## Disclaimer

Veto is an independent personal project and is not affiliated with
or endorsed by Riot Games or GRID. Esports data is provided through
Riot Games Open Access powered by GRID.
