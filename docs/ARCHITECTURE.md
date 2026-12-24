# Architecture and development

```text
web/src/
  components/  reusable forms, shell, charts and evidence
  views/       route-level pages
  lib/         API, types, localization, display utilities
  styles/      presentation
server/
  cmd/server/  configuration and lifecycle
  internal/api/       authenticated routes and orchestration
  internal/model/     stored entities
  internal/store/     encrypted records, raw samples and aggregation
  internal/notify/    SMTP, signed Webhook and FCM adapters
  internal/backup/    consistent SQLite/key snapshots
deploy/ scripts/ docs/
```

All repositories and Go dependencies use `v0.1.0`, including certificate-lifetime assertions. The maintainer explicitly republished this tag with the current implementation. Release notes are maintained on GitHub, and each repository keeps `CHANGELOG.md` and `CHANGELOG.zh-CN.md` with one section per version.

The Vue web app and Go server are built from this repository. Production builds place the executable and web assets in `dist/`; the server serves the web assets and API from one address.

SQLite documents use AES-GCM with kind/ID as authenticated data. Monitor edits and version history share one transaction. Result IDs are stable per monitor, version, node and scheduled period. Repeated uploads do not add samples; old policies/versions and delayed results cannot replace current state. Leases include the exact monitor and node policy snapshot. All resolved IPs and each redirect are checked before dialing.

中英文界面使用集中词典，服务端错误保留中文说明。网页显示使用实例时区，存储使用 UTC；移动端与桌面端显示设备本地时间。`service` 在初版由 monitor 的名称/分组/标签承载，没有另外强迫用户先建服务层级。

## Developer loop

```sh
# Terminal 1, from the repository root:
cd server
GOWORK=off go run ./cmd/server --listen 127.0.0.1:8080 --data ../data --web ../web/dist
# Terminal 2, from the repository root:
cd web
npm ci
npm run dev
```

Open the URL printed by Vite. The data and initialization token are in the repository-root `data/` directory. Read `data/setup-token` from a third terminal to initialize the administrator. Official scaffolding: `npm create vue@latest` and `go mod init`; package changes use npm/go commands. Use `npm exec --yes npm-check-updates -- -u` when deliberately upgrading ranges, then `npm install`, lint and build. Do not manually edit lockfiles. The TypeScript-native bridge replaces the incompatible compiler integration without downgrading Vue or its lint tooling.

Handwritten modules are kept small; generated package/lock files are not source-module size targets. Add focused tests for security or state transitions that can regress; use actual runtime checks for deployment/client integration. See the shared acceptance record for what has and has not been exercised.

## Module organization

The Vue router owns page composition. Shared presentation stays in `web/src/components`; domain components live in `web/src/features/checks`, `history`, `monitors` and `settings`. Check fields and node compatibility share one catalog supplied by `/api/v1/check-types`. Availability range preferences and the status strip belong to `features/history` and are shared by public status and authenticated monitor details. Network requests and wire models remain in `web/src/lib`.

The contracts module owns check identifiers, continuous/diagnostic classification and required capabilities. The probe registry uses the same identifiers to dispatch executors and advertise capabilities. Transport checks share network policy resolution, pinned socket creation, deadlines and cancellation in `pkg/checks/network.go`; HTTP, DNS and route adapters keep their protocol-specific implementations.
