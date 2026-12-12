# Fibonacci API

## 1. Project Description

Fibonacci API is a lightweight REST API built with Go that generates Fibonacci sequences based on a given number.

The project uses Go's standard library for HTTP handling and routing, with an OpenAPI-first approach to API specification and documentation.

The API provides:
- Fibonacci sequence generation.
- Health check endpoint.
- JSON-based responses and error handling.
- Interactive API documentation through Swagger UI.

## 2. Tech Stack

| Technology | Purpose |
|---|---|
| Go 1.26 | Programming language |
| `net/http` | HTTP server and request handling |
| `http.ServeMux` | HTTP routing |
| `log/slog` | Structured logging |
| OpenAPI 3.0.3 | API specification |
| oapi-codegen | Generate Go API interfaces and models |
| swaggest/swgui | Embedded Swagger UI |
| `net/http/httptest` | HTTP handler integration testing |

The project primarily uses Go's standard library, with external dependencies limited to API code generation and Swagger UI.

## 3. Project Structure

```text
fibonacci-api/
├── api/
│   ├── generated/
│   │   └── api.gen.go
│   ├── openapi.yaml
│   └── oapi-codegen.yaml
├── cmd/
│   └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── server/
│   │   └── server.go
│   └── transport/
│       └── http/
│           ├── handler/
│           │    ├── routes.go
│           │    ├── math.go
│           │    ├── health.go
│           │    ├── math_test.go
│           │    └── health_test.go
│           └── middleware/
│                └── logging.go
├── .dockerignore
├── .gitignore
├── .env.example
├── Dockerfile
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

### Directory Responsibilities

- `api/`: OpenAPI specification, code generation configuration, and generated API code.
- `cmd/`: Application entry point and dependency initialization.
- `internal/config/`: Application configuration structures.
- `internal/server/`: HTTP server initialization and lifecycle.
- `internal/transport/http/handler/`: HTTP handlers and route registration.
- `internal/transport/http/middleware/`: HTTP middleware for logging.
- `Makefile`: Common development and build commands.

## 4. How to Run

### Prerequisites

- Go 1.26 or later.
- Make (for using the Makefile).

### Generate API Code

Generate Go code from the OpenAPI specification:

```bash
make generate
```

### Run the Application

Before running the application, ensure that the `.env.example` file is present in the root directory. If not, create a copy of `.env.example` and rename it to `.env.example`. If not present then application will use default values.


Env example (see .env.example): 

```dotenv
APP_ADDR=:8081

# HTTP
HTTP_READ_TIMEOUT=10s
HTTP_WRITE_TIMEOUT=10s

# Logging
LOG_LEVEL=info
```

Start the application using:

```bash
make run
```

Alternatively:

```bash
go run ./cmd
```

The API will be available at:

```text
http://localhost:8080
```

### Run Tests

Execute all tests:

```bash
make test
```

Or:

```bash
go test -v ./...
```

### Generate Test Coverage

```bash
make coverage
```

## 5. How to Build

Build the application:

```bash
make build
```

This generates an executable named:

```text
fibonacci-api
```

Run the executable:

```bash
./fibonacci-api
```

To remove the generated executable and coverage file:

```bash
make clean
```

## 6. Docker Support

The application supports Docker using a multi-stage build to produce a minimal runtime image.

### Prerequisites

- Docker Engine or Docker Desktop.

### Build Docker Image

```bash
make docker-build
```

Alternatively:

```bash
docker build -t fibonacci-api:latest .
```

### Run Docker Container

```bash
make docker-run
```

Alternatively:

```bash
docker run --rm \
  --name fibonacci-api \
  -p 8080:8080 \
  fibonacci-api:latest
```

### Access the Application

Once the container is running:

| Resource | URL |
|---|---|
| Health Check | http://localhost:8080/healthcheck |
| Fibonacci API | http://localhost:8080/fibonacci/5 |
| Swagger UI | http://localhost:8080/docs/ |
| OpenAPI Specification | http://localhost:8080/openapi.yaml |

### Stop the Container

Press `Ctrl + C` in the terminal running the container.

The Docker image uses a multi-stage build, separating compilation from runtime. The final image contains only the compiled application and the OpenAPI specification required by Swagger UI.

## 7. Response Samples

### Health Check

**Request**

```http
GET /healthcheck
```

**Response — HTTP 200 OK**

```json
{
  "message": "OK"
}
```

### Generate Fibonacci Sequence

**Request**

```http
GET /fibonacci/5
```

**Response — HTTP 200 OK**

```json
{
  "result": [0, 1, 1, 2, 3]
}
```

### Number Too Large

**Request**

* Number provided is too large

```http
GET /fibonacci/1000001
```

**Response — HTTP 400 Bad Request**

```json
{
  "error": "Number is too large, acceptable range 0-1000000"
}
```

* Negative number input

```http
GET /fibonacci/-5
```

**Response — HTTP 400 Bad Request**

```json
{
  "error": "Invalid number, should not negative number"
}
```

* Non-integer input

```http
GET /fibonacci/five
```

**Response — HTTP 400 Bad Request**

```json
{
  "error": "Invalid number, should be a positive integer"
}
```

## 8. Swagger Documentation

The project provides interactive API documentation using Swagger UI, powered by `github.com/swaggest/swgui/v5emb`.

The OpenAPI specification is maintained in:

```text
api/openapi.yaml
```

Swagger UI is accessible at:

```text
http://localhost:8080/docs/
```

The raw OpenAPI specification is accessible at:

```text
http://localhost:8080/openapi.yaml
```

### API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/healthcheck` | Health check |
| GET | `/fibonacci/{number}` | Generate Fibonacci sequence |
| GET | `/docs/` | Swagger UI documentation |
| GET | `/openapi.yaml` | OpenAPI specification |

The OpenAPI specification serves as the single source of truth for API documentation and generated Go API definitions.

---

## License

This project is intended for demonstration and technical evaluation purposes.