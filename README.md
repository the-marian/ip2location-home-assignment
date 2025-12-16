# Project ip2country

## Getting Started

### 1. Create `.env` file
Create a `.env` file in the root directory. You can use `.env.example` as a template.

**Configuration Variables:**
- `IP2COUNTRY_SOURCE`: Data source for IP mapping (`csv` or `dummy`. Default: `dummy`).
- `IP2COUNTRY_CSV_FILE`: Path to CSV file if source is `csv` (Default: `ip_data.csv`).


### 2. Run the project in Docker
```bash
make docker-run
```

### 3. Test API

**Health Check**
```bash
curl --location 'localhost:8080/health'
```

**IP to Country API**
```bash
curl --location 'localhost:8080/v1/find-country?ip=8.8.8.8'
```

### Run tests
```bash
make test
```

## Overview

I used a **Modular Architecture** design approach for optimal extensibility. Each layer is tested independently with unit tests against mocked dependencies. I used [mockery](https://github.com/vektra/mockery) to generate mocks.
