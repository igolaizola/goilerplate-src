---
title: Logging & Observability
description: Structured logging with slog and optional error tracking
order: 8
---

Native Go structured logging with optional error tracking.

## Logging

Built-in structured logging using Go's native `slog` package. Always writes to stdout.

### Development
```
Text format, Debug level
```

### Production
```
JSON format, Info level
```

### Usage

```go
slog.Info("user logged in", "user_id", user.ID, "email", user.Email)
slog.Error("failed to connect", "error", err, "host", dbHost)
```

## Request Logging

HTTP requests are automatically logged (method, path, status, duration).
Static assets (`/assets/`, `/uploads/`, `/favicon.ico`) are excluded.

To disable: remove `middleware.RequestLogging` from `internal/routes/routes.go`

### Where Logs Are Available

**Development:** stdout (terminal)

**Production:** Your deployment platform's log viewer:
- Vercel: [vercel.com/logs](https://vercel.com/docs/observability/runtime-logs)
- Railway: Dashboard logs
- Fly.io: `fly logs`
- Any container platform with stdout capture

## Error Tracking (Optional)

Sentry integration for error tracking with stack traces, grouping, and alerts.

Only errors (`slog.Error`) are sent to Sentry. Regular logs stay in stdout.

### Setup

```bash
SENTRY_DSN=https://xxx@xxx.ingest.sentry.io/xxx
```

Get your free DSN at [sentry.io](https://sentry.io)

Free tier: **5,000 errors/month**

### What You Get

- Stack traces for every error
- Error grouping (1000x same error = 1 issue)
- Email/Slack alerts on new errors
- Release tracking
- Performance monitoring

### Development

Leave `SENTRY_DSN` empty in local `.env` to disable during development.

Set it only in production environment.
