# PS5 Update Server

OpenPak's PS5 Update Server.

| | |
| --- | --- |
| Network | PlayStation 5 |
| Role | Answers every firmware update check with "no update available" so consoles stay on their current firmware |
| Used by | PlayStation 5 (`pc.ps5.update.playstation.net`, `fus01.ps5.update.playstation.net`, similar hosts) |
| Image | `ghcr.io/openpak/ps5-update` |
| Licence | AGPL-3.0-only |

## What it serves

| Endpoint | What |
| --- | --- |
| `GET /update/ps4/list/<region>/ps4-updatelist.xml` | PS4-style list naming the current version, no image |
| `GET /update/ps5/...` | catch-all: same list; any `.PUP` path is 404 |
| `GET /healthz` | health check |

Everything else is 404. Every request is logged (host, path, query) to learn the real PS5 paths.

## Run

```sh
GOWORK=off go run ./cmd/ps5-update     # listens on :8080
curl -i http://127.0.0.1:8080/update/ps4/list/us/ps4-updatelist.xml
```

## Docs

- [Protocol](docs/protocol.md)
- [Deploy](docs/deploy.md)

## Licence

AGPL-3.0-only. See [LICENSE](LICENSE).
