# Kollet Data Extractor

A production-ready CLI tool for ingesting and analyzing e-SIM partnership data, built with **Go** and **Hexagonal Architecture**.

## Features

- **Fast & Efficient** - Go's performance for large CSV files
- **Single Binary** - No dependencies, easy deployment
- **Type-Safe** - Compile-time safety with Go's type system
- **Clean Architecture** - Hexagonal/Ports & Adapters pattern
- **Beautiful CLI** - Rich terminal output with tables

## Analytics Capabilities

1. **Conversion Funnel** - 6-stage funnel with drop-off rates
2. **User Behavior** - Repeat vs one-time users
3. **Market Performance** - Best converting countries
4. **Drop-off Analysis** - Identify bottlenecks
5. **Traffic Trends** - Volume over time
6. **Segmentation** - By gift zone and language

## Quick Start

```bash
# Build
go build -o kollet cmd/kollet/main.go

# Initialize database
./kollet init-db

# Ingest data
./kollet ingest csv /path/to/data.csv

# Analyze
./kollet analyze funnel
./kollet analyze behavior
./kollet analyze markets --top 10
./kollet analyze dropoffs --threshold 20
```

## Installation

```bash
# Install dependencies
go mod download

# Build
go build -o kollet cmd/kollet/main.go

# Install to $GOPATH/bin
go install ./cmd/kollet
```

## Project Structure

```
kollet-data-extractor/
├── cmd/kollet/              # Application entry point
│   └── main.go
├── internal/
│   ├── domain/              # Business logic (pure Go)
│   │   ├── entities/        # Core entities
│   │   ├── valueobjects/    # Value objects
│   │   ├── services/        # Domain services
│   │   └── repositories/    # Repository interfaces
│   ├── application/         # Use cases
│   │   ├── ingestion/       # CSV ingestion
│   │   └── analytics/       # Analytics use cases
│   ├── adapters/
│   │   ├── primary/cli/     # Cobra CLI
│   │   └── secondary/       # Database, Export
│   └── infrastructure/      # Config, DB, Logging
├── config/                  # Configuration files
└── data/                    # Database and exports
```

## Architecture

Built with **Hexagonal Architecture**:

- **Domain Layer** - Pure business logic, no dependencies
- **Application Layer** - Use cases orchestrating domain
- **Adapters Layer** - CLI, Database, File I/O
- **Infrastructure Layer** - Config, logging, DB connection

## Technology Stack

- **Go 1.21+** - Modern, fast, concurrent
- **Cobra** - Powerful CLI framework
- **GORM** - Type-safe ORM
- **SQLite** - Embedded database
- **Tablewriter** - Beautiful ASCII tables

## Development

```bash
# Run tests
go test ./...

# Run with race detector
go run -race cmd/kollet/main.go

# Build for production
go build -ldflags="-s -w" -o kollet cmd/kollet/main.go

# Cross-compile
GOOS=linux GOARCH=amd64 go build -o kollet-linux cmd/kollet/main.go
```

## License

Proprietary
