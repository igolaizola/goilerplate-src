# Goilerplate source snapshots

Ready-to-fork Go SaaS starters, with one branch per stack. Generated with Goilerplate by Axel Adrian and its contributors. [Upstream repository](https://github.com/axadrn/goilerplate) · [Goilerplate docs](https://goilerplate.com/docs)

## Choose a stack

The 96 branches follow `src/<tenancy>/<frontend>/<database>/<billing>/<mail>`.

| Option | Values |
|---|---|
| Tenancy | `teams` (with workspaces), `no-teams` (without workspaces) |
| Frontend | `htmx`, `datastar`, `svelte`, `headless` |
| Database | `sqlite`, `postgres` |
| Billing | `stripe`, `polar`, `creem` |
| Mail | `smtp`, `resend` |

Every stack includes S3 storage, Google and GitHub OAuth, a JSON API, and MCP. htmx and Datastar also include a blog and docs.

```bash
# Start your app from a snapshot
git fetch origin
git switch -c my-app origin/src/teams/htmx/sqlite/polar/resend

# Pick up a later snapshot
git fetch origin
git rebase origin/src/teams/htmx/sqlite/polar/resend
```

## Regenerate snapshots

The workflow runs nightly at 03:23 UTC or on demand from the Actions tab. It uses the latest stable Goilerplate v4 release and only commits changed snapshots. Commit messages list the upstream commits since the previous snapshot, or the full upstream history for the first snapshot. [Workflow](.github/workflows/regenerate.yml)

To regenerate locally, run from `main` with Go 1.26+, Git, and jq.

```bash
git fetch origin 'refs/heads/src/*:refs/heads/src/*'
scripts/regenerate.sh teams/htmx/sqlite/polar/resend
scripts/regenerate.sh no-teams/htmx/sqlite/polar/resend
scripts/regenerate.sh  # all 96 profiles
```

Set `GOILERPLATE_VERSION` to pin a release. Regeneration replaces the contents of snapshot branches, so keep app changes on your own branch.

## Snapshot branches

<details>
<summary>Teams (48 branches)</summary>

- [`src/teams/datastar/postgres/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/postgres/creem/resend)
- [`src/teams/datastar/postgres/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/postgres/creem/smtp)
- [`src/teams/datastar/postgres/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/postgres/polar/resend)
- [`src/teams/datastar/postgres/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/postgres/polar/smtp)
- [`src/teams/datastar/postgres/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/postgres/stripe/resend)
- [`src/teams/datastar/postgres/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/postgres/stripe/smtp)
- [`src/teams/datastar/sqlite/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/sqlite/creem/resend)
- [`src/teams/datastar/sqlite/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/sqlite/creem/smtp)
- [`src/teams/datastar/sqlite/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/sqlite/polar/resend)
- [`src/teams/datastar/sqlite/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/sqlite/polar/smtp)
- [`src/teams/datastar/sqlite/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/sqlite/stripe/resend)
- [`src/teams/datastar/sqlite/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/datastar/sqlite/stripe/smtp)
- [`src/teams/headless/postgres/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/postgres/creem/resend)
- [`src/teams/headless/postgres/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/postgres/creem/smtp)
- [`src/teams/headless/postgres/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/postgres/polar/resend)
- [`src/teams/headless/postgres/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/postgres/polar/smtp)
- [`src/teams/headless/postgres/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/postgres/stripe/resend)
- [`src/teams/headless/postgres/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/postgres/stripe/smtp)
- [`src/teams/headless/sqlite/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/sqlite/creem/resend)
- [`src/teams/headless/sqlite/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/sqlite/creem/smtp)
- [`src/teams/headless/sqlite/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/sqlite/polar/resend)
- [`src/teams/headless/sqlite/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/sqlite/polar/smtp)
- [`src/teams/headless/sqlite/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/sqlite/stripe/resend)
- [`src/teams/headless/sqlite/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/headless/sqlite/stripe/smtp)
- [`src/teams/htmx/postgres/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/postgres/creem/resend)
- [`src/teams/htmx/postgres/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/postgres/creem/smtp)
- [`src/teams/htmx/postgres/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/postgres/polar/resend)
- [`src/teams/htmx/postgres/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/postgres/polar/smtp)
- [`src/teams/htmx/postgres/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/postgres/stripe/resend)
- [`src/teams/htmx/postgres/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/postgres/stripe/smtp)
- [`src/teams/htmx/sqlite/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/sqlite/creem/resend)
- [`src/teams/htmx/sqlite/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/sqlite/creem/smtp)
- [`src/teams/htmx/sqlite/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/sqlite/polar/resend)
- [`src/teams/htmx/sqlite/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/sqlite/polar/smtp)
- [`src/teams/htmx/sqlite/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/sqlite/stripe/resend)
- [`src/teams/htmx/sqlite/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/htmx/sqlite/stripe/smtp)
- [`src/teams/svelte/postgres/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/postgres/creem/resend)
- [`src/teams/svelte/postgres/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/postgres/creem/smtp)
- [`src/teams/svelte/postgres/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/postgres/polar/resend)
- [`src/teams/svelte/postgres/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/postgres/polar/smtp)
- [`src/teams/svelte/postgres/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/postgres/stripe/resend)
- [`src/teams/svelte/postgres/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/postgres/stripe/smtp)
- [`src/teams/svelte/sqlite/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/sqlite/creem/resend)
- [`src/teams/svelte/sqlite/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/sqlite/creem/smtp)
- [`src/teams/svelte/sqlite/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/sqlite/polar/resend)
- [`src/teams/svelte/sqlite/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/sqlite/polar/smtp)
- [`src/teams/svelte/sqlite/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/sqlite/stripe/resend)
- [`src/teams/svelte/sqlite/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/teams/svelte/sqlite/stripe/smtp)

</details>

<details>
<summary>No teams (48 branches)</summary>

- [`src/no-teams/datastar/postgres/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/postgres/creem/resend)
- [`src/no-teams/datastar/postgres/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/postgres/creem/smtp)
- [`src/no-teams/datastar/postgres/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/postgres/polar/resend)
- [`src/no-teams/datastar/postgres/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/postgres/polar/smtp)
- [`src/no-teams/datastar/postgres/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/postgres/stripe/resend)
- [`src/no-teams/datastar/postgres/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/postgres/stripe/smtp)
- [`src/no-teams/datastar/sqlite/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/sqlite/creem/resend)
- [`src/no-teams/datastar/sqlite/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/sqlite/creem/smtp)
- [`src/no-teams/datastar/sqlite/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/sqlite/polar/resend)
- [`src/no-teams/datastar/sqlite/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/sqlite/polar/smtp)
- [`src/no-teams/datastar/sqlite/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/sqlite/stripe/resend)
- [`src/no-teams/datastar/sqlite/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/datastar/sqlite/stripe/smtp)
- [`src/no-teams/headless/postgres/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/postgres/creem/resend)
- [`src/no-teams/headless/postgres/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/postgres/creem/smtp)
- [`src/no-teams/headless/postgres/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/postgres/polar/resend)
- [`src/no-teams/headless/postgres/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/postgres/polar/smtp)
- [`src/no-teams/headless/postgres/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/postgres/stripe/resend)
- [`src/no-teams/headless/postgres/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/postgres/stripe/smtp)
- [`src/no-teams/headless/sqlite/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/sqlite/creem/resend)
- [`src/no-teams/headless/sqlite/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/sqlite/creem/smtp)
- [`src/no-teams/headless/sqlite/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/sqlite/polar/resend)
- [`src/no-teams/headless/sqlite/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/sqlite/polar/smtp)
- [`src/no-teams/headless/sqlite/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/sqlite/stripe/resend)
- [`src/no-teams/headless/sqlite/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/headless/sqlite/stripe/smtp)
- [`src/no-teams/htmx/postgres/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/postgres/creem/resend)
- [`src/no-teams/htmx/postgres/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/postgres/creem/smtp)
- [`src/no-teams/htmx/postgres/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/postgres/polar/resend)
- [`src/no-teams/htmx/postgres/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/postgres/polar/smtp)
- [`src/no-teams/htmx/postgres/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/postgres/stripe/resend)
- [`src/no-teams/htmx/postgres/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/postgres/stripe/smtp)
- [`src/no-teams/htmx/sqlite/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/sqlite/creem/resend)
- [`src/no-teams/htmx/sqlite/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/sqlite/creem/smtp)
- [`src/no-teams/htmx/sqlite/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/sqlite/polar/resend)
- [`src/no-teams/htmx/sqlite/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/sqlite/polar/smtp)
- [`src/no-teams/htmx/sqlite/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/sqlite/stripe/resend)
- [`src/no-teams/htmx/sqlite/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/htmx/sqlite/stripe/smtp)
- [`src/no-teams/svelte/postgres/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/postgres/creem/resend)
- [`src/no-teams/svelte/postgres/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/postgres/creem/smtp)
- [`src/no-teams/svelte/postgres/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/postgres/polar/resend)
- [`src/no-teams/svelte/postgres/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/postgres/polar/smtp)
- [`src/no-teams/svelte/postgres/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/postgres/stripe/resend)
- [`src/no-teams/svelte/postgres/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/postgres/stripe/smtp)
- [`src/no-teams/svelte/sqlite/creem/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/sqlite/creem/resend)
- [`src/no-teams/svelte/sqlite/creem/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/sqlite/creem/smtp)
- [`src/no-teams/svelte/sqlite/polar/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/sqlite/polar/resend)
- [`src/no-teams/svelte/sqlite/polar/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/sqlite/polar/smtp)
- [`src/no-teams/svelte/sqlite/stripe/resend`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/sqlite/stripe/resend)
- [`src/no-teams/svelte/sqlite/stripe/smtp`](https://github.com/igolaizola/goilerplate-src/tree/src/no-teams/svelte/sqlite/stripe/smtp)

</details>

## License

Goilerplate v4’s generated apps use 0BSD, which requires no license notice. Snapshots ship without a top-level `LICENSE` file and retain any third-party notices supplied by the generator. [Upstream 0BSD license](https://github.com/axadrn/goilerplate/blob/HEAD/LICENSE-0BSD)
