# AGENTS.md

## Commands

- Full verification: `gofmt -w . && go build ./... && go vet ./... && go test ./...`
- Focused tests: `go test ./modules/auth -run TestRegister_Success -v`
- Run API locally: `cp .env.example .env`, seed the `role` enum once (`go run ./cmd/seed/role.go`), then `go run ./cmd/api`
- Hot reload: `air` (`.air.toml` builds `./cmd/api/main.go` to `./tmp/main`)
- Create admin from `ADMIN_*` env values: `go run ./cmd/generate/admin.go`
- `go test ./...` prints expected GORM `record not found` logs during negative tests; exits 0 when passing.

## Architecture

- Entrypoint: `cmd/api/main.go` delegates to `run() int` (`os.Exit(run())`). Keep this shape so defers (`logger.Sync()`, context stop/cancel) run before exit.
- Wiring and routes live in `api/api.go` (`NewApp(repository, cloudinary, jwtConfig, corsConfig, logger)`): `/api/v1/auth/register`, `/api/v1/auth/login`, JWT-protected `GET /api/v1/profile` and `PATCH /api/v1/profile/edit` (multipart, optional `file`). CORS middleware lives in `api/middlewares/cors.go` (`CORSConfig.Init`). Rate limiting lives in `api/middlewares/rate_limit.go`: `RateLimiter`/`RateLimiterConfig.Init` defaults to max 10, 1-minute expiration, and a generic 429 message when config values are omitted or non-positive. `api/api.go` defines `explicitRateLimits` keyed by `middlewares.RateLimitRouteKey(method, path)` (login `POST /api/v1/auth/login` max 5/min; profile `GET /api/v1/profile` max 50/min), attaches them with `middlewares.ExplicitRateLimiter` (panics on a missing key), and applies `middlewares.DefaultRateLimiter(explicitLimits)` globally: default max 10/min keyed by IP + method + endpoint path, skipping unmatched endpoints (404/405) and routes present in `explicitRateLimits`.
- Domain packages live in `modules/auth` and `modules/users`; shared helpers in `pkg/`; GORM models in `db/models`; DB setup in `db/drivers/postgres.go`.
- Password inputs are capped at 72 bytes (`maxBytes=72`, bcrypt's input limit) on both `RegisterRequest` and `LoginRequest`. `login.Login` also rejects passwords over 72 bytes with `ErrInvalidCredentials` before querying the DB as defense in depth; tests cover DTO validation and the no-query guard in `modules/auth/auth_test.go` and `modules/auth/login_test.go`.
- `pkg/clients` provides a generic HTTP client (`SendJSON`, `SendFormEncoded`) with configurable default headers via `InitHTTPClient` and context-aware requests.
- `User` is duplicated in `modules/auth/auth.go`, `modules/users/users.go`, and `db/models/user.go` (fields already differ). Keep them in sync when changing user fields; also update sqlmock `WithArgs` expectations in `modules/auth/register_test.go` (currently 13 INSERT args including `profile_picture_id`).
- Auth/profile routes use the generic `middlewares.ValidateBody[T]()`, which binds/validates once via `utils.ValidateStruct` and stores `Locals("validatedBody")`; handlers retrieve it with `middlewares.GetValidatedBody[T]` and do not bind/validate again. Malformed bodies return 400, validation failures return 422, and a missing validated body in a handler is treated as a server wiring error (500). Protected routes order JWT auth/verification before body validation.
- Reusable image upload validation/upload/delete lives in `pkg/fileupload/image.go` (`fileupload.ImageUploader`, configured via `ImageConfig`, default max 2 MB, PNG/JPEG). Profile image flow lives in `modules/users/update.go`: `users.New(repository, imageUploader, logger)` receives the injected `fileupload.ImageUploader`, handler only parses `ctx.FormFile("file")` into `EditProfileRequest.File` and maps `fileupload` sentinel errors. The flow is intentionally ordered: upload new → update DB → delete old (skip empty old ID, log delete failures); if DB update fails, delete newly uploaded file. Preserve this ordering.
- Only `Service` mocks exist (`modules/*/mocks/mocks.go`), generated from `modules/auth.Service` and `modules/users.Service` via `.mockery.yml`; no `Repository` interfaces or mocks remain.

## Config and database quirks

- `utils.GetConfig` reads `.env` once (cached) when `APP_MODE != "production"` (file must exist); when `APP_MODE=production`, it reads OS env only.
- Startup `validateConfig` requires `PORT`, DB vars, `JWT_SECRET_KEY` (>=32 chars), positive `JWT_EXPIRE_DURATION`, `CLOUDINARY_URL`, and `CORS_ALLOWED_ORIGINS` (comma-separated via `utils.GetConfigList`, at least one origin after trimming). Login is rate-limited to 5 req/min per IP, `GET /api/v1/profile` to 50 req/min per IP, and other matched routes default to 10 req/min per IP; profile uploads are capped at 2 MB and content-sniffed as PNG/JPEG.
- Startup runs `AutoMigrate` (`drivers.MigrateDB`). The PostgreSQL `role` enum type must be seeded first with `cmd/seed/role.go`; `db/models.Role.Scan` handles `nil`, `[]byte`, and `string`.
- GORM uses `TranslateError: true`, so duplicate username/email errors map to `gorm.ErrDuplicatedKey` and handlers return HTTP 409.
- JWT expiry (`JWT_EXPIRE_DURATION`) is in minutes. `Login` returns the raw token string as response `data`.
- Docker: app/container port is `8080`; `docker-compose.yml` builds from repo root and maps `${PORT:-8080}:8080`. The runtime image has no `.env`, so container runs must set `APP_MODE=production` and all required env vars.
