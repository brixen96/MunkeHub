# MunkeHub — repo instructions

Private guild hub for **Munkeklubben** (World of Warcraft: Forever, RPPVP). Emil + friends only.
Never public, never commercial, no multi-tenant, no billing, no marketing pages.

## Layout

| Part | Folder | Stack |
|---|---|---|
| API | `api/` | Go 1.26, Gin, SQLite, SSE |
| Website | `web/` | Vue 3, vue-cli/webpack |
| Addon | `addon/MunkeHub/` | Lua + TOC/XML, Interface `16001` |
| Helper | `helper/` | Go, reads SavedVariables, POSTs to API |
| Admin | `admin/` | Go CLI |
| Scripts | `scripts/` | PowerShell + Node `.mjs` test/probe scripts |

`data/`, `icons/`, `api/icons/`, `api/mv/`, `api/charmodels/`, `api/talents/` are runtime caches — never edit, never commit.

## Build & test

```powershell
# API
go -C api build -o munkehub-api.exe .

# Web
cd web; npx vue-cli-service build --no-clean

# Helper
go -C helper build -o munkehub-helper.exe .

# Addon -> game folder
./scripts/sync-addon.ps1
```

Test the API on a throwaway port/DB:

```powershell
$env:MUNKEHUB_DB="api/test.db"; $env:MUNKEHUB_PORT="4711"; $env:MUNKEHUB_ADMIN_TOKEN="testadmin"
go -C api run .
powershell -File scripts\test-rp-ownership.ps1
```

## Version bump checklist

A release touches **five** places — all must match:

1. `api/main.go` → `const version = "x.y.z"`
2. `web/src/api.js` → `export const WEB_VERSION = "x.y.z"`
3. `web/src/changelog.js` → new top entry
4. `addon/MunkeHub/MunkeHub.toc` → `## Version:` (only when addon changes)
5. `helper/main.go` → `version` (only when helper changes; must match `helperVersion` in `api/main.go`)

## Docker push

```powershell
docker buildx build --platform linux/amd64 -t brix1337/munkehub-api:x.y.z -t brix1337/munkehub-api:latest --push ./api
docker buildx build --platform linux/amd64 -t brix1337/munkehub-web:x.y.z -t brix1337/munkehub-web:latest --push ./web
```

Verify: `docker buildx imagetools inspect brix1337/munkehub-api:latest --format '{{json .Manifest.MediaType}}'` → must be `application/vnd.oci.image.index.v1+json`.

## Conventions

- **Ownership model:** RP tables carry `token_id`; `0` = unclaimed (anyone may claim/delete). Admin bypass when `tokenID == 0`.
- **Migrations:** `CREATE TABLE IF NOT EXISTS` + a loop of `ALTER TABLE ... ADD COLUMN` that ignores errors containing `"duplicate column"`.
- **Addon:** every `.lua`/`.xml` must be listed in the TOC or it silently never loads. SavedVariables file is named after the **addon folder** (`MunkeHub.lua`), not the `## SavedVariables:` variable.
- **Deployment:** single Linux home server, Docker Compose / Portainer, port-forwarded. Friends-only, plain HTTP accepted — do not propose TLS or auth hardening unless asked.
- **Secrets:** never commit tokens, LAN addresses, or server details. Addon code may be shared with the guild.

## Reporting

Use ✅/⚠️/🔴 tables with file paths. Keep answers short and direct, simple English.
Surface costs, numbers, and implications proactively.
