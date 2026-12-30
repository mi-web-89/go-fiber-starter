# go-fiber-starter

Batteries-included Go Fiber Starter Project

## Key Features

- 🔐 JWT authentication with registration and login
- 👤 Profile management with optional Cloudinary image upload
- 💾 Ready-to-use middlewares including authentication, logging, CORS, request validation, and rate limiting
- 🗂️ Extendable application architecture with GORM and PostgreSQL
- 📦 Essential custom packages including:
  - 🌐 Generic HTTP Client with configurable headers and `context.Context` support
  - 📁 File Upload with Cloudinary
  - ⚙️ App configuration with Viper

## 💿 Tech Stacks

- Go 1.27.1
- Fiber v3: web framework
- GORM: ORM library
- PostgreSQL: database
- Validator: validation library
- Zap: logging
- Viper: configuration

## Prerequisites

- Go 1.27.1 (see `go.mod`)
- PostgreSQL database
- Cloudinary account/URL for profile image uploads

## Environment Variables

Copy `.env.example` to `.env` for local development and fill in the values.

| Variable | Required | Description |
|---|---|---|
| `APP_MODE` | No | Set to `production` to read OS environment variables only. Otherwise the app loads `.env`. |
| `PORT` | Yes | HTTP server port, for example `8080`. |
| `DB_HOST` | Yes | PostgreSQL host. |
| `DB_PORT` | Yes | PostgreSQL port, for example `5432`. |
| `DB_USERNAME` | Yes | PostgreSQL username. |
| `DB_PASSWORD` | Yes | PostgreSQL password. |
| `DB_NAME` | Yes | PostgreSQL database name. |
| `JWT_SECRET_KEY` | Yes | JWT signing secret, minimum 32 characters. |
| `JWT_EXPIRE_DURATION` | Yes | JWT lifetime in minutes; must be a positive integer. |
| `CLOUDINARY_URL` | Yes | Cloudinary connection URL. |
| `CORS_ALLOWED_ORIGINS` | Yes | Comma-separated list of allowed origins, at least one origin. |
| `ADMIN_*` | Only for admin generator | Username, email, password, address, province, city, and district values used by `cmd/generate/admin.go`. |

## How to Use

1. Clone this repository.

2. Replace the module name in `go.mod`. You can use any name you want as long as it is easy to remember.

3. Copy the sample configuration and fill in the values.

```sh
cp .env.example .env
```

4. Seed the PostgreSQL `role` enum. This command is required before the application creates the `users` table.

```sh
go run ./cmd/seed/role.go
```

5. Run the application.

```sh
go run ./cmd/api
```

The API runs on `http://localhost:8080` by default, or on the port configured in `PORT`.

For development, consider using `air` for hot reload. Learn more [here](https://github.com/air-verse/air).

## API Endpoints

Responses use this envelope:

```json
{
  "status": "success",
  "message": "message",
  "data": {}
}
```

Error responses use `"status": "failed"` and may include error data.

Protected endpoints require the JWT token returned by login:

```http
Authorization: Bearer <token>
```

| Method | Endpoint | Auth | Rate limit |
|---|---|---|---|
| `POST` | `/api/v1/auth/register` | No | 10 requests/minute per IP |
| `POST` | `/api/v1/auth/login` | No | 5 requests/minute per IP |
| `GET` | `/api/v1/profile` | Yes | 50 requests/minute per IP |
| `PATCH` | `/api/v1/profile/edit` | Yes | 10 requests/minute per IP |

Rate limits are applied per IP and endpoint. Exceeding a limit returns HTTP `429`.

### Register

Request body fields: `username`, `email`, `password`, `address`, `province_id`, `city_id`, and `district_id` are required. The password must be at least 8 characters and contain uppercase, lowercase, numeric, and special characters; it must also be at most 72 bytes.

```sh
curl -X POST "http://localhost:8080/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"cooluser","email":"cooluser@mail.com","password":"$P455w0rdz","address":"Somewhere","province_id":18,"city_id":391,"district_id":3894}'
```

### Login

The raw JWT token is returned in `data`.

```sh
curl -X POST "http://localhost:8080/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"cooluser@mail.com","password":"$P455w0rdz"}'
```

### Get Profile

```sh
curl "http://localhost:8080/api/v1/profile" \
  -H "Authorization: Bearer $TOKEN"
```

### Edit Profile

Send `multipart/form-data` with `username`, `email`, and `address`. The `file` field is optional; when present, it must be a PNG or JPEG image up to 2 MB.

```sh
curl -X PATCH "http://localhost:8080/api/v1/profile/edit" \
  -H "Authorization: Bearer $TOKEN" \
  -F "username=cooluser" \
  -F "email=cooluser@mail.com" \
  -F "address=Somewhere" \
  -F "file=@/path/to/avatar.png"
```

## Validation and Error Behavior

- Malformed request bodies return HTTP `400`.
- Validation failures return HTTP `422`.
- Duplicate username or email returns HTTP `409`.
- Invalid image format or files larger than 2 MB return HTTP `422`.
- Invalid or missing JWT returns HTTP `401`.

## Additional Notes

Generate an admin account using `ADMIN_*` values from `.env`:

```sh
go run ./cmd/generate/admin.go
```

Run the test suite:

```sh
go test ./...
```

The test suite uses sqlmock for database tests and may print expected GORM `record not found` logs during negative test cases.

## Docker

The application container listens on port `8080`. The runtime image does not contain a `.env` file, so set `APP_MODE=production` and provide all required environment variables at runtime:

```sh
APP_MODE=production docker compose up --build
```
