---
title: "Installation"
description: "Get started with goilerplate in minutes"
order: 2
---

## Prerequisites

- **Mac, Linux, or Windows (via WSL)**
- [Go 1.25+](https://go.dev/dl/)
- [Task](https://taskfile.dev/installation/)
- [TailwindCSS CLI](https://tailwindcss.com/blog/standalone-cli)
- An S3-compatible storage account ([Cloudflare R2](https://dash.cloudflare.com) recommended, 10GB free)
- Docker, only if you want to run PostgreSQL locally (SQLite is the default and needs nothing)

> **Note:** Development tools like `templ` are automatically installed via Go 1.25's `tool` directive.

## Quick Start

```bash
git clone https://github.com/templui/goilerplate.git
cd goilerplate
cp .env.example .env
```

Open `.env` and add your S3 credentials. We recommend [Cloudflare R2](https://dash.cloudflare.com) (10GB free, zero egress), but any S3-compatible provider works. See [Storage](/docs/features/storage) for the 1-minute setup.

Then:

```bash
task dev
```

Open **[http://localhost:7331](http://localhost:7331)**.

`task dev` automatically downloads Go deps, installs dev tools (`templ`), generates templates, builds CSS, and starts the server with hot reload.

## Next Steps

- [Configuration](/docs/configuration) - Configure .env for your needs
- [Architecture](/docs/architecture) - Understand the project structure