# CV Evaluator

AI-powered CV screening service that evaluates candidate CVs and project reports against job requirements using LLM chaining and RAG (Retrieval-Augmented Generation).

## Features

- PDF upload validation (max 3MB)
- Asynchronous CV and project evaluation
- LLM-powered evaluation using Google Gemini
- RAG-based context retrieval with Qdrant vector database
- Structured JSON responses with scoring and feedback
- Health check endpoint

## Tech Stack

- **Backend**: Go 1.25 with Fiber framework
- **Database**: MariaDB 11.6
- **Vector Store**: Qdrant
- **LLM**: Google Gemini (gemini-2.5-flash)
- **PDF Processing**: ledongthuc/pdf
- **Containerization**: Docker & Docker Compose

## Requirements

- Docker & Docker Compose
- Google Gemini API Key ([Get one here](https://ai.google.dev/))

## Environment Variables

Copy `.env.example` to `.env` and configure:

```bash
# Server Configuration
SERVER_PORT=8080
SERVER_AUTH_USER=          # Optional basic auth username
SERVER_AUTH_PASSWORD=      # Optional basic auth password

# Database Configuration
DATABASE_DSN=evaluator:evaluator@tcp(localhost:3306)/evaluator?charset=utf8mb4&parseTime=True&loc=Local

# Vector Store Configuration
VECTOR_STORE_QDRANT_HOST=localhost
VECTOR_STORE_QDRANT_PORT=6334

# LLM Configuration
LLM_GEMINI_API_KEY=your-gemini-api-key-here
LLM_GEMINI_MODEL=gemini-2.5-flash

# MariaDB Configuration (for Docker Compose)
MYSQL_ROOT_PASSWORD=root
MYSQL_DATABASE=evaluator
MYSQL_USER=evaluator
MYSQL_PASSWORD=evaluator
```

## Quick Start (Docker)

1. **Clone the repository**

   ```bash
   git clone <repository-url>
   cd cv-evaluator
   ```

2. **Configure environment**

   ```bash
   cp .env.example .env
   # Edit .env and add your LLM_GEMINI_API_KEY
   ```

3. **Start all services**

   ```bash
   docker-compose up -d
   ```

4. **Check health**

   ```bash
   curl http://localhost:8080/health
   ```

5. **View logs**

   ```bash
   docker-compose logs -f app
   ```

6. **Stop services**
   ```bash
   docker-compose down
   ```

## API Endpoints

### Health Check

```bash
GET /health
```

Response:

```json
{
  "status": "ok",
  "timestamp": "2025-10-22T10:30:00Z"
}
```

### Upload CV and Project Report

```bash
POST /upload
Content-Type: multipart/form-data

Fields:
- cv: PDF file (max 3MB)
- project_report: PDF file (max 3MB)
```

Response:

```json
{
  "cv_id": 1,
  "project_report_id": 2
}
```

### Evaluate Candidate

```bash
POST /evaluate
Content-Type: application/json

{
  "cv_id": 1,
  "project_report_id": 2,
  "job_title": "Backend Engineer"
}
```

Response:

```json
{
  "job_id": 1,
  "status": "queued"
}
```

### Get Evaluation Result

```bash
GET /result/:job_id
```

Response:

```json
{
  "job_id": 1,
  "status": "completed",
  "result": {
    "cv_match_rate": 85.5,
    "cv_feedback": "Strong technical background...",
    "project_score": 90.0,
    "project_feedback": "Well-structured project...",
    "overall_summary": "Recommended candidate..."
  }
}
```

## Development

### Local Development (without Docker)

1. **Install dependencies**

   ```bash
   go mod download
   ```

2. **Start required services**

   ```bash
   # MariaDB
   docker run -d -p 3306:3306 \
     -e MYSQL_ROOT_PASSWORD=root \
     -e MYSQL_DATABASE=evaluator \
     -e MYSQL_USER=evaluator \
     -e MYSQL_PASSWORD=evaluator \
     mariadb:11.6

   # Qdrant
   docker run -d -p 6333:6333 -p 6334:6334 \
     -v $(pwd)/qdrant_data:/qdrant/storage \
     qdrant/qdrant
   ```

3. **Run the application**
   ```bash
   go run cmd/main.go serve
   ```

### Build Binary

```bash
go build -o evaluator ./cmd/main.go
./evaluator serve
```

## Project Structure

```
.
├── cmd/                    # Application entrypoint
├── internal/
│   ├── application/        # App initialization
│   ├── config/            # Configuration management
│   ├── dto/               # Data transfer objects
│   ├── handler/           # HTTP handlers
│   ├── infrastructure/    # External services (LLM, DB, PDF, etc.)
│   ├── model/             # Domain models
│   ├── repository/        # Data access layer
│   └── service/           # Business logic
├── ground_truth/          # RAG knowledge base (PDFs)
├── storage/               # Uploaded files
└── docker-compose.yml     # Docker orchestration
```
