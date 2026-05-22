# goilerplate

The complete Go + templ stack to ship production SaaS, plus the full premium block library.

```
boilerplate/   The Go SaaS stack. Start your project here.
blocks/        The full premium block library. Copy-paste any .templ file.
LICENSE        Commercial license terms.
CHANGELOG.md   Release history.
```

Everything ships in this repo. The web UI on goilerplate.com is optional, it's just a browser for previewing blocks before you copy them.

## License

See [LICENSE](./LICENSE). Single / Team / Enterprise tier you bought determines the developer scope. Full terms in the file.

## Start

```bash
cd boilerplate
cp .env.example .env
task dev
```

See `boilerplate/README.md` for setup.

## Blocks

All blocks live in `blocks/`. Copy-paste the .templ files you want into your project.

Live previews on the web: https://goilerplate.com/blocks

## AI coding tools

`blocks/AGENTS.md` ships an auto-generated index of every block, its category, and its purpose. Claude Code, Cursor, Aider, and Continue load it automatically, so your agent can pick the right block without scanning the full library.

## Team setup

Fork this repo into your own GitHub org so the whole team works from your fork. Pull updates from upstream when a new release ships.

```bash
git clone https://github.com/templui/goilerplate.git
cd goilerplate
git remote rename origin upstream
git remote add origin https://github.com/YOUR-ORG/goilerplate.git
git push -u origin main

# Later, pull updates:
git pull upstream main && git push origin main
```

For the web UI (block browser + account portal) share one team inbox like `team@yourcompany.com`. Magic-link logins go there. License caps are honor-system: Team up to 5 devs, Enterprise up to 25.

## Updates

Watch this repo on GitHub to get pinged on new releases.

## Support

hello@axeladrian.com
