# AGENTS.md

<!-- ============================================================================ -->
<!-- YOUR CUSTOM RULES                                                            -->
<!-- This block is yours. Add your project's own rules and conventions here.      -->
<!-- goilerplate updates never touch anything inside this block, so it survives   -->
<!-- a `git merge` of a new release cleanly. Keep all your edits in here.         -->
<!-- Rules in this block take precedence over the goilerplate defaults below.     -->
<!-- ============================================================================ -->

## Custom rules

<!--
Add your own rules below (this section may be empty). Examples:
- All UI copy uses British English.
- Store money as integer cents, never floats.
- New endpoints must have a handler test.
-->

<!-- ============================================================================ -->
<!-- END CUSTOM RULES. goilerplate-maintained content below (updated on release). -->
<!-- ============================================================================ -->

You are working inside **goilerplate**, a production-ready Go SaaS boilerplate. This is code you own and modify directly, not a framework you configure. Extend the running app. Do not rebuild what already exists, and do not introduce a different stack.

This file is the map. Read it first, then open only the code files your task needs (see "Where to look").

## Stack

- **Go 1.25**, standard library `net/http` router (no Chi/Gin/Echo).
- **templ** for type-safe server-rendered HTML. **HTMX** for selective interactivity, **vanilla JS** for small DOM work, **Tailwind** for styling. No JS framework, no Node build pipeline.
- **sqlx** with raw SQL. SQLite by default (`modernc.org/sqlite`, pure Go), PostgreSQL via the same code (`DB_DRIVER`). **goose** for migrations.
- **Polar** (default) and **Stripe** for billing, switchable by one env var. **Resend** for email. **S3-compatible** storage (R2/S3/Spaces). **Sentry** optional.

## House rules (the point of this file: produce code that fits, not generic code)

- **stdlib `net/http` router only.** No third-party router or web framework. We never want framework lock-in.
- **Raw SQL via sqlx with `$1, $2` placeholders** (sqlx auto-converts for SQLite). No ORM, no query builder.
- **Server is the source of truth.** Server-rendered templ, no client-side state management, no client router.
- **HTMX/JS only for specific UX wins** (inline edit, live search, lazy load). Full page reloads are fine. Don't sprinkle HTMX everywhere.
- **Add a dependency only when stdlib genuinely can't do the job.** Boring and minimal beats clever.
- **This is owned code.** Modify it directly. No backwards-compat shims, no abstractions built for a hypothetical "later".
- **Secrets stay out of templates.** Templates get `cfg.Sanitized()` via context; services get the full `*config.Config` via DI. Never commit `.env`.

## Architecture: layered, dependencies flow down only

```
HTTP request
  -> Handler     (internal/handler)     parse, validate input, call service, render
  -> Service     (internal/service)     business logic, rules, transactions
  -> Repository  (internal/repository)  data access, raw SQL, no business logic
  -> Database
```

UI is a presentation concern rendered from handlers via templ (`internal/ui`). We use layers, not DDD: simpler, no circular deps, obvious where things go.

**Dependency injection is constructor-based, no magic.** Everything is wired in `internal/app/app.go`: repositories first, then services (`New*(...)` taking repos), exposed on the `App` struct. Handlers are constructed and routed in `internal/routes/routes.go`. Use interfaces where swapping is likely (repository, payment provider, storage); concrete types elsewhere.

## Golden path: adding a feature (example "products")

1. **Model** in `internal/model/product.go` (structs, `db:"..."` tags).
2. **Repository** in `internal/repository/product.go` (raw SQL, `$1` placeholders); wire it in `internal/app/app.go`.
3. **Service** in `internal/service/product.go` (takes the repo via constructor); wire it in `internal/app/app.go` and add it to the `App` struct.
4. **Handler** in `internal/handler/product.go` (calls service, renders with `ui.Render(w, r, pages.X(...))`).
5. **UI** in `internal/ui/pages/products.templ` (+ components/layouts as needed).
6. **Route** in `internal/routes/routes.go`: construct the handler from `app.*Service`, then `mux.HandleFunc("GET /products", h.List)`.
7. **Migration** if it needs storage (see below).

## Database migrations (goose, embedded, auto-run)

- Migrations live in `internal/db/migrations/` as `NNN_name.sql`, embedded via `embed.go`.
- They run automatically on startup (`db.RunMigrations` -> `goose.Up`). No manual CLI step to apply them in dev.
- To add one: create the next-numbered file with `-- +goose Up` and `-- +goose Down` sections. Write SQL that works for both SQLite and Postgres (e.g. `$1` placeholders in code; in migrations prefer portable DDL).

## Commands

- `task dev` runs everything (templ hot reload + the server on `:8090`, Tailwind watch). See `Taskfile.yml`.
- Do not hand-edit `*_templ.go`; edit the `.templ` source. `task dev` regenerates automatically.
- Config: copy `.env.example` to `.env`. All config is loaded into a typed struct.

## Where to look (open only what your task needs)

| Topic                              | Code                                                                                                    |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------- |
| Route table / wiring               | `internal/routes/routes.go`                                                                             |
| Service + repo DI wiring           | `internal/app/app.go`                                                                                   |
| Config + every env var             | `internal/config/config.go` (+ `.env.example`)                                                          |
| Auth (JWT, OAuth, tokens)          | `internal/service/auth*.go`, `internal/middleware/`                                                     |
| Billing (Polar + Stripe)           | `internal/service/subscription.go`, `internal/service/payment/` (`factory.go`, `polar.go`, `stripe.go`) |
| Email (Resend)                     | `internal/service/email.go`                                                                             |
| File storage (S3)                  | `internal/storage/`, `internal/service/file*.go`                                                        |
| DB setup + migrations              | `internal/db/`                                                                                          |
| templ UI                           | `internal/ui/{pages,components,layouts,blocks}/`                                                        |
| Markdown content (blog/docs/legal) | `content/`                                                                                              |
| Input validation                   | `internal/validation/`                                                                                  |

## Docs (`./docs`, human-readable background, read on demand)

For facts prefer the code above. Read these for the "why", per-feature deep dives, and runbooks.

- `docs/introduction.md`, `docs/installation.md`, `docs/configuration.md`, `docs/architecture.md`, `docs/philosophy.md`
- `docs/features/` — per-subsystem deep dives (authentication, subscriptions, storage, email-system, security, seo, logging, analytics, legal-pages, markdown-content)
- `docs/guides/` — runbooks: `deployment.md`, `postgresql.md` (SQLite to Postgres), `updating.md`

## What already exists (extend, don't rebuild)

Auth (email/password, JWT sessions, Google + GitHub OAuth, email verification, password reset), account/profile/settings, subscription billing with Polar and Stripe, freemium plans, dashboard, a goals demo feature, blog, docs, legal pages, newsletter signup, SEO (robots.txt, sitemap.xml), file uploads to S3.
