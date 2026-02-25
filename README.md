# Go - Backend

Go Fiber backend for the Go management system.

## Setup Instructions

1. Install dependencies:
   ```bash
   go mod tidy
   ```

2. Configure environment variables in `.env`:
   - `SERVER_PORT`: Port for the API server (default: 8080)
   - `DB_HOST`: PostgreSQL host
   - `DB_PORT`: PostgreSQL port
   - `DB_USER`: PostgreSQL user
   - `DB_PASSWORD`: PostgreSQL password
   - `DB_NAME`: PostgreSQL database name
   - `JWT_SECRET`: Secret key for token signing
   - `CORS_ALLOWED_ORIGINS`: Origins allowed to access the API

3. Run the server:
   ```bash
   go run cmd/main.go

   ```

   atau 
   ```bash
   go run cmd/main.go > server.log 2>&1

   ```

## Architecture

- **cmd/main.go**: Application entry point and middleware configuration.
- **handlers/**: Controller logic for each resource.
- **models/**: Database schemas and GORM models.
- **routes/**: API route definitions.
- **database/**: Connection setup and seeders.
- **middleware/**: Custom middleware (Auth, AdminOnly).
- **utils/**: Shared utility functions.

## API Endpoints

See [Root API Documentation](./docs/API.md) for detailed endpoint references.
