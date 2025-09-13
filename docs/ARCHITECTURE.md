# Kollet Data Extractor - Architecture Documentation

## Overview

This project implements a production-ready CLI for ingesting and analyzing e-SIM partnership data using **Hexagonal Architecture** (Ports & Adapters pattern).

## Architecture Layers

### 1. Domain Layer (`src/kollet/domain/`)

The core business logic, completely independent of frameworks and infrastructure.

#### Entities
- **Traveler** - Core business entity representing a user journey
- **ConversionFunnel** - Represents the complete conversion funnel with metrics
- **UserBehavior** - Encapsulates user behavior patterns

#### Value Objects
- **FunnelStage** - Enum representing funnel stages (CREATED, LOGGED_IN, INSTALLED, etc.)
- **TimeRange** - Immutable time range for filtering
- **ConversionMetric** - Conversion rate calculations
- **DropOffMetric** - Drop-off rate calculations

#### Domain Services
- **FunnelAnalyzer** - Analyzes conversion funnels and identifies bottlenecks

#### Repository Interfaces (Ports)
- **TravelerRepository** - Interface for traveler data access
- **AnalyticsRepository** - Interface for analytics queries

### 2. Application Layer (`src/kollet/application/`)

Orchestrates use cases by coordinating domain objects and repository operations.

#### Ingestion Use Cases
- **IngestDataUseCase** - Coordinates CSV parsing and data persistence
- **CSVParser** - Parses and validates CSV files

#### Analytics Use Cases
- **AnalyzeFunnelUseCase** - Conversion funnel analysis
- **AnalyzeBehaviorUseCase** - User behavior analysis
- (More can be added: AnalyzeTrafficTrends, AnalyzeMarketPerformance, etc.)

### 3. Adapters Layer (`src/kollet/adapters/`)

Implements the ports defined by the domain layer.

#### Primary Adapters (Inbound)
**CLI (`adapters/primary/cli/`)**
- **main.py** - Main entry point with Typer
- **ingest_commands.py** - Data ingestion commands
- **analyze_commands.py** - Analytics commands

#### Secondary Adapters (Outbound)
**Persistence (`adapters/secondary/persistence/`)**
- **models.py** - SQLAlchemy models
- **traveler_mapper.py** - Maps between domain entities and database models
- **sqlite_traveler_repository.py** - SQLite implementation of TravelerRepository
- **sqlite_analytics_repository.py** - SQLite implementation of AnalyticsRepository

**Export (`adapters/secondary/export/`)**
- CSV, JSON, Excel exporters (can be implemented)

### 4. Infrastructure Layer (`src/kollet/infrastructure/`)

Provides cross-cutting concerns.

- **config/** - Configuration management with Pydantic
- **database/** - Database connection pooling
- **logging/** - Structured logging setup
- **di/** - Dependency injection (optional, not fully implemented)

## Data Flow

### Ingestion Flow

```
CSV File
  ↓
[CLI Command] ← User interaction
  ↓
[IngestDataUseCase] ← Application logic
  ↓
[CSVParser] ← Parse & validate
  ↓
[TravelerRepository] ← Port (interface)
  ↓
[SqliteTravelerRepository] ← Adapter implementation
  ↓
[SQLAlchemy ORM]
  ↓
SQLite Database
```

### Analytics Flow

```
[CLI Command] ← User request
  ↓
[AnalyzeFunnelUseCase] ← Application logic
  ↓
[AnalyticsRepository] ← Port (interface)
  ↓
[SqliteAnalyticsRepository] ← Adapter implementation
  ↓
[SQLAlchemy Queries]
  ↓
[ConversionFunnel Entity] ← Domain entity
  ↓
[Rich Tables] ← Display
  ↓
User sees results
```

## Key Design Patterns

### 1. Hexagonal Architecture
- **Domain at the center** - Business logic has no dependencies
- **Ports** - Interfaces defined by domain
- **Adapters** - Implementations of ports (CLI, Database, etc.)

### 2. Repository Pattern
- Abstracts data access behind interfaces
- Domain doesn't know about SQLAlchemy or databases
- Easy to swap implementations (SQLite → PostgreSQL)

### 3. Use Case Pattern
- Each use case is a single, testable unit of work
- Coordinates between repositories and domain services
- Clear entry points for features

### 4. Dependency Inversion
- High-level modules (domain) don't depend on low-level modules (infrastructure)
- Both depend on abstractions (interfaces/ports)

### 5. Data Mapper
- TravelerMapper converts between domain entities and database models
- Domain remains pure, no ORM annotations

## Database Schema

```sql
CREATE TABLE travelers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email VARCHAR(255) NOT NULL,
    external_trip_id VARCHAR(255),

    -- Funnel timestamps
    traveler_created_at DATETIME NOT NULL,
    invitation_sent_at DATETIME,
    logged_in_at DATETIME,
    esim_installed_at DATETIME,
    data_usage_started_at DATETIME,
    first_topped_up_at DATETIME,

    -- Trip details
    gift_zone VARCHAR(100),
    departure_date DATETIME,
    return_date DATETIME,
    language VARCHAR(10),
    travel_partner_name VARCHAR(100) NOT NULL,

    -- Audit
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,

    -- Indexes for performance
    INDEX idx_email (email),
    INDEX idx_created (traveler_created_at),
    INDEX idx_gift_zone (gift_zone),
    INDEX idx_language (language),
    INDEX idx_logged_in (logged_in_at),
    INDEX idx_installed (esim_installed_at),
    INDEX idx_activated (data_usage_started_at)
);
```

## Analytics Queries

### Conversion Funnel
Counts travelers who reached each stage:
- Created (all travelers)
- Invited (invitation_sent_at NOT NULL)
- Logged In (logged_in_at NOT NULL)
- Installed (esim_installed_at NOT NULL)
- Activated (data_usage_started_at NOT NULL)
- Topped Up (first_topped_up_at NOT NULL)

### Drop-off Rates
For consecutive stages:
```
Drop-off % = (Started - Completed) / Started * 100
```

### User Behavior
- **Repeat Users**: first_topped_up_at NOT NULL
- **One-time Users**: first_topped_up_at IS NULL

### Market Performance
Aggregates by gift_zone with conversion rates

## Benefits of This Architecture

1. **Testability**
   - Domain logic can be tested without database
   - Use cases can be tested with mock repositories
   - Each layer can be tested independently

2. **Maintainability**
   - Clear separation of concerns
   - Changes to UI don't affect business logic
   - Changes to database don't affect domain

3. **Flexibility**
   - Easy to add new analytics
   - Can swap SQLite for PostgreSQL
   - Can add web API alongside CLI
   - Can add new export formats

4. **Scalability**
   - Repository pattern supports caching
   - Can add read replicas
   - Can implement CQRS (Command Query Responsibility Segregation)

5. **Business Focus**
   - Domain model reflects business concepts
   - Non-technical stakeholders can understand domain code
   - Clear use cases map to business requirements

## Extension Points

### Adding New Analytics

1. Create use case in `application/analytics/`
2. Add CLI command in `adapters/primary/cli/analyze_commands.py`
3. Add repository method if needed in `domain/repositories/`
4. Implement in `adapters/secondary/persistence/`

### Adding Export Feature

1. Create exporter interface in domain (optional)
2. Implement CSV/JSON/Excel exporters in `adapters/secondary/export/`
3. Add CLI command in `adapters/primary/cli/export_commands.py`

### Adding Web API

1. Create new primary adapter in `adapters/primary/web/`
2. Use same application layer use cases
3. Return JSON instead of Rich tables

### Switching to PostgreSQL

1. Update `config.yaml` with PostgreSQL connection string
2. Repository implementations work as-is (SQLAlchemy agnostic)
3. May need to adjust some SQL dialects in analytics queries

## Testing Strategy

```
tests/
├── unit/
│   ├── domain/         # Test entities, value objects, services
│   ├── application/    # Test use cases with mock repos
│   └── adapters/       # Test adapters independently
└── integration/
    ├── test_database.py     # Test DB operations
    └── test_cli.py          # Test CLI commands end-to-end
```

## Performance Considerations

1. **Bulk Inserts**: `save_many()` for batch operations
2. **Database Indexes**: On frequently queried columns
3. **Connection Pooling**: Configured in settings
4. **Lazy Loading**: Only load data when needed
5. **Aggregation in DB**: Complex analytics done in SQL, not in Python

## Security Considerations

1. **Input Validation**: Pydantic models validate all CSV data
2. **SQL Injection**: SQLAlchemy ORM protects against injection
3. **File Access**: Validates file paths exist before reading
4. **Logging**: No sensitive data in logs (emails truncated)

## Future Enhancements

1. **Async/Await**: For better performance with large datasets
2. **Data Streaming**: Process large CSV files in chunks
3. **Caching**: Redis for frequently accessed analytics
4. **GraphQL API**: Alternative to REST for flexible queries
5. **Real-time Updates**: WebSockets for live dashboards
6. **Machine Learning**: Predict user conversion probability
7. **Data Warehouse**: Export to Snowflake/BigQuery for advanced analytics
