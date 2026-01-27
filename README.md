# SAWAA Backend

A modern, production-ready backend API for a Sudanese visa and travel services platform built with Go, following Clean Architecture principles.

## 🚀 Features

- **Authentication & Authorization** - JWT-based auth with refresh tokens, RBAC (User/Admin roles)
- **Service Catalog** - Visa services management with pricing, requirements, and image galleries
- **Order Management** - Advanced state machine for order lifecycle with 13 distinct states
- **Payment Processing** - Bank transfer receipt handling with admin approval workflow
- **Wallet System** - User wallet ledger for credits, debits, and refunds
- **Tracking System** - Versioned flow templates with customizable order timelines
- **Chat Support** - Thread-based messaging between users and admins
- **Background Jobs** - Scheduled tasks for order expiration, cleanup, and email notifications
- **Audit Logging** - Comprehensive audit trail for all critical operations

## 📋 Prerequisites

- **Go** 1.22 or higher
- **PostgreSQL** 16+
- **S3-compatible storage** (MinIO, AWS S3, etc.)
- **SMTP server** (for email notifications)
- **Docker & Docker Compose** (for local development)

## 🛠️ Quick Start

### Using Docker Compose (Recommended)

```bash
# Clone repository
git clone https://github.com/sawaa/backend.git
cd backend

# Start all services
docker-compose up -d

# Run migrations
make migrate-up

# Seed development data
# (Includes test admin/user accounts and sample services)

# API will be available at http://localhost:8080
```

### Manual Setup

```bash
# Install dependencies
go mod download

# Set environment variables
cp .env.example .env
# Edit .env with your configuration

# Run migrations
make migrate-up

# Start server
go run cmd/api/main.go
```

## 🏗️ Architecture

This project follows **Clean Architecture** (hexagonal architecture) principles:

```
internal/
├── domain/          # Business entities and interfaces (core)
│   ├── user/
│   ├── service/
│   ├── order/
│   ├── payment/
│   ├── wallet/
│   ├── tracking/
│   └── chat/
├── application/     # Business logic and use cases
│   ├── auth/
│   ├── service/
│   ├── order/
│   └── ...
├── adapters/        # External integrations
│   ├── postgres/    # Database repositories
│   ├── s3/          # Object storage
│   └── smtp/        # Email client
└── infrastructure/  # Framework/delivery layer
    ├── http/        # HTTP handlers & middleware
    ├── config/      # Configuration
    └── scheduler/   # Background jobs
```

### Key Design Patterns

- **Repository Pattern** - Abstract data access
- **Service Layer** - Encapsulate business logic
- **State Machine** - Order status transitions
- **Event Sourcing** - Audit logging
- **CQRS** (light) - Read/write separation in some modules

## 📡 API Endpoints

Comprehensive API documentation available in [OpenAPI 3.0 format](./api/openapi.yaml).

### Quick Reference

| Endpoint | Description |
|----------|-------------|
| `POST /api/v1/auth/register` | User registration |
| `POST /api/v1/auth/login` | User login |
| `GET /api/v1/services` | List visa services |
| `POST /api/v1/orders` | Create new order |
| `POST /api/v1/orders/{id}/receipts` | Upload payment receipt |
| `GET /api/v1/wallet/balance` | Get wallet balance |
| `POST /api/v1/chat/threads` | Create support thread |
| `GET /api/v1/admin/orders` | Admin: List all orders |

## 🗄️ Database Schema

The application uses PostgreSQL with the following main tables:

- `users` - User accounts
- `services` - Visa service catalog
- `orders` - Order records with state machine
- `order_travelers` - Traveler information
- `payment_receipts` - Payment receipt records
- `wallet_transactions` - Wallet ledger entries
- `tracking_flow_templates` - Tracking flow definitions
- `chat_threads` & `chat_messages` - Support messaging
- `audit_logs` - Comprehensive audit trail
- `notification_outbox` - Email notification queue

## 🔐 Authentication

The API uses **JWT Bearer tokens**:

```bash
# Login to get access token
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@sawaa.com", "password": "admin123"}'

# Use token in subsequent requests
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

**Default Test Accounts** (from seed data):
- Admin: `admin@sawaa.com` / `admin123`
- User: `user@example.com` / `user123`

## ⚙️ Configuration

Configuration via environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `ENV` | Environment (development/production) | development |
| `SERVER_PORT` | HTTP server port | 8080 |
| `DB_HOST` | PostgreSQL host | localhost |
| `DB_PORT` | PostgreSQL port | 5432 |
| `DB_NAME` | Database name | sawaa |
| `DB_USER` | Database user | sawaa |
| `DB_PASSWORD` | Database password | - |
| `JWT_SECRET` | JWT signing secret | - |
| `S3_ENDPOINT` | S3 endpoint URL | - |
| `S3_ACCESS_KEY` | S3 access key | - |
| `S3_SECRET_KEY` | S3 secret key | - |
| `SMTP_HOST` | SMTP server host | localhost |
| `SMTP_PORT` | SMTP server port | 1025 |

See [RUNBOOK.md](./docs/RUNBOOK.md) for complete configuration reference.

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run integration tests (requires PostgreSQL)
go test ./internal/adapters/postgres/... -v

# Run specific test
go test ./internal/domain/order -run TestStateMachine
```

**Test Coverage:**
- Unit tests for state machine logic
- Integration tests for PostgreSQL repositories
- Test helpers and fixtures included

## 📦 Deployment

### Docker

```bash
# Build image
docker build -t sawaa-api:latest .

# Run container
docker run -d \
  --name sawaa-api \
  -p 8080:8080 \
  --env-file .env \
  sawaa-api:latest
```

### CI/CD

GitHub Actions workflow included (`.github/workflows/ci.yml`):
- ✅ Lint & format check
- ✅ Run tests with PostgreSQL
- ✅ Build binary
- ✅ Build & push Docker image
- ✅ Deploy to staging/production

See [RUNBOOK.md](./docs/RUNBOOK.md) for operational procedures.

## 🔄 Background Jobs

The scheduler runs the following cron jobs:

| Job | Schedule | Description |
|-----|----------|-------------|
| Order Expiration | Every 5 min | Expire orders past payment deadline |
| Cleanup | Daily 2 AM | Remove old audit logs (90d) and notifications (30d) |
| Email Worker | Every minute | Process notification outbox queue |

## 📊 Monitoring

### Health Check

```bash
curl http://localhost:8080/api/v1/health
# Response: {"status": "ok"}
```

### Metrics

Prometheus-compatible metrics available at `/metrics`

Key metrics:
- HTTP request duration (p50, p95, p99)
- Request count by endpoint and status
- Database connection pool stats
- Background job execution time

## 🛡️ Security

- **Password Hashing** - bcrypt with salt
- **JWT Tokens** - Short-lived access tokens (15 min) with refresh tokens (7 days)
- **RBAC** - Role-based access control for admin endpoints
- **Rate Limiting** - Request throttling per IP
- **SQL Injection** - Parameterized queries
- **XSS Protection** - Sanitized inputs
- **Audit Logging** - All admin actions tracked

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License.

## 📞 Support

- **Documentation**: [OpenAPI Spec](./api/openapi.yaml), [Runbook](./docs/RUNBOOK.md)
- **Issues**: [GitHub Issues](https://github.com/sawaa/backend/issues)
- **Email**: support@sawaa.com

---

**Built with ❤️ for the Sudanese community**
