# 🧮 Calculator API

![Go](https://img.shields.io/badge/Go-1.26.2-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Chi](https://img.shields.io/badge/Router-Chi%20v5-00AB66?style=for-the-badge)
![Docker](https://img.shields.io/badge/Docker-Supported-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![Status](https://img.shields.io/badge/Status-Completed-brightgreen?style=for-the-badge)

A **RESTful Calculator API** built using **Go**, **Chi Router**, and **Docker**. This project implements basic arithmetic operations, structured JSON responses, error handling, and a containerized application using Docker multi-stage builds.

---

# 📚 Table of Contents

- Overview
- Features
- Tech Stack
- Project Structure
- Architecture
- API Endpoints
- Request & Response
- Running the Project
- Author

---

# 📌 Overview

A lightweight Calculator API that performs arithmetic operations through HTTP requests.

The application follows a layered structure, separating HTTP handlers, business logic, and data models. It is containerized using Docker and can be started using Docker Compose.

---

# ✨ Features

- ➕ Addition
- ➖ Subtraction
- ✖️ Multiplication
- ➗ Division
- ⚠️ Division-by-zero error handling
- 📦 JSON Request & Response Handling
- 🛣️ Chi Router Integration
- 🐳 Docker Multi-Stage Build
- 🚀 Docker Compose Support

---

# 🛠 Tech Stack

| Technology | Purpose |
|------------|---------|
| Go 1.26.2 | Programming Language |
| Chi v5 | HTTP Router |
| Docker | Containerization |
| Docker Compose | Application Management |
| JSON | Request & Response Format |

---

# 📂 Project Structure

```text
Calculator/
│
├── cmd/
│   └── api/
│       ├── main.go
│       ├── api.go
│       ├── handler.go
│       └── json.go
│
├── internal/
│   ├── model/
│   │   └── model.go
│   └── service/
│       └── calculate.go
│
├── Dockerfile
├── compose.yaml
├── .dockerignore
├── go.mod
└── README.md
```

---

# 🏗 Architecture

```text
        HTTP Client
             │
             ▼
         Chi Router
             │
             ▼
       HTTP Handler
             │
             ▼
      Service Layer
      (Calculate)
             │
             ▼
        JSON Response
```

### Responsibilities

- **Router:** Registers and routes HTTP requests.
- **Handler:** Decodes requests and handles HTTP responses.
- **Service:** Executes arithmetic operations and business logic.
- **Model:** Defines request and response structures.

---

# 🌐 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/v1/cal` | Perform arithmetic calculation |

---

# 📥 Request & Response

### Calculate

**POST** `/v1/cal`

**Request:**

```json
{
  "operand1": 20,
  "operand2": 10,
  "operation": "+"
}
```

**Successful Response:**

```json
{
  "data": {
    "operand1": 20,
    "operand2": 10,
    "operation": "+",
    "answer": 30
  }
}
```

### Supported Operations

| Operator | Operation |
|----------|-----------|
| `+` | Addition |
| `-` | Subtraction |
| `*` | Multiplication |
| `/` | Division |

---

# ⚙️ Running the Project

### 1. Clone the Repository

```bash
git clone https://github.com/adarshteli1/Calculator.git
cd Calculator
```

### 2. Run Using Docker Compose

```bash
docker compose up --build
```

Server starts at:

```text
http://localhost:8000
```

### 3. Stop the Application

```bash
docker compose down
```

---

# 👨‍💻 Author

**Adarsh Teli**

Backend Developer — [GitHub](https://github.com/adarshteli1)