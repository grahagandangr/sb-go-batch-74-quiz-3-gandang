# Book Management System API

A RESTful API for managing books and categories built with Go, Gin framework, and PostgreSQL. This project implements
JWT authentication and provides full CRUD operations for books and their categories.

## 📋 Features

- JWT-based authentication
- User login and registration
- Category management (CRUD)
- Book management (CRUD)
- Automatic book thickness calculation
- Release year validation (1980-2024)
- PostgreSQL database with migrations
- Clean architecture (handlers, services, repositories)
- Railway deployment ready

## 🛠️ Technology Stack

- **Language:** Go (Golang)
- **Web Framework:** [Gin](https://github.com/gin-gonic/gin)
- **Database:** PostgreSQL
- **Database Driver:** [lib/pq](https://github.com/lib/pq)
- **Migrations:** [sql-migrate](https://github.com/rubenv/sql-migrate)
- **Authentication:** JWT (JSON Web Token)
- **Password Hashing:** bcrypt
- **Environment Config:** godotenv

## 📁 Project Structure

```
├── main.go                 # Application entry point
├── config/
│   ├── config.go          # Configuration loader
│   └── database.go        # Database connection
├── models/
│   ├── user.go           # User model
│   ├── category.go       # Category model
│   └── book.go           # Book model
├── handlers/
│   ├── auth_handler.go   # Authentication handlers
│   ├── category_handler.go # Category handlers
│   └── book_handler.go   # Book handlers
├── middleware/
│   └── auth_middleware.go # JWT authentication middleware
├── repositories/
│   ├── user_repository.go     # User data access
│   ├── category_repository.go # Category data access
│   └── book_repository.go     # Book data access
├── services/
│   ├── auth_service.go        # Authentication business logic
│   ├── category_service.go    # Category business logic
│   └── book_service.go        # Book business logic
├── utils/
│   ├── jwt.go            # JWT utilities
│   ├── password.go       # Password hashing utilities
│   └── response.go       # Response helpers
└── migrations/
    ├── 001_create_users_table.sql
    ├── 002_create_categories_table.sql
    └── 003_create_books_table.sql
```

## 🚀 Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Git

### Installation

1. **Clone the repository**

   ```bash
   git clone <repository-url>
   ```

2. **Install dependencies**

   ```bash
   go mod download
   ```

3. **Setup PostgreSQL database**

   ```bash
   # Create database
   createdb book_management

   # Or using psql
   psql -U postgres
   CREATE DATABASE book_management;
   ```

4. **Configure environment variables**

   Copy `.env.example` to `.env` and update with your database credentials:

   ```bash
   cp .env.example .env
   ```

   Edit `.env`:

   ```env
   DATABASE_URL=postgresql://username:password@localhost:5432/book_management?sslmode=disable
   JWT_SECRET=your-super-secret-jwt-key
   PORT=8080
   ```

5. **Run database migrations**

   ```bash
   sql-migrate up
   ```

6. **Run the application**
   ```bash
   go run main.go
   ```

The server will start at `http://localhost:8080`

## 📚 API Documentation

### Base URL

```
http://localhost:8080
```

### Authentication

All endpoints except `/api/users/login` and `/api/users/register` require a JWT token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

---

### 🔐 Authentication Endpoints

#### 1. User Registration (Optional - for testing)

```http
POST /api/users/register
Content-Type: application/json

{
  "username": "testuser",
  "password": "password123"
}
```

**Response (201 Created):**

```json
{
  "id": 1,
  "username": "testuser",
  "created_at": "2026-02-15T10:00:00Z"
}
```

#### 2. User Login

```http
POST /api/users/login
Content-Type: application/json

{
  "username": "testuser",
  "password": "password123"
}
```

**Response (200 OK):**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "testuser"
  }
}
```

---

### 📂 Category Endpoints

#### 1. Get All Categories

```http
GET /api/categories
Authorization: Bearer <token>
```

**Response (200 OK):**

```json
[
  {
    "id": 1,
    "name": "Fiction",
    "created_at": "2026-02-15T10:00:00Z",
    "created_by": "testuser"
  }
]
```

#### 2. Get Category by ID

```http
GET /api/categories/1
Authorization: Bearer <token>
```

**Response (200 OK):**

```json
{
  "id": 1,
  "name": "Fiction",
  "created_at": "2026-02-15T10:00:00Z",
  "created_by": "testuser"
}
```

#### 3. Create Category

```http
POST /api/categories
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Science Fiction"
}
```

**Response (201 Created):**

```json
{
  "id": 2,
  "name": "Science Fiction",
  "created_at": "2026-02-15T10:05:00Z",
  "created_by": "testuser"
}
```

#### 4. Update Category

```http
PUT /api/categories/1
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Fantasy Fiction"
}
```

**Response (200 OK):**

```json
{
  "id": 1,
  "name": "Fantasy Fiction",
  "created_at": "2026-02-15T10:00:00Z",
  "modified_at": "2026-02-15T10:10:00Z",
  "modified_by": "testuser"
}
```

#### 5. Delete Category

```http
DELETE /api/categories/1
Authorization: Bearer <token>
```

**Response (200 OK):**

```json
{
  "message": "Category deleted successfully"
}
```

#### 6. Get Books by Category

```http
GET /api/categories/1/books
Authorization: Bearer <token>
```

**Response (200 OK):**

```json
[
  {
    "id": 1,
    "title": "The Great Book",
    "description": "An amazing book",
    "image_url": "https://example.com/image.jpg",
    "release_year": 2020,
    "price": 150000,
    "total_page": 250,
    "thickness": "tebal",
    "category_id": 1,
    "created_at": "2026-02-15T10:00:00Z"
  }
]
```

---

### 📖 Book Endpoints

#### 1. Get All Books

```http
GET /api/books
Authorization: Bearer <token>
```

**Response (200 OK):**

```json
[
  {
    "id": 1,
    "title": "The Great Book",
    "description": "An amazing book",
    "image_url": "https://example.com/image.jpg",
    "release_year": 2020,
    "price": 150000,
    "total_page": 250,
    "thickness": "tebal",
    "category_id": 1,
    "created_at": "2026-02-15T10:00:00Z",
    "created_by": "testuser"
  }
]
```

#### 2. Get Book by ID

```http
GET /api/books/1
Authorization: Bearer <token>
```

**Response (200 OK):**

```json
{
  "id": 1,
  "title": "The Great Book",
  "description": "An amazing book",
  "image_url": "https://example.com/image.jpg",
  "release_year": 2020,
  "price": 150000,
  "total_page": 250,
  "thickness": "tebal",
  "category_id": 1,
  "created_at": "2026-02-15T10:00:00Z",
  "created_by": "testuser"
}
```

#### 3. Create Book

```http
POST /api/books
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "New Book",
  "description": "A new amazing book",
  "image_url": "https://example.com/new-book.jpg",
  "release_year": 2023,
  "price": 200000,
  "total_page": 150,
  "category_id": 1
}
```

**Response (201 Created):**

```json
{
  "id": 2,
  "title": "New Book",
  "description": "A new amazing book",
  "image_url": "https://example.com/new-book.jpg",
  "release_year": 2023,
  "price": 200000,
  "total_page": 150,
  "thickness": "tebal",
  "category_id": 1,
  "created_at": "2026-02-15T10:15:00Z",
  "created_by": "testuser"
}
```

**Note:** The `thickness` field is automatically calculated:

- If `total_page` <= 100: `thickness` = "tipis"
- If `total_page` > 100: `thickness` = "tebal"

#### 4. Update Book

```http
PUT /api/books/1
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Updated Book Title",
  "description": "Updated description",
  "image_url": "https://example.com/updated.jpg",
  "release_year": 2022,
  "price": 180000,
  "total_page": 300,
  "category_id": 1
}
```

**Response (200 OK):**

```json
{
  "id": 1,
  "title": "Updated Book Title",
  "description": "Updated description",
  "image_url": "https://example.com/updated.jpg",
  "release_year": 2022,
  "price": 180000,
  "total_page": 300,
  "thickness": "tebal",
  "category_id": 1,
  "created_at": "2026-02-15T10:00:00Z",
  "modified_at": "2026-02-15T10:20:00Z",
  "modified_by": "testuser"
}
```

#### 5. Delete Book

```http
DELETE /api/books/1
Authorization: Bearer <token>
```

**Response (200 OK):**

```json
{
  "message": "Book deleted successfully"
}
```

---

## ⚠️ Error Responses

All error responses follow this format:

```json
{
  "error": "Error message description"
}
```

### Common HTTP Status Codes

- **200 OK** - Request successful
- **201 Created** - Resource created successfully
- **400 Bad Request** - Invalid request body or parameters
- **401 Unauthorized** - Missing or invalid authentication token
- **404 Not Found** - Resource not found
- **500 Internal Server Error** - Server error

---

## 🎯 Business Rules

### Book Thickness Calculation

The `thickness` field is automatically calculated based on `total_page`:

- **tipis** (thin): `total_page` <= 100
- **tebal** (thick): `total_page` > 100

### Release Year Validation

The `release_year` must be between **1980** and **2024** (inclusive).

---

## 🧪 Testing the API

### Using curl

1. **Register a user:**

   ```bash
   curl -X POST http://localhost:8080/api/users/register \
     -H "Content-Type: application/json" \
     -d '{"username":"testuser","password":"test123"}'
   ```

2. **Login and get token:**

   ```bash
   curl -X POST http://localhost:8080/api/users/login \
     -H "Content-Type: application/json" \
     -d '{"username":"testuser","password":"test123"}'
   ```

3. **Create a category (use token from login):**

   ```bash
   curl -X POST http://localhost:8080/api/categories \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer <your-token>" \
     -d '{"name":"Fiction"}'
   ```

4. **Create a book:**
   ```bash
   curl -X POST http://localhost:8080/api/books \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer <your-token>" \
     -d '{
       "title":"Test Book",
       "description":"A test book",
       "release_year":2020,
       "price":100000,
       "total_page":150,
       "category_id":1
     }'
   ```

### Using Postman

1. Import the endpoints from this README
2. Set up an environment variable for the JWT token
3. Test all endpoints systematically

---

## 📝 Database Schema

### Users Table

| Column      | Type         | Constraints      |
| ----------- | ------------ | ---------------- |
| id          | SERIAL       | PRIMARY KEY      |
| username    | VARCHAR(255) | NOT NULL, UNIQUE |
| password    | VARCHAR(255) | NOT NULL         |
| created_at  | TIMESTAMP    | DEFAULT NOW()    |
| created_by  | VARCHAR(255) |                  |
| modified_at | TIMESTAMP    |                  |
| modified_by | VARCHAR(255) |                  |

### Categories Table

| Column      | Type         | Constraints   |
| ----------- | ------------ | ------------- |
| id          | SERIAL       | PRIMARY KEY   |
| name        | VARCHAR(255) | NOT NULL      |
| created_at  | TIMESTAMP    | DEFAULT NOW() |
| created_by  | VARCHAR(255) |               |
| modified_at | TIMESTAMP    |               |
| modified_by | VARCHAR(255) |               |

### Books Table

| Column       | Type         | Constraints                   |
| ------------ | ------------ | ----------------------------- |
| id           | SERIAL       | PRIMARY KEY                   |
| title        | VARCHAR(255) | NOT NULL                      |
| description  | TEXT         |                               |
| image_url    | VARCHAR(500) |                               |
| release_year | INTEGER      | CHECK (>= 1980 AND <= 2024)   |
| price        | INTEGER      |                               |
| total_page   | INTEGER      |                               |
| thickness    | VARCHAR(50)  |                               |
| category_id  | INTEGER      | FOREIGN KEY -> categories(id) |
| created_at   | TIMESTAMP    | DEFAULT NOW()                 |
| created_by   | VARCHAR(255) |                               |
| modified_at  | TIMESTAMP    |                               |
| modified_by  | VARCHAR(255) |                               |

---

## 🛡️ Security

- Passwords are hashed using bcrypt
- JWT tokens expire after 24 hours
- All sensitive data is stored in environment variables
- SQL injection prevention through parameterized queries
- Bearer token authentication for protected routes

---

## 📦 Dependencies

```go
require (
    github.com/gin-gonic/gin v1.11.0
    github.com/golang-jwt/jwt/v5 v5.3.1
    github.com/joho/godotenv v1.5.1
    github.com/lib/pq v1.11.2
    github.com/rubenv/sql-migrate v1.8.1
    golang.org/x/crypto v0.48.0
)
```