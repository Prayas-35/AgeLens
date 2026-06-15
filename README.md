# 🧪 AgeLens API (User DOB & Calculated Age)

AgeLens is a RESTful API built in Go (using GoFiber v3) that manages users' names and dates of birth (`dob`), and dynamically calculates and returns a user's age when fetching details.

---

## 🔧 Tech Stack

- **Framework**: [GoFiber v3](https://github.com/gofiber/fiber)
- **Database**: PostgreSQL (with [pgx/v5](https://github.com/jackc/pgx) driver)
- **SQL Engine**: [SQLC](https://sqlc.dev/) (Type-safe SQL generator)
- **Logging**: [Uber Zap](https://github.com/uber-go/zap) (Structured high-performance logging)
- **Validation**: [go-playground/validator](https://github.com/go-playground/validator)
- **Containerization**: Docker & Docker Compose

---

## 🗂️ Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go                 # Entry point, connects to db, runs migrations & server
├── config/
│   └── config.go               # Configuration management via env vars & .env files
├── db/
│   ├── migrations/
│   │   ├── 000001_create_users_table.up.sql
│   │   └── migrations.go       # Embeds migration files to be run on app startup
│   ├── queries.sql             # SQL templates for SQLC
│   └── sqlc/                   # Generated database code (do not edit)
├── internal/
│   ├── handler/
│   │   └── user_handler.go     # HTTP JSON binding, HTTP status codes, error mapping
│   ├── logger/
│   │   └── logger.go           # Uber Zap logger wrapper
│   ├── middleware/
│   │   └── middleware.go       # Custom request ID injector & request duration logger
│   ├── models/
│   │   ├── user.go             # JSON payloads, custom Date parser, and dynamic age calculation
│   │   └── user_test.go        # Unit tests for age calculation logic
│   ├── repository/
│   │   └── user_repository.go  # SQLC queries adapter/wrapper
│   ├── routes/
│   │   └── routes.go           # Wire routing handlers
│   └── service/
│       └── user_service.go     # Business validation & mapping logic
├── .env.example                # local configuration template
├── Dockerfile                  # Multi-stage release Dockerfile
├── docker-compose.yml          # Local database & app orchestrator
├── sqlc.yaml                   # SQLC configuration
└── README.md
```

---

## 🔄 API Endpoints

### 1. Create User
* **Method**: `POST`
* **Path**: `/users`
* **Request Body**:
  ```json
  {
    "name": "Alice",
    "dob": "1990-05-10"
  }
  ```
* **Response Status**: `201 Created`
* **Response Body**:
  ```json
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10"
  }
  ```

---

### 2. Get User by ID
* **Method**: `GET`
* **Path**: `/users/:id`
* **Response Status**: `200 OK`
* **Response Body** (calculates dynamic `age` field):
  ```json
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 36
  }
  ```

---

### 3. Update User
* **Method**: `PUT`
* **Path**: `/users/:id`
* **Request Body**:
  ```json
  {
    "name": "Alice Updated",
    "dob": "1991-03-15"
  }
  ```
* **Response Status**: `200 OK`
* **Response Body**:
  ```json
  {
    "id": 1,
    "name": "Alice Updated",
    "dob": "1991-03-15"
  }
  ```

---

### 4. Delete User
* **Method**: `DELETE`
* **Path**: `/users/:id`
* **Response Status**: `204 No Content`

---

### 5. List All Users (with optional Pagination)
* **Method**: `GET`
* **Path**: `/users` (Optionally use `?limit=10&offset=0` for pagination)
* **Response Status**: `200 OK`
* **Response Body**:
  ```json
  [
    {
      "id": 1,
      "name": "Alice Updated",
      "dob": "1991-03-15",
      "age": 35
    }
  ]
  ```

---

## 🚀 How to Set Up and Run

### Option A: Run via Docker Compose (Recommended)
This option starts a PostgreSQL database and the API server container, and automatically configures connections, migrations, and health checks.

1. Start all services in detached mode:
   ```bash
   docker compose up -d
   ```
2. Check the logs:
   ```bash
   docker compose logs -f web
   ```
3. The server will be listening at `http://localhost:5286`.
4. Stop the services:
   ```bash
   docker compose down
   ```

### Option B: Run locally (Go + Local Postgres)
1. Set up a local PostgreSQL database.
2. Copy the template env variables file and configure your details:
   ```bash
   cp .env.example .env
   # Update DB_DSN inside .env file with your local postgres URI
   ```
3. Run the Go server:
   ```bash
   go run cmd/server/main.go
   ```

---

## 🧪 Testing

To run the unit tests for age calculation:
```bash
go test -v ./internal/models
```