# Go To-Do API

A RESTful To-Do API built with Go, the Gin web framework, PostgreSQL, and JWT authentication.

---

## 🚀 Features

- **Fast & Lightweight:** Built with [Gin](https://gin-gonic.com/) (`gin-gonic/gin`) for high-performance HTTP routing and middleware.
- **JWT Authentication:** User registration and login with `bcrypt` password hashing and HMAC-SHA256 JWT tokens.
- **User-Scoped To-Dos:** Protected `/todos` routes scoped to the authenticated user via `AuthMiddleware`.
- **PostgreSQL Connection Pool:** Uses [`pgx/v5`](https://github.com/jackc/pgx) (`pgxpool`) for database connection pooling.
- **Database Migrations:** Versioned SQL migrations in `migrations/` with a PowerShell helper script (`scripts/migrate.ps1`).
- **Live Reloading:** Pre-configured with [Air](https://github.com/air-verse/air) for local development.
- **Environment Configuration:** Loaded from `.env` via [`godotenv`](https://github.com/joho/godotenv).

---

## 🛠️ Tech Stack

- **Language:** [Go](https://go.dev/) (`1.27.1`)
- **Web Framework:** [Gin](https://github.com/gin-gonic/gin)
- **Database:** [PostgreSQL](https://www.postgresql.org/)
- **Database Driver / Pool:** [pgx v5](https://github.com/jackc/pgx)
- **Authentication:** [golang-jwt/jwt](https://github.com/golang-jwt/jwt) & `golang.org/x/crypto/bcrypt`
- **Migrations:** [golang-migrate](https://github.com/golang-migrate/migrate)
- **Dev Tool:** [Air](https://github.com/air-verse/air)

---

## 📁 Project Structure

```text
.
├── cmd/
│   └── api/
│       └── main.go                                 # Application entry point & route wiring
├── internals/
│   ├── domain/
│   │   ├── todo/
│   │   │   ├── enums/
│   │   │   ├── models/todo.go                      # Todo model
│   │   │   └── repository/todo_repository.go       # Todo PostgreSQL queries
│   │   └── user/
│   │       ├── enums/
│   │       ├── models/user.go                      # User model
│   │       └── repository/user_repository.go       # User PostgreSQL queries
│   ├── infrastructure/
│   │   ├── config/config.go                        # Environment configuration loader
│   │   └── database/postgres.go                    # pgxpool connection setup
│   ├── interface/
│   │   ├── http/
│   │   │   ├── handlers/
│   │   │   │   ├── todo/todo_handler.go            # Todo HTTP handlers
│   │   │   │   └── users/user_handler.go           # Auth HTTP handlers
│   │   │   └── middleware/
│   │   │       ├── todo/
│   │   │       └── user/auth_middleware.go         # JWT AuthMiddleware
│   │   └── requests/
│   └── Utils/
├── migrations/
│   ├── 000001_create_todos_table.{up,down}.sql
│   ├── 000002_create_users_table.{up,down}.sql
│   └── 000003_add_user_id_to_todos_table.{up,down}.sql
├── scripts/
│   └── migrate.ps1                                 # PowerShell wrapper for golang-migrate
├── .air.toml                                       # Air live-reload config
├── .env.example                                    # Example environment variables
├── go.mod                                          # Go module definition
└── README.md
```

---

## ⚙️ Getting Started

### Prerequisites

- [Go](https://go.dev/dl/) installed
- [PostgreSQL](https://www.postgresql.org/download/) installed and running
- [golang-migrate CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) installed (for running migrations)
- [Air](https://github.com/air-verse/air) (optional, for live reloading)
  ```powershell
  go install github.com/air-verse/air@latest
  ```

### Installation & Setup

1. **Clone the repository:**
   ```bash
   git clone https://github.com/HasunBandara/to-do.git
   cd to-do
   ```

2. **Configure environment variables:**
   Copy `.env.example` to `.env` and set your values:
   ```powershell
   copy .env.example .env
   ```

   Edit `.env`:
   ```env
   DATABASE_URL=postgres://username:password@localhost:5432/go-todo?sslmode=disable
   PORT=8080
   JWT_SECRET=your_super_secret_key
   ```
   > **Note:** If your PostgreSQL password contains special characters such as `@`, URL-encode them (e.g. `@` becomes `%40`).

3. **Install dependencies:**
   ```bash
   go mod download
   ```

4. **Run database migrations:**
   ```powershell
   .\scripts\migrate.ps1 up
   ```

   Other available migration commands in `scripts/migrate.ps1`:
   - `.\scripts\migrate.ps1 down [count]` — Roll back migrations (default `1`)
   - `.\scripts\migrate.ps1 create <name>` — Create a new sequential migration pair
   - `.\scripts\migrate.ps1 version` — Print current migration version
   - `.\scripts\migrate.ps1 force <version>` — Force a migration version (to clear dirty state)
   - `.\scripts\migrate.ps1 reset` — Force version `1`, roll back, and re-apply migrations

---

### Running the Application

#### Development Mode (with Live Reloading)
```powershell
air
```

#### Standard Mode
```powershell
go run ./cmd/api
```

The server will start at `http://localhost:8080` (or the `PORT` configured in `.env`).

---

## 📡 API Endpoints

### Health & Auth (Public)

| Method | Endpoint | Description | Request Body |
| :--- | :--- | :--- | :--- |
| `GET` | `/` | Health check & database status | — |
| `POST` | `/auth/register` | Register a new user (password min 8 chars) | `{"email": "...", "password": "..."}` |
| `POST` | `/auth/login` | Authenticate user and receive JWT token | `{"email": "...", "password": "..."}` |

### Protected Routes

Include the JWT token in the `Authorization` header:
```http
Authorization: Bearer <your_jwt_token>
```

| Method | Endpoint | Description | Request Body |
| :--- | :--- | :--- | :--- |
| `GET` | `/test/protected` | Verify `AuthMiddleware` | — |
| `POST` | `/todos` | Create a new todo | `{"title": "...", "completed": false}` |
| `GET` | `/todos` | List all todos for the authenticated user | — |
| `GET` | `/todos/:id` | Get a specific todo by ID | — |
| `PUT` | `/todos/:id` | Update a todo's title and/or completion status | `{"title": "...", "completed": true}` |
| `DELETE` | `/todos/:id` | Delete a todo by ID | — |

### Sample Health Check Response (`GET /`)
```json
{
  "database": "connected",
  "message": "pong is pong",
  "status": "success"
}
```

---

## 📄 License

This project is licensed under the [MIT License](LICENSE).
