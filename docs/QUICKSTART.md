## Quick Start Guide

### Installation

```bash
# Clone or navigate to the project directory
cd kollet_data_extractor

# Install dependencies
pip install -r requirements.txt

# Or install in editable mode
pip install -e .
```

### Initial Setup

1. Copy the example configuration:
```bash
cp config/config.example.yaml config/config.yaml
```

2. Initialize the database:
```bash
python -m kollet.adapters.primary.cli.main init-db
```

### Ingest Your First Dataset

```bash
# Ingest your CSV file
python -m kollet.adapters.primary.cli.main ingest csv /path/to/your/data.csv

# Or validate first
python -m kollet.adapters.primary.cli.main ingest csv /path/to/your/data.csv --validate-only
```

### Run Analytics

```bash
# Check system status
python -m kollet.adapters.primary.cli.main status

# Analyze conversion funnel
python -m kollet.adapters.primary.cli.main analyze funnel

# Analyze by gift zone
python -m kollet.adapters.primary.cli.main analyze funnel --gift-zone Italy

# Analyze user behavior
python -m kollet.adapters.primary.cli.main analyze behavior

# View top markets
python -m kollet.adapters.primary.cli.main analyze markets --top 10

# Identify drop-off points
python -m kollet.adapters.primary.cli.main analyze dropoffs --threshold 20
```

### Common Use Cases

**1. Daily Reports**
```bash
# Analyze last 7 days
python -m kollet.adapters.primary.cli.main analyze funnel \\
  --start-date 2025-10-13 --end-date 2025-10-20
```

**2. Market-Specific Analysis**
```bash
# Analyze Italy market
python -m kollet.adapters.primary.cli.main analyze funnel --gift-zone Italy

# Top 5 markets
python -m kollet.adapters.primary.cli.main analyze markets --top 5
```

**3. Language Analysis**
```bash
# Spanish speakers
python -m kollet.adapters.primary.cli.main analyze funnel --language es
```

**4. Drop-off Investigation**
```bash
# Find critical drop-off points (>30%)
python -m kollet.adapters.primary.cli.main analyze dropoffs --threshold 30
```

### Directory Structure

```
kollet_data_extractor/
├── config/           # Configuration files
├── data/             # Data storage (SQLite DB, exports)
├── logs/             # Application logs
├── src/kollet/       # Source code
│   ├── domain/           # Business logic
│   ├── application/      # Use cases
│   ├── adapters/         # CLI, DB, Export
│   └── infrastructure/   # Config, logging, DB connection
```

### Troubleshooting

**Database not found**
```bash
python -m kollet.adapters.primary.cli.main init-db
```

**Import errors**
```bash
pip install -r requirements.txt
export PYTHONPATH="${PYTHONPATH}:$(pwd)/src"
```

**CSV parsing errors**
- Ensure CSV has all required columns
- Check date format matches: "20/10/2025, 12:45 PM"
- Use `--validate-only` to check before importing
