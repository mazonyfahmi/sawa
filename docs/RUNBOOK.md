# SAWAA Backend - Operations Runbook

## Table of Contents
1. [Quick Start](#quick-start)
2. [Environment Setup](#environment-setup)
3. [Deployment](#deployment)
4. [Database Operations](#database-operations)
5. [Monitoring & Health](#monitoring--health)
6. [Troubleshooting](#troubleshooting)
7. [Rollback Procedures](#rollback-procedures)

---

## Quick Start

### Local Development

```bash
# Clone repository
git clone https://github.com/sawaa/backend.git
cd backend

# Start dependencies
docker-compose up -d

# Run migrations
make migrate-up

# Start server
make run
```

### Docker Build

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

---

## Environment Setup

### Required Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `ENV` | Environment (development/production) | development | Yes |
| `SERVER_HOST` | Server bind address | 0.0.0.0 | No |
| `SERVER_PORT` | Server port | 8080 | No |
| `DB_HOST` | PostgreSQL host | localhost | Yes |
| `DB_PORT` | PostgreSQL port | 5432 | No |
| `DB_USER` | Database user | - | Yes |
| `DB_PASSWORD` | Database password | - | Yes |
| `DB_NAME` | Database name | - | Yes |
| `DB_SSL_MODE` | SSL mode | disable | No |
| `JWT_SECRET` | JWT signing secret | - | Yes |
| `JWT_ACCESS_DURATION` | Access token TTL | 15m | No |
| `JWT_REFRESH_DURATION` | Refresh token TTL | 168h | No |
| `S3_ENDPOINT` | S3-compatible endpoint | - | Yes |
| `S3_ACCESS_KEY` | S3 access key | - | Yes |
| `S3_SECRET_KEY` | S3 secret key | - | Yes |
| `S3_REGION` | S3 region | us-east-1 | No |
| `SMTP_HOST` | SMTP server host | localhost | No |
| `SMTP_PORT` | SMTP server port | 1025 | No |
| `SMTP_USER` | SMTP username | - | No |
| `SMTP_PASSWORD` | SMTP password | - | No |
| `EMAIL_FROM` | From email address | noreply@sawaa.com | No |

### S3 Buckets Required

- `sawaa-receipts` - Payment receipt images
- `sawaa-documents` - Traveler documents
- `sawaa-services` - Service gallery images

---

## Deployment

### Production Deployment Checklist

- [ ] Set `ENV=production`
- [ ] Configure strong `JWT_SECRET` (32+ chars)
- [ ] Enable `DB_SSL_MODE=require`
- [ ] Set up S3 buckets with proper CORS
- [ ] Configure SMTP for real email delivery
- [ ] Set up reverse proxy (nginx/traefik)
- [ ] Configure TLS certificates
- [ ] Set up log aggregation
- [ ] Configure monitoring/alerting

### Docker Compose Production

```yaml
version: '3.8'
services:
  api:
    image: ghcr.io/sawaa/backend:latest
    restart: always
    ports:
      - "8080:8080"
    environment:
      - ENV=production
      - DB_HOST=db
      - DB_PASSWORD_FILE=/run/secrets/db_password
      - JWT_SECRET_FILE=/run/secrets/jwt_secret
    secrets:
      - db_password
      - jwt_secret
    depends_on:
      - db
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/api/v1/health"]
      interval: 30s
      timeout: 5s
      retries: 3

  db:
    image: postgres:16-alpine
    restart: always
    volumes:
      - pgdata:/var/lib/postgresql/data
    environment:
      - POSTGRES_PASSWORD_FILE=/run/secrets/db_password
      - POSTGRES_DB=sawaa
    secrets:
      - db_password

volumes:
  pgdata:

secrets:
  db_password:
    external: true
  jwt_secret:
    external: true
```

---

## Database Operations

### Run Migrations

```bash
# Up
make migrate-up

# Down (rollback last)
make migrate-down

# Force version (emergency only)
migrate -path migrations -database "postgres://..." force VERSION
```

### Backup Database

```bash
# Full backup
pg_dump -h HOST -U USER -Fc sawaa > backup_$(date +%Y%m%d).dump

# Restore
pg_restore -h HOST -U USER -d sawaa backup.dump
```

### Common Queries

```sql
-- Active orders by status
SELECT status, COUNT(*) FROM orders 
WHERE deleted_at IS NULL 
GROUP BY status;

-- Pending payments requiring review
SELECT o.id, r.amount_piastres, r.created_at
FROM payment_receipts r
JOIN orders o ON r.order_id = o.id
WHERE r.status = 'pending'
ORDER BY r.created_at;

-- Wallet balance check
SELECT user_id, balance_piastres 
FROM wallet_balances 
WHERE user_id = 'UUID';
```

---

## Monitoring & Health

### Health Endpoint

```bash
curl http://localhost:8080/api/v1/health
```

Expected response:
```json
{"status": "ok"}
```

### Metrics Endpoint

```bash
curl http://localhost:8080/metrics
```

### Key Metrics to Monitor

| Metric | Alert Threshold |
|--------|-----------------|
| HTTP 5xx rate | > 1% |
| Response latency (p95) | > 500ms |
| Database connections | > 80% pool |
| Background job failures | > 3 consecutive |
| Disk usage | > 80% |

### Log Locations

- **Docker**: `docker logs sawaa-api`
- **Systemd**: `journalctl -u sawaa-api`

---

## Troubleshooting

### API Not Starting

1. Check environment variables:
   ```bash
   docker exec sawaa-api env | grep -E "DB_|JWT_"
   ```

2. Verify database connectivity:
   ```bash
   docker exec sawaa-api nc -zv db 5432
   ```

3. Check logs:
   ```bash
   docker logs sawaa-api --tail 100
   ```

### Database Connection Issues

```bash
# Test connection
psql "postgres://user:pass@host:5432/sawaa?sslmode=disable"

# Check active connections
SELECT count(*) FROM pg_stat_activity WHERE datname = 'sawaa';
```

### Email Not Sending

1. Verify SMTP settings
2. Check notification outbox:
   ```sql
   SELECT * FROM notification_outbox 
   WHERE status = 'failed' 
   ORDER BY created_at DESC LIMIT 10;
   ```

### S3 Upload Failures

1. Verify bucket exists and permissions
2. Check CORS configuration
3. Test presigned URL generation:
   ```bash
   curl -X POST http://localhost:8080/api/v1/services/1/images/upload-url \
     -H "Authorization: Bearer TOKEN" \
     -d '{"file_name": "test.jpg", "content_type": "image/jpeg"}'
   ```

---

## Rollback Procedures

### Application Rollback

```bash
# Pull previous version
docker pull ghcr.io/sawaa/backend:previous-tag

# Stop current
docker-compose down

# Update image tag in docker-compose.yml
# Then restart
docker-compose up -d
```

### Database Rollback

```bash
# Rollback last migration
make migrate-down

# Or restore from backup
pg_restore -h HOST -U USER -c -d sawaa backup.dump
```

### Emergency Procedures

1. **High Error Rate**
   - Check recent deployments
   - Review error logs
   - Consider rollback

2. **Database Issues**
   - Check connection pool
   - Review slow queries
   - Consider read replica failover

3. **Memory/CPU Spike**
   - Check for goroutine leaks
   - Review background job status
   - Scale horizontally if needed

---

## Contacts

- **On-Call**: oncall@sawaa.com
- **DevOps**: devops@sawaa.com
- **Database Admin**: dba@sawaa.com
