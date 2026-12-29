# Unsettled Settlers

A cozy, handcrafted 3D tabletop version of the classic island-settling board game — built for 3–4 friends on different devices, with no signup and no app to install.

Open a table, share one four-character invite code, and play from laptops, tablets, or phones on your network. Every hex, harbor, road, cottage, city, robber, die, and resource card is original artwork rendered live in Three.js, set in **SN Pro**.

![Landing page with the island diorama](docs/screenshots/landing.png)

| During a turn | On a phone |
| --- | --- |
| ![Desktop game view](docs/screenshots/desktop-game.png) | ![Mobile game view](docs/screenshots/mobile-game.png) |

## What's inside

- **The complete 3–4 player base game**: variable 19-hex island, 9 harbors, snake setup with starting resources, dice production, robber and discards on 7, bank/harbor/player trading, all development cards, Longest Road, Largest Army, hidden victory points, and first to 10 VP on their own turn.
- **A stylized, fully 3D tabletop**: layered hex tiles with miniature forests, sheep, wheat, clay hills, snowy peaks and dunes; ceramic number tokens; wooden roads; cottages and towered cities; a cloaked robber; a floating harbor sign on every pier; and real 3D dice that settle on the server's roll.
- **Real multiplayer**: invite code or link, live presence, lobby color choices, host controls, reconnection after refresh, idempotent commands, and rematches that carry every seat into a new lobby.
- **Designed to be understood**: the server sends each player their exact legal targets, the HUD always says what to do next, and a **Choose from list** button mirrors every glowing board target for keyboards, small screens, and anyone who prefers tapping words to hunting pixels.
- **Guest-first identity**: an opaque cookie remembers your seat on that device. No email, password, or account.
- **Durable by default**: Postgres stores every room snapshot and accepted command; an in-memory mode exists for instant demos and tests.

## Play on your LAN

Requirements: Docker with Compose. Nothing else needs to be installed on players' devices.

```bash
cp .env.example .env        # optional; defaults work out of the box
docker compose up --build -d
docker compose logs -f app
```

Find this computer's LAN address, then open it on the device that will host:

```bash
# macOS (Wi-Fi is usually en0)
ipconfig getifaddr en0
# Linux
hostname -I | awk '{print $1}'
```

Use `http://<that-LAN-IP>:8080` (not `localhost`). Docker can't discover the host's LAN IP from inside the container, so the startup banner reminds you of the port and this step.

1. Open the **LAN address** on the host device, enter your name, and choose **Create a table**.
2. In the lobby, use **Copy invite link** or share the four-character code. Friends open the link on their own devices, pick a name, and take a seat.
3. When 3 or 4 players are seated, the host starts the game.

> **Invite links use whatever address is in your browser's URL bar.** If you opened `http://localhost:8080`, a copied link only works on that machine. Open the server via its LAN IP (or later its public HTTPS domain) before copying invites.
>
> If port 8080 is already taken, set `PORT=18088` in `.env` and open `http://<lan-ip>:18088`. Compose publishes that host port; the startup banner shows `HOST_PORT` for you.

When you run the binary directly without Docker, the banner is smarter: it enumerates real host interfaces and prints every LAN URL itself.

Docker Compose runs two services: the Go server (which also serves the embedded web app) and PostgreSQL 18 with a persistent `pgdata` volume. Restarting the app container keeps in-progress games, seats, and cookies. Lobbies expire after 24 hours, active games after 30 days of inactivity, and finished games after 7 days.

### Without Docker (instant demo)

You need Go 1.27+, Node 26+, and pnpm 12+.

```bash
make build                  # builds web/dist, then bin/server
ADDR=:8080 ./bin/server     # no DATABASE_URL → in-memory storage, single process
```

Open `http://localhost:8080`. This mode is perfect for trying the game, but active rooms disappear when the process stops. To use Postgres directly:

```bash
DATABASE_URL='postgres://unsettled:secret@localhost:5432/unsettled?sslmode=disable' ./bin/server
```

The server runs its embedded migrations automatically on startup.

### Local development

```bash
# terminal 1: API + WebSocket server on :8080
ADDR=:8080 go run ./cmd/server

# terminal 2: Vite dev server on :5173 with HMR, proxying /api and WebSockets
cd web && pnpm install && pnpm dev
```

Open `http://localhost:5173`. For a persistent dev database, run `docker compose up -d postgres` and export `DATABASE_URL` pointing at `localhost:5432`.

### Exposing over Cloudflare later

The LAN-first defaults are deliberately HTTP-friendly. When you're ready to share a public HTTPS address:

1. Point a Cloudflare Tunnel (named tunnel or quick tunnel) at `http://localhost:8080`.
2. In `.env`, set `PUBLIC_URL=https://settlers.example.com` and `COOKIE_SECURE=true`.
3. `docker compose up -d` to recreate the app container.

With `PUBLIC_URL` set, session cookies become `Secure`, WebSocket origin checks accept the public host, and the server logs the canonical URL. WebSockets travel over the same origin, so no extra CORS or proxy configuration is needed. Do not put Cloudflare Access in front of the WebSocket endpoint.

## How to play

The in-app **How to play** panel covers everything, briefly:

- **Your turn:** roll the dice → everyone collects from matching hexes (not the robber's hex) → trade → build → end turn.
- **Costs:** Road = brick + lumber · Settlement = brick + lumber + wool + grain · City = 2 grain + 3 ore · Development card = wool + grain + ore.
- **A seven:** anyone holding more than 7 resource cards discards half (rounded down); the roller moves the robber to a different hex and steals one card from a rival beside it.
- **Harbors:** a settlement or city beside a 3:1 harbor trades any resource 3-for-1; a 2:1 harbor does the same for its resource at 2-for-1. Otherwise the bank rate is 4:1.
- **Victory:** settlement 1 VP, city 2 VP, hidden victory point card 1 VP, Longest Road (5+ continuous roads) 2 VP, Largest Army (3+ played knights) 2 VP. First to 10 on their own turn wins.
- **Development cards:** play one per turn, never one bought that same turn; victory point cards are simply counted and stay hidden until the game ends.

## Architecture

```mermaid
flowchart LR
  subgraph Browser["Browser (React 19 SPA)"]
    HUD["HUD: hand, build/trade/dev panels, modals, target list"]
    Scene["Three.js diorama via React Three Fiber"]
    Store["RoomSocket store: WebSocket, reconnect, sequence numbers"]
  end
  subgraph Server["Go 1.27 server (single binary)"]
    HTTP["net/http: REST + static SPA"]
    WS["coder/websocket: live rooms"]
    Hub["room.Hub: lobby, presence, idempotency, rematch"]
    Game["game: pure authoritative rules engine"]
  end
  DB[(PostgreSQL 18)]
  Store <-->|WSS /api/ws/games/CODE| WS
  HTTP --> Hub
  WS --> Hub
  Hub --> Game
  Hub -->|snapshot + accepted command| DB
  HUD & Scene --- Store
```

**Server authority.** The Go engine owns every rule and every random draw. The browser never decides whether a move is legal; each player's view contains only their own hand and development cards, public counts for rivals, and a `legal` section listing the exact vertices, edges, hexes, cards, and actions available to them right now. Hidden victory points stay hidden until the game ends.

**Copy-on-write reducer.** `State.Apply` clones the state, validates, mutates the clone, and returns `(newState, events, error)`. Randomness uses a serializable SplitMix64 stream stored in the state, so snapshots resume without replay and tests are deterministic.

**Rooms without a broker.** Each room serializes commands under a mutex, stages the next snapshot, and saves it with the accepted command in one Postgres transaction before broadcasting. Rejected commands never touch storage. Clients attach a per-player monotonic sequence number: duplicates are acknowledged with the current snapshot, stale numbers get a resync, and rule violations still advance the counter so a retry cannot accidentally apply later.

**Rendering.** The 3D scene is built procedurally from React Three Fiber primitives and small canvas textures painted after the SN Pro font loads: number tokens, harbor signs, dice pips, terrain props, and pieces. Only invisible hit proxies are pickable, which keeps hover raycasts cheap. Camera orbit is constrained, touch controls work, pixel ratio is capped (lower on touch devices), and the whole Three.js chunk is lazy-loaded separately from the 2D shell.

### Stack

| Area | Choice |
| --- | --- |
| Server | Go 1.27, `net/http` ServeMux, `coder/websocket`, `log/slog` |
| Persistence | PostgreSQL 18, `pgx/v5`, sqlc, goose migrations embedded in the binary |
| Web | React 19.3, Vite 8, TypeScript 6 strict, Tailwind CSS 4, TanStack Router + Query, Base UI Dialog, Sonner |
| 3D | Three.js r188, React Three Fiber 9, Drei 10 |
| Font | SN Pro Variable via `@fontsource-variable/sn-pro` (OFL-1.1), self-hosted |
| Quality | golangci-lint + gofumpt, race tests, Biome + ESLint (hooks), Vitest + Testing Library, Playwright |

### Repository layout

```text
cmd/server/              single binary: config, listeners, graceful shutdown
internal/board/          19-hex topology, harbors, balanced variable board generator
internal/game/           rules engine, filtered views, legal hints, events, simulations
internal/room/           lobby, invite codes, WebSocket fan-out, idempotency, rematch
internal/httpapi/        REST, WebSocket upgrade, cookie sessions, SPA serving
internal/store/          Store interface: Postgres and in-memory implementations
internal/rng/            serializable SplitMix64 generator
internal/db/             sqlc-generated queries (do not edit)
db/                      migrations, queries, embedded FS
web/                     React SPA, Three.js scene, protocol.gen.ts, e2e tests
docs/screenshots/        README captures
compose.yaml             app + Postgres for LAN play
```

Protocol types in `web/src/protocol/*.gen.ts` are generated from the Go domain structs with `tygo` (`make proto`); CI fails if they drift.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `ADDR` | `:8080` | Listen address inside the server/container. Binds all interfaces for LAN access. |
| `DATABASE_URL` | empty | Postgres URL. Empty uses in-memory storage (demo/tests). |
| `PUBLIC_URL` | empty | Canonical external origin, e.g. `https://settlers.example.com`. Enables `Secure` cookies when HTTPS and authorizes that host for WebSocket origins. |
| `COOKIE_SECURE` | `false` | Force the `Secure` cookie flag. Keep `false` for plain HTTP LAN play; set `true` behind HTTPS. |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error`. JSON logs go to stdout. |
| `PORT` | `8080` | Host port published by `compose.yaml`. |
| `POSTGRES_DB` / `POSTGRES_USER` / `POSTGRES_PASSWORD` | `unsettled` / `unsettled` / `unsettled-dev-password` | Credentials for the Compose Postgres service. Change the password if you ever expose the database port. |

## Testing

The project aims for confidence at every layer, not just happy-path screenshots.

```bash
# Go: board, rules, simulations, HTTP + real WebSockets, room logic
go test -race -count=1 ./...

# Include the real PostgreSQL snapshot/restart test
TEST_DATABASE_URL='postgres://postgres:postgres@127.0.0.1:55432/unsettled_test?sslmode=disable' \
  go test -race -count=1 ./...

# Web: lint, strict typecheck, 21 Vitest unit/component tests
cd web && pnpm check

# Browser end-to-end with 3–4 independent browser contexts and real WebGL
cd web && pnpm e2e
```

What is covered:

- **Rules engine**: setup snake order and starting resources, distance rule, road connectivity and opponent-building blocking, costs and piece supply limits, bank shortage on production, sevens/discards/stealing, bank and harbor rates, atomic domestic offers, every development card and its timing rules, Longest Road branches/cycles/blocking/tie rules, Largest Army ties, hidden information and endgame reveal, immediate win conditions.
- **Simulation**: 24 complete randomized games (3 and 4 players, 9000-series seeds) with a legal-move agent that builds, trades with the bank, creates and accepts domestic offers, and plays development cards. Every single command is checked for resource conservation, piece conservation, distance rule, settlement-road adjacency, fresh Longest Road/Largest Army evaluation, stale offers, and hidden-information safety.
- **Transport and persistence**: real HTTP + WebSocket integration in `internal/httpapi` covers cookie lifecycle, origin checks, lobby colors/kicks/full tables, duplicate and stale sequence numbers, robber/steal phases, reconnection, and (with `TEST_DATABASE_URL`) a full server restart where three players reconnect to the exact persisted version and the audit trail matches.
- **Playwright**: landing and rules modal, invite join from separate browser identities, color selection, full 12-placement setup (the first settlement is placed by clicking a **projected target on the real 3D canvas**; the rest use the accessible list), roll/robber/steal, action log, build/dev/trade drawers, creating and withdrawing a domestic offer, turn passing, browser refresh recovery, direct-link/no-session handling, invalid and duplicate/full invites, and a mobile layout pass with the compact hand and players sheet.

On macOS the E2E suite uses Chromium's Metal backend; on Linux CI it falls back to SwiftShader, so the same tests run everywhere, just slower.

## Scope and honest limits

- **Base game only**, 3–4 players. No Seafarers, Cities & Knights, 5–6 player extension, scenarios, bots, chat, turn timers, or rankings.
- **Guest identity, not accounts.** Your seat follows the cookie on that browser. Clearing cookies, using private windows, or opening the same game in a second browser creates a new guest, not a second seat. Cookies are `HttpOnly`, `SameSite=Lax`, and `Secure` when served over HTTPS.
- **Single server replica for live rooms.** Horizontal scaling would need a shared pub/sub and sticky WebSockets; Postgres here is for durability and restart recovery, not multi-instance fan-out.
- **LAN-first networking.** Plain HTTP works on a trusted home/office LAN, where the cookie is intentionally not `Secure`. Use Cloudflare (or another TLS proxy) with `PUBLIC_URL` + `COOKIE_SECURE=true` before exposing it outside your network.
- **No official assets or rulebook text.** All tiles, cards, icons, pieces, UI, and wording in this project are original. The game mechanics are inspired by *Settlers of Catan*; CATAN is a trademark of CATAN GmbH. This is an unofficial, non-commercial fan project, not affiliated with or endorsed by CATAN GmbH or Catan Studio.

## Credits

- **SN Pro** by Tobias Whetton and the Supernotes team, licensed under the SIL Open Font License 1.1 — [github.com/supernotes/sn-pro](https://github.com/supernotes/sn-pro), self-hosted via `@fontsource-variable/sn-pro`.
- Built with [Three.js](https://threejs.org/), [React Three Fiber](https://docs.pmnd.rs/react-three-fiber), [Drei](https://github.com/pmndrs/drei), [Tailwind CSS](https://tailwindcss.com/), [Base UI](https://base-ui.com/), [TanStack](https://tanstack.com/), and Go.
- Rules implementation, original 3D art, and app code released under the [MIT License](LICENSE).
