# Changelog

Public product updates for goilerplate.

## 🔥 v2.2.0 (2026-06-01). Logs you can actually read.

Configurable logging that is pretty and colored in development, structured JSON in production, and driven entirely from `.env` with no code changes.

- Colored, human-readable console logs in development. Color drops off automatically when output is not a terminal.
- `LOG_LEVEL` (debug, info, warn, error) is now decoupled from `APP_ENV`, so you can turn up verbosity without flipping to dev mode. Empty defaults to debug in dev, info in production.
- `LOG_FORMAT` (pretty or json) lets you switch to structured JSON when a tool scrapes your stdout. Defaults to pretty.
- `LOG_HTTP` toggles HTTP request logging on or off, handy when your reverse proxy already logs requests.
- Sentry stays a separate, format-independent handler, so pretty console logs and Sentry error reporting run side by side.
- Static asset requests (`/assets`, `/templui`, `/uploads`, favicon) are always skipped so they never bury real traffic.
- Updated the default UI stack to templUI v1.12.0.

## 🔥 v2.1.0 (2026-05-29). AI-ready out of the box.

Open the boilerplate in Claude Code, Cursor, or any AI coding tool and your agent is productive from minute one.

- New `boilerplate/AGENTS.md`: a lean project map that teaches your AI agent the stack, the layered architecture, the golden path for adding a feature, goose migrations, config, and where to find everything in the code. It points to the code instead of duplicating it, so it stays token-light and never drifts.
- A second AGENTS.md ships with the block library, so agents know how to use the 222+ blocks too.
- The full developer docs now ship inside the boilerplate, so your agent (and you) have them offline.
- Custom rules block at the top of AGENTS.md: add your own conventions once, and they survive every future update through a clean git merge.
- Works with any LLM. No tool lock-in.

## 🚀 v2.0.0 (2026-05-22). goilerplate, unified.

templUI Pro and goilerplate are now one product: goilerplate.

- The full Go + templ boilerplate (auth, billing, dashboards, deployment ready)
- 222+ premium blocks across 33 categories
- One license, one repo, lifetime updates on everything that ships next

No action needed. License terms unchanged.

## 🔥 v1.9.0 (2026-05-04)

- Stripe Managed Payments is now enabled by default when you select the Stripe provider, so Stripe acts as merchant of record and handles VAT, GST, and US sales tax across 80+ countries. Same compliance benefit as Polar, with no extra ENV flag required.
- To activate, accept the Managed Payments Terms of Service in your Stripe Dashboard and assign a digital-product tax code to each Stripe product.
- Upgraded the bundled stripe-go SDK from v81 to v85.
- Note: Stripe Managed Payments only supports digital products (SaaS, software, courses, e-books, electronically delivered services). Polar remains the default provider.

## 🔥 v1.8.0 (2026-05-04)

- Storage now uses a single S3-compatible cloud provider for both development and production, giving real dev/prod parity with one config. Cloudflare R2 is recommended (10GB free, zero egress), but any S3-compatible service works (AWS S3, DO Spaces, Backblaze B2, etc.).
- Removed bundled MinIO and the dev docker-compose.yml. Default setup (SQLite plus cloud S3) no longer requires Docker.
- Simpler .env.example storage block and shorter dev task flow.
- Rewrote the storage guide as a short cloud quickstart.

## 🔥 v1.7.3 (2026-04-15)

- Fixed CSS asset cache-busting so static files are properly cached by Cloudflare and browsers between deploys.

## 🔥 v1.7.2 (2026-04-01)

- Updated the default UI stack to templUI v1.9.3.
- Fixed the goals flow dialogs to work with the latest templUI dialog system.

## 🔥 v1.7.1 (2026-03-18)

- Added a right-side table of contents to docs pages for faster scanning and one-click in-page navigation.
- Updated the default UI stack to templUI v1.9.0.

## 🔥 v1.7.0 (2026-03-15)

- Updated goilerplate to the templUI v1.8 import workflow, so shared component scripts and assets work without vendored local templUI files.
- Improved the goilerplate Docker and dev build pipeline so Tailwind picks up imported templUI components correctly out of the box.

## 🔥 v1.6.9 (2026-02-16)

- New public changelog page in docs so users can track updates from a dedicated route.
- Refined UI component stack with templUI v1.5.0 updates for more consistent interactive component behavior.
- Fixed frontend asset wiring (favicon and avatar script loading) for more reliable default UX.

## 🔥 v1.6.8 (2026-02-10)

- Faster frontend feedback loop: CSS/JS changes show up immediately during development.
- Smoother day-to-day editing with no restart friction.

## 🔥 v1.6.7 (2026-02-05)

- Updated to templUI v1.4.0 for improved UI/component quality.
- Cleaner default link behavior for safer output.

## 🔥 v1.6.6 (2026-01-12)

- Improved CSP coverage for Umami Cloud setups to avoid analytics breakage in production.

## 🔥 v1.6.5 (2026-01-11)

- Clearer commercial license wording for teams and client work.

## 🔥 v1.6.4 (2026-01-06)

- Updated base UI stack to templUI v1.1.0.

## 🔥 v1.6.3 (2025-12-24)

- Updated templUI tooling for smoother project generation and upgrades.

## 🔥 v1.6.2 (2025-12-10)

- More reliable startup when S3/MinIO is slow to become available.
- Better local and production stability around object storage.

## 🔥 v1.6.1 (2025-12-10)

- Correct client IP handling behind Cloudflare/nginx/proxies for more accurate logs and security checks.

## 🔥 v1.6.0 (2025-12-09)

- Automatic S3 bucket creation on startup.
- Security hardening for Umami Cloud CSP requirements.

## 🔥 v1.5.1 (2025-12-08)

- Fixed anchor navigation so landing-page section links work consistently from all pages.

## 🔥 v1.5.0 (2025-12-04)

- Added Umami as the default analytics provider.
- Stronger privacy-first analytics defaults for modern SaaS products.

## 🔥 v1.4.0 (2025-12-01)

- Better GDPR-related analytics guidance and defaults.
- Improved GA CSP handling for regional domains.

## 🔥 v1.3.0 (2025-11-18)

- Faster local iteration with an improved dev workflow.
- Easier onboarding commands for new projects.

## 🔥 v1.2.3 (2025-11-14)

- Sharper license/readme wording for faster project setup.
- Fixed `.env.example` payment provider typo.

## 🔥 v1.2.2 (2025-11-10)

- Upgraded to Go 1.25.
- Simplified first-run setup experience.

## 🔥 v1.2.1 (2025-11-10)

- Maintenance release for delivery reliability. No customer-facing feature changes.

## 🔥 v1.2.0 (2025-11-10)

- More consistent local setup via modern Go tooling conventions.
- Better out-of-the-box developer experience.

## 🔥 v1.1.1 (2025-11-09)

- Improved auth/settings form UX with cleaner dialog and form behavior.

## 🔥 v1.1.0 (2025-11-09)

- Added Stripe as an alternative billing provider (Polar remains default).
- Easier provider switching with a strategy-based payment architecture.

## 🔥 v1.0.5 (2025-11-08)

- Added cache busting for fresher frontend assets.
- Small branding and mobile navigation polish.

## 🔥 v1.0.4 (2025-11-10)

- UI polish release with fresher styles and trust-oriented branding touches.

## 🔥 v1.0.3 (2025-11-10)

- Major auth hardening with stricter validation and stronger password rules.
- Improved inline auth UX across core flows.

## 🔥 v1.0.2 (2025-11-10)

- Fixed documentation/footer links for more reliable navigation.

## 🔥 v1.0.1 (2025-11-10)

- Better quick-start onboarding guidance.
- Early frontend style/performance optimization pass.

## 🔥 v1.0 (2025-10-29)

- Initial goilerplate launch as a production-ready Go SaaS foundation.
- Included auth (magic link + password + OAuth), billing (Polar), docs/blog, email, file storage, and legal pages.
- Shipped with core security defaults plus Docker/PostgreSQL support.

---

## templUI Pro (now part of goilerplate)

The following entries are the historical changelog for templUI Pro, which was consolidated into goilerplate in v2.0.0 above. Kept here for reference.

### 🔥 templUI Pro v1.4.8 (2026-04-18)
- Updated to templUI v1.10.0 with the new Range Slider component.
- Replaced dual-slider price range hacks in shop and sidebar filter blocks with the proper range slider.
- Fixed missing slider script on shop, sidebar, and AI blocks so sliders are now interactive.

### 🔥 templUI Pro v1.4.7 (2026-04-07)
- Updated the full block library for compatibility with the latest templUI release.
- Migrated the repo from copied CLI components to templUI's import-based workflow for simpler setup and maintenance.
- Adapted icons and interactive component wiring to the current templUI APIs, including the new class-based icon pattern.

### 🔥 templUI Pro v1.4.6 (2026-02-08)
- Improved consistency for block/category pages across overview, detail, and SEO surfaces.
- Better AI-assisted customization workflow with cleaner AGENTS guidance.
- Fixed countdown preview alignment and avatar script behavior.

### 🔥 templUI Pro v1.4.5 (2026-01-12)
- Clearer commercial licensing terms for teams and agencies.
- Updated core components to templUI v1.1.0.

### 🔥 templUI Pro v1.4.4 (2025-11-20)
- Maintenance release to align package internals and delivery consistency.
- No action required for existing paid users.

### 🔥 templUI Pro v1.4.3 (2025-11-18)
- Better Team/Enterprise setup guidance and fork workflow docs.
- Clearer license wording for commercial usage.

### 🔥 templUI Pro v1.4.2 (2025-11-02)
- Compatibility patch so all blocks/pages keep working on latest templUI updates.

### 🔥 templUI Pro v1.4.1 (2025-11-02)
- Updated to templUI v0.99.0 with broad component quality improvements.

### 🔥 templUI Pro v1.4.0 (2025-10-02)
- Streamlined repo/customer structure for easier access and support.
- Removed legacy Mailchimp/LemonSqueezy path to keep Stripe-focused flow.
- Improved release delivery consistency.

### 🔥 templUI Pro v1.3.1 (2025-09-14)
- Fixed invalid nested `<main>` structure in sidebar blocks.

### 🔥 templUI Pro v1.3.0 (2025-09-04)
- Added new Timeline, Social, and Comparison block sets.
- Expanded library to 220+ premium blocks.

### 🔥 templUI Pro v1.2.1 (2025-09-03)
- Migrated key patterns from Modal to Dialog for better accessibility.
- Added 3 advanced sidebar layouts.
- Updated to templUI v0.96.0 with bug and quality improvements.

### 🔥 templUI Pro v1.2.0 (2025-09-03)
- Replaced core modal flows with Dialog patterns for better accessibility and interaction quality.
- Added 3 advanced sidebar layouts for richer team and project navigation.
- Fixed sidebar checkbox and notification-label issues and corrected the default showcase color.

### 🔥 templUI Pro v1.1.0 (2025-08-28)
- Added the new Sidebar system (default/inset/floating + icons-only + tooltips).
- Updated to templUI v0.94.0 with 30+ component improvements.

### 🔥 templUI Pro v1.0.0 (2025-08-06)
- Initial stable launch of templUI Pro.
- Shipped with 210+ premium blocks across 30 categories.
- Introduced Premium Unlimited plan and 50% affiliate program.
