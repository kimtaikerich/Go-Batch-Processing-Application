# Go Batch Processing Application

A production-ready batch processing microservice written in Go. This service facilitates uploading massive CSV files containing financial transfer records, storing them securely in object storage, parsing the data efficiently via batch streams into a MySQL database, and utilizing a robust asynchronous worker pool to validate and process transfers without blocking.

## Features
- **Modern UI**: A sleek, glassmorphism-styled drag-and-drop web interface natively bundled.
- **Efficient Streaming**: Reads and batches million-record CSV files with minimal memory footprint.
- **S3 Compatible Object Storage**: Natively binds to Contabo/AWS S3 for durable raw file backups.
- **Asynchronous Worker Pool**: A resilient, autonomous goroutine worker pool processes the pending transfers locally in the background against mock validations.
- **Integration Tests**: Native BDD implementation using `godog` (Cucumber) wrapping actual integration APIs.

## Architecture Stack
- **HTTP Routing**: `gin-gonic/gin`
- **ORM Configuration**: `gorm.io/gorm` (MySQL)
- **Object Storage API**: AWS SDK Go v2 (`s3`)
- **Testing SDK**: `stretchr/testify` & `cucumber/godog`

## Getting Started

### 1. Prerequisites
Ensure you have access to a MySQL server (native or inside a Docker container) and have Go `v1.21+` installed locally.

### 2. Environment Configuration
Copy the sample environment variables:
```bash
cp .env.example .env
```
Fill in your `DB_DSN` alongside your Contabo Bucket credentials. *(If credentials are not supplied, the framework elegantly falls back to a memory mock.)*

### 3. Database Generation
Instantly provision the `go_batch` database by compiling and executing the native setup script through our Makefile:
```bash
make setup-db
```

### 4. Running the Server
```bash
make run
```
Then navigate to [http://localhost:8080/](http://localhost:8080/) in your browser to interact with the responsive glass-themed UI!

## Available Make Commands
| Command | Description |
|---|---|
| `make setup-db` | Initializes the blank MySQL Database schema skipping required CLI installations. |
| `make build` | Compiles an optimized executable binary `go-batch`. |
| `make run` | Boots up the server directly from source safely. |
| `make test` | Rebuilds and fires off both standard unit tests & Cucumber integrations! |
| `make clean` | Exterminates the cached binaries. |

## Quick CSV Structure
Ensure the source `.csv` follows standard formats. Order agnostic, though standard headers should emulate:
```csv
amount, accountNumber, mnoCode, clientCode
101.00, ACC-0000001, AIRTEL, CL-0002
102.00, ACC-0000002, TELKOM, CL-0003
```
You can quickly generate a 1,000,000 record mock CSV file for extreme stress-testing locally doing:
```bash
go run scripts/generate_csv.go
```
