# coderunner

A Go HTTP service that executes code snippets in multiple languages inside Docker.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/healthz` | Health check — returns `200 ok` |
| `POST` | `/run` | Execute a code snippet |

### POST /run

**Request body**

```json
{
  "language": "python",
  "code": "print('hello')"
}
```

| Field | Type | Required | Values |
|-------|------|----------|--------|
| `language` | string | yes | `python`, `bash`, `node`, `c`, `cpp`, `java` |
| `code` | string | yes | Source code to execute |

**Response**

```json
{
  "language": "python",
  "category": "interpreted",
  "stdout": "hello\n",
  "stderr": "",
  "exit_code": 0
}
```

## Supported languages

| Language | Category | Runtime |
|----------|----------|---------|
| `python` | interpreted | Python 3 |
| `bash` | interpreted | Bash |
| `node` | interpreted | Node.js |
| `c` | compiled | GCC |
| `cpp` | compiled | G++ |
| `java` | compiled | OpenJDK (class must be named `Main`) |

> **Java note:** the public class in your code must be named `Main`.

## Quick start

### With Docker Compose (recommended)

```bash
docker compose up --build
```

### With plain Docker

```bash
docker build -t coderunner .
docker run -p 8080:8080 coderunner
```

### Without Docker (requires Go 1.22+)

```bash
go run .
```

## Usage examples

```bash
# Health check
curl http://localhost:8080/healthz

# Python
curl -s -X POST http://localhost:8080/run \
  -H "Content-Type: application/json" \
  -d '{"language":"python","code":"print(2 ** 10)"}'

# Bash
curl -s -X POST http://localhost:8080/run \
  -H "Content-Type: application/json" \
  -d '{"language":"bash","code":"echo \"hello from bash\""}'

# Node
curl -s -X POST http://localhost:8080/run \
  -H "Content-Type: application/json" \
  -d '{"language":"node","code":"console.log([1,2,3].map(x => x*x))"}'

# C
curl -s -X POST http://localhost:8080/run \
  -H "Content-Type: application/json" \
  -d '{"language":"c","code":"#include <stdio.h>\nint main(){printf(\"hello\\n\");return 0;}"}'

# C++
curl -s -X POST http://localhost:8080/run \
  -H "Content-Type: application/json" \
  -d '{"language":"cpp","code":"#include <iostream>\nint main(){std::cout<<\"hello\"<<std::endl;}"}'

# Java
curl -s -X POST http://localhost:8080/run \
  -H "Content-Type: application/json" \
  -d '{"language":"java","code":"public class Main{public static void main(String[] a){System.out.println(\"hello\");}}"}'
```

## Running tests

```bash
go test ./... -v
```

## Project structure

```
.
├── main.go                  # HTTP server entry point
├── runner/
│   ├── types.go             # Request/response types, language registry
│   ├── executor.go          # Execution engine (interpreted + compiled)
│   ├── handler.go           # HTTP handler for POST /run
│   └── runner_test.go       # Unit tests
├── Dockerfile               # Multi-stage build
├── docker-compose.yml
└── README.md
```

## Design notes

- **Multi-stage Docker build** — Go binary compiled in `golang:1.22-alpine`, then copied into `debian:bookworm-slim` alongside all language runtimes.
- **Execution timeout** — each run is capped at 10 seconds via `context.WithTimeout`.
- **Compiled languages** — source is written to a secure temp directory, compiled, executed, then cleaned up automatically.
- **Java** — `javac` compiles to the same temp dir; `java -cp <dir> Main` runs it. The public class must be named `Main`.