# Go-NAS-Apps

A lightweight, secure Network Attached Storage (NAS) application built with Go, PostgreSQL, and Vue/Nuxt. Frontend deployed on Vercel, backend runs locally with secure tunnel access.

## Features

- User authentication and authorization
- File upload, download, and management
- System monitoring (disk usage, CPU stats)
- Modern web UI with drag-and-drop file manager
- RESTful API with Swagger documentation
- Performance profiling with pprof

## Tech Stack

- **Backend**: Go 1.23, Gin, PostgreSQL, Redis
- **Frontend**: Vue 3, Nuxt 3, TailwindCSS, Vercel
- **Tools**: Swagger, pprof, testify for testing

## Project Structure

```
go-nas-apps/
├── cmd/                    # Application entry points
├── internal/               # Core application logic
│   ├── app/               # Database, middleware, pprof, swagger
│   ├── controller/        # HTTP request handlers
│   ├── service/           # Business logic
│   ├── repository/        # Data access layer
│   ├── entity/            # Business models
│   ├── model/api/         # Request/response models
│   ├── converter/         # Data transformation
│   ├── routes/            # API routing
│   └── util/              # Utility packages
├── tests/                 # Unit and integration tests
└── api/                   # Swagger documentation
```

## Quick Start

1. **Setup Environment**:

   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

2. **Install Dependencies**:

   ```bash
   make setup
   ```

3. **Database Setup**:

   ```sql
   CREATE DATABASE go_nas;
   CREATE USER nasuser WITH ENCRYPTED PASSWORD 'secret';
   GRANT ALL PRIVILEGES ON DATABASE go_nas TO nasuser;
   ```

4. **Run Application**:

   ```bash
   make run
   ```

5. **Access API**: <http://localhost:8080>
6. **Swagger Docs**: <http://localhost:8080/swagger/index.html>
7. **pprof**: <http://localhost:6060/debug/pprof/>

## API Endpoints

- `GET /api/health` - Health check
- `POST /api/auth/login` - User login
- `POST /api/files/upload` - Upload file
- `GET /api/files` - List files
- `GET /api/system/stats` - System statistics

## Testing

```bash
make test
```

## Development

- **Hot Reload**: Use Air (install with `go install github.com/cosmtrek/air@latest`)
- **Profiling**: Run `make pprof` to analyze performance
- **Documentation**: Run `make swagger` to generate API docs

## Deployment

- **Frontend**: Deploy to Vercel from `frontend/` directory
- **Backend**: Run locally, expose via ngrok: `ngrok http 8080`

## License

MIT
