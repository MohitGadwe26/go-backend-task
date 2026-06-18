# Go Backend Development Task - User API

A RESTful API built with Go to manage user records. The core feature of this application is **dynamic age calculation**, where the database stores only the Date of Birth (DOB), and the API computes the current age dynamically upon retrieving user details.

## 🚀 Features

* **CRUD Operations:** Create, Read, Update, and Delete user records.
* **Dynamic Age Calculation:** Computes the user's exact age on the fly using Go's `time` package.
* **Pagination:** Supports `limit` and `offset` for listing users efficiently.
* **Input Validation:** Strict payload validation using `go-playground/validator`.
* **Structured Logging:** High-performance JSON logging using Uber Zap.
* **Middleware:** Automatically injects an `X-Request-ID` header and logs request duration.
* **Containerized:** Fully supported by Docker and Docker Compose for easy setup.

## 🛠 Tech Stack

* **Language:** Go (Golang)
* **Framework:** [GoFiber](https://gofiber.io/)
* **Database:** PostgreSQL
* **DB Access:** [SQLC](https://sqlc.dev/) (Type-safe SQL)
* **Logging:** [Uber Zap](https://github.com/uber-go/zap)
* **Validation:** [go-playground/validator](https://github.com/go-playground/validator)

## 📁 Project Structure

```text
/cmd/server/main.go       # Application entry point
/config/                  # Configuration defaults
/db/migrations/           # Database schema
/db/sqlc/                 # Auto-generated database code (sqlc)
/db/query.sql             # SQL queries
/internal/
├── handler/              # HTTP request and response logic
├── logger/               # Uber Zap initialization
├── middleware/           # Request ID and duration logging
├── models/               # Data structures and age calculation logic
├── routes/               # API endpoint definitions