# Go Boilerplate

Production-grade REST API boilerplate built with Go, Gin, GORM, Zap, Redis, and MinIO.

---

## Tech Stack

- **Framework**: Gin
- **ORM**: GORM (PostgreSQL)
- **Logging**: Uber Zap (structured, JSON in production)
- **Cache**: Redis
- **Object Storage**: MinIO
- **Auth**: JWT (golang-jwt/jwt) + bcrypt + refresh token rotation
- **Config**: Viper (.env)

---

## Folder Structure

```
.
├── cmd/
│   └── api/
│       └── main.go               # Entry point — wires everything together
│
├── internal/
│   ├── config/
│   │   └── config.go             # Loads env vars into typed Config structs
│   │
│   ├── storage/
│   │   ├── postgres.go           # PostgreSQL connection + AutoMigrate
│   │   ├── redis.go              # Redis connection
│   │   └── minio.go              # MinIO connection + bucket init
│   │
│   ├── models/
│   │   ├── user.go               # Core user model
│   │   ├── user_auth.go          # Auth credentials per provider (local/google/github)
│   │   ├── session.go            # Refresh token sessions
│   │   └── password_reset.go     # One-time password reset tokens
│   │
│   ├── repository/
│   │   ├── user_repository.go    # User DB queries
│   │   ├── auth_repository.go    # UserAuth + PasswordReset queries
│   │   └── session_repository.go # Session CRUD
│   │
│   ├── services/
│   │   ├── user_service.go       # User business logic
│   │   └── auth_service.go       # Auth flow: register, login, refresh, logout, reset
│   │
│   ├── handlers/
│   │   ├── user_handler.go       # User HTTP endpoints
│   │   └── auth_handler.go       # Auth HTTP endpoints
│   │
│   ├── middleware/
│   │   ├── auth.go               # JWT access token validation
│   │   ├── rate_limit.go         # Redis-backed IP rate limiter
│   │   ├── logger.go             # Request logging
│   │   └── recovery.go           # Panic recovery
│   │
│   ├── utils/
│   │   └── token.go              # JWT generation, refresh token, hashing
│   │
│   └── errors/
│       └── errors.go             # Typed app errors (NotFound, Unauthorized, etc.)
│
├── pkg/
│   ├── logger/
│   │   └── logger.go             # Zap logger init and global instance
│   └── response/
│       └── response.go           # Standardized JSON response helpers
│
├── migrations/                   # Raw SQL migration files (optional/manual)
├── scripts/                      # Seed scripts, CI helpers
├── .env                          # Local environment variables (not committed)
├── .env.example                  # Template for environment variables
├── docker-compose.yml            # PostgreSQL, Redis, MinIO services
├── Dockerfile                    # Multi-stage production build
└── go.mod
```

---

## Running Locally

```bash
# Start infrastructure
docker-compose up -d postgres redis minio

# Run the API (migrations run automatically on startup)
go run ./cmd/api
```

## Running with Docker

```bash
docker-compose up --build
```

API: `http://localhost:8080`
MinIO console: `http://localhost:9001`

---

## Database Migrations

Migrations are handled automatically via GORM's `AutoMigrate` on every startup. No manual step required.

When you add a new model:
1. Define it in `internal/models/`
2. Register it in `internal/storage/postgres.go` inside `AutoMigrate`
3. Restart the server — the table will be created/updated automatically

If you need raw SQL migrations (e.g. for production with a migration tool like `golang-migrate`), place `.sql` files in the `migrations/` folder.

---

## Auth System

### Endpoints

| Method | Path | Auth Required | Description |
|--------|------|---------------|-------------|
| POST | `/api/v1/auth/register` | No | Register with name, email, password |
| POST | `/api/v1/auth/login` | No | Login, returns access + refresh token |
| POST | `/api/v1/auth/refresh` | No | Rotate refresh token, get new pair |
| POST | `/api/v1/auth/logout` | No | Invalidate a refresh token |
| POST | `/api/v1/auth/logout-all` | Yes | Invalidate all sessions for the user |
| POST | `/api/v1/auth/forgot-password` | No | Request a password reset token |
| POST | `/api/v1/auth/reset-password` | No | Reset password using token |

### How it works

- Register creates a `User` + a `UserAuth` record (provider = `local`)
- Login verifies bcrypt password, creates a `Session` with a hashed refresh token
- Access tokens are short-lived JWTs (15 min), signed with `APP_SECRET`
- Refresh tokens are opaque random bytes — only the SHA-256 hash is stored
- Every refresh rotates the token (old session deleted, new one created)
- Password reset invalidates all active sessions
- All auth routes are rate limited to 10 requests/min per IP via Redis

### Token flow

```
POST /auth/login
→ returns { access_token, refresh_token }

Use access_token in header:
Authorization: Bearer <access_token>

When access_token expires:
POST /auth/refresh  { "refresh_token": "..." }
→ returns new { access_token, refresh_token }
```

### SSO-ready structure

`UserAuth` supports multiple providers per user. To add Google/GitHub OAuth:
1. Add the OAuth callback handler in `internal/handlers/`
2. Use `authRepo.FindByProvider(ctx, models.ProviderGoogle, providerID)` to look up existing users
3. Create a new `UserAuth` with `Provider: models.ProviderGoogle` for new users

---

## Adding a New Schema (Model)

### 1. Define the model — `internal/models/`

```go
// internal/models/post.go
package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Post struct {
    ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
    Title     string         `gorm:"not null" json:"title"`
    Body      string         `json:"body"`
    UserID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (p *Post) BeforeCreate(tx *gorm.DB) error {
    p.ID = uuid.New()
    return nil
}
```

### 2. Register for auto-migration — `internal/storage/postgres.go`

```go
err := db.AutoMigrate(
    &models.User{},
    &models.UserAuth{},
    &models.Session{},
    &models.PasswordReset{},
    &models.Post{}, // add here
)
```

---

## Adding a New Endpoint

Follow this chain: `model → repository → service → handler → route`

### 1. Repository — `internal/repository/post_repository.go`

```go
package repository

import (
    "context"
    "github.com/mike7772/go-boilerplate/internal/models"
    "gorm.io/gorm"
)

type PostRepository interface {
    FindByID(ctx context.Context, id string) (*models.Post, error)
    Create(ctx context.Context, post *models.Post) error
}

type postRepository struct{ db *gorm.DB }

func NewPostRepository(db *gorm.DB) PostRepository {
    return &postRepository{db: db}
}

func (r *postRepository) FindByID(ctx context.Context, id string) (*models.Post, error) {
    var post models.Post
    if err := r.db.WithContext(ctx).First(&post, "id = ?", id).Error; err != nil {
        return nil, err
    }
    return &post, nil
}

func (r *postRepository) Create(ctx context.Context, post *models.Post) error {
    return r.db.WithContext(ctx).Create(post).Error
}
```

### 2. Service — `internal/services/post_service.go`

```go
package services

import (
    "context"
    "github.com/mike7772/go-boilerplate/internal/errors"
    "github.com/mike7772/go-boilerplate/internal/models"
    "github.com/mike7772/go-boilerplate/internal/repository"
    "gorm.io/gorm"
)

type PostService interface {
    GetByID(ctx context.Context, id string) (*models.Post, error)
    Create(ctx context.Context, title, body string) (*models.Post, error)
}

type postService struct{ repo repository.PostRepository }

func NewPostService(repo repository.PostRepository) PostService {
    return &postService{repo: repo}
}

func (s *postService) GetByID(ctx context.Context, id string) (*models.Post, error) {
    post, err := s.repo.FindByID(ctx, id)
    if err != nil {
        if err == gorm.ErrRecordNotFound {
            return nil, errors.NotFound("post not found")
        }
        return nil, errors.Internal(err)
    }
    return post, nil
}

func (s *postService) Create(ctx context.Context, title, body string) (*models.Post, error) {
    post := &models.Post{Title: title, Body: body}
    if err := s.repo.Create(ctx, post); err != nil {
        return nil, errors.Internal(err)
    }
    return post, nil
}
```

### 3. Handler — `internal/handlers/post_handler.go`

```go
package handlers

import (
    "github.com/gin-gonic/gin"
    "github.com/mike7772/go-boilerplate/internal/services"
    "github.com/mike7772/go-boilerplate/pkg/response"
)

type PostHandler struct{ svc services.PostService }

func NewPostHandler(svc services.PostService) *PostHandler {
    return &PostHandler{svc: svc}
}

func (h *PostHandler) Create(c *gin.Context) {
    var req struct {
        Title string `json:"title" binding:"required"`
        Body  string `json:"body"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        response.ValidationError(c, err.Error())
        return
    }
    post, err := h.svc.Create(c.Request.Context(), req.Title, req.Body)
    if err != nil {
        response.Error(c, err)
        return
    }
    response.Created(c, post)
}

func (h *PostHandler) GetByID(c *gin.Context) {
    post, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
    if err != nil {
        response.Error(c, err)
        return
    }
    response.OK(c, post)
}
```

### 4. Wire it — `cmd/api/main.go`

```go
postRepo    := repository.NewPostRepository(db)
postSvc     := services.NewPostService(postRepo)
postHandler := handlers.NewPostHandler(postSvc)

posts := v1.Group("/posts")
posts.POST("", postHandler.Create)
posts.GET("/:id", postHandler.GetByID)
```

---

## Environment Variables

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

| Variable | Description |
|---|---|
| `APP_ENV` | `development` or `production` |
| `APP_PORT` | Port the API listens on |
| `APP_SECRET` | JWT signing secret — keep this strong in production |
| `DB_HOST` | PostgreSQL host |
| `DB_PORT` | PostgreSQL port |
| `DB_USER` | PostgreSQL user |
| `DB_PASSWORD` | PostgreSQL password |
| `DB_NAME` | Database name |
| `REDIS_HOST` | Redis host |
| `REDIS_PORT` | Redis port |
| `MINIO_ENDPOINT` | MinIO endpoint |
| `MINIO_ACCESS_KEY` | MinIO access key |
| `MINIO_SECRET_KEY` | MinIO secret key |
| `MINIO_BUCKET` | Default bucket name |
