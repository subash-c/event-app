# Event App

A Go (Gin) based event management API with SQLite, Swagger documentation, and JWT auth.

## Features
- User registration & login (JWT)
- Events CRUD
- Attendees add/remove
- Swagger docs served at `/swagger` (after running `swag init`)
- Validation using go-playground/validator

## Requirements
- Go 1.23+
- SQLite (CGO for mattn/go-sqlite3) or modernc.org/sqlite (optional alternative)
- `swag` CLI for docs

## Quick Start
```bash
# Clone
git clone https://github.com/<your-username>/event-app.git
cd event-app

# Run (dev with Air if configured)
air

# Or plain
go run ./cmd/api

# Generate Swagger
swag init -g cmd/api/main.go --parseDependency --parseInternal --parseDepth 1
```

## Environment Variables
| Name | Default | Purpose |
|------|---------|---------|
| PORT | 8080 | HTTP port |
| JWT_SECRET | mysecret | Signing JWT tokens |

Put them in `.env` (ignored by git):
```
PORT=8080
JWT_SECRET=change-me
```

## Git Workflow
```bash
git init
git add .
git commit -m "Initial commit"
# Create repo on GitHub then:
git branch -M main
git remote add origin git@github.com:<your-username>/event-app.git
git push -u origin main
```

## Regenerating Swagger
After modifying handlers/comments:
```bash
swag init -g cmd/api/main.go --parseDependency --parseInternal --parseDepth 1
```

## Running Tests
(Add tests in `cmd/internal/...` then run `go test ./...`)

## Next Steps
- Add unit tests (models & handlers)
- Add middleware for request logging & rate limiting
- Switch to PostgreSQL for production
- Add pagination & filtering for event lists

## License
Choose a license (e.g. MIT) and add LICENSE file.
