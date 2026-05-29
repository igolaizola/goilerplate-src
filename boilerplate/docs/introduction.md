---
title: "Introduction"
description: "Welcome to goilerplate documentation - your guide to building modern Go applications"
order: 1
---

## What is goilerplate?

Production-ready Go boilerplate for building modern web applications. Built by [templUI](https://templui.io).

## Features

Authentication (JWT, OAuth), subscriptions (Polar/Stripe), email system, file uploads, SEO, analytics (Umami, Plausible, GA4), legal pages, and more.

**Tech stack:** Go, templ, HTMX, TailwindCSS, SQLite (or Postgres)

## What's included

Everything you need to ship a SaaS:

- **[Premium Block Library](/blocks)** - 222+ copy-paste templ blocks across 33 categories (hero, pricing, auth, dashboards, ecommerce, AI chat, and more). Browse the live showcase to preview each block.
- **[UI Components](https://templui.io)** - The open-source templui components library (buttons, dialogs, forms, etc) that the blocks and the boilerplate UI are built on.
- **[Authentication](/docs/features/authentication)** - JWT, magic links, password auth, OAuth (Google/GitHub)
- **[Subscriptions & Billing](/docs/features/subscriptions)** - Polar (handles tax) or Stripe integration
- **[Email System](/docs/features/email-system)** - Resend integration with transactional emails and newsletter
- **[File Storage](/docs/features/storage)** - S3-compatible uploads (Cloudflare R2, AWS S3, DigitalOcean Spaces)
- **[Security](/docs/features/security)** - CSRF protection, CSP headers, rate limiting, password hashing
- **[SEO & Sitemap](/docs/features/seo)** - Meta tags, OpenGraph, Twitter cards, dynamic sitemap
- **[Markdown Content](/docs/features/markdown-content)** - Built-in blog and documentation system
- **[Analytics](/docs/features/analytics)** - Google Analytics 4 and Plausible support
- **[Logging & Error Tracking](/docs/features/logging)** - Structured logging with slog, optional Sentry integration
- **[Legal Pages](/docs/features/legal-pages)** - Privacy policy, terms of service, cookie policy templates

Minimal dev setup: SQLite (default, zero config) + a free Cloudflare R2 bucket for uploads. `task dev` and you're running.

## Getting Started

```bash
git clone https://github.com/templui/goilerplate.git
cd goilerplate
cp .env.example .env
task dev
```

See [Installation](/docs/installation) for details. Want to understand our tech choices? See [Philosophy](/docs/philosophy).

## AI coding tools

Customers get a `blocks/AGENTS.md` index that Claude Code, Cursor, Aider, and Continue load automatically. Your AI agent knows every block, its category, and its purpose without having to scan the full library.

## Support

GitHub Discussions and Issues available after purchase (private repo).
