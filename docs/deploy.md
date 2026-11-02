# Deploy: ps5-update

OpenPak's DNS sends `*.ps5.update.playstation.net` to OpenPak; the reverse proxy forwards those Host names
(plain HTTP, and HTTPS where the console insists, terminated by the proxy with the OpenPak CA) to this service on
`PS5_ADDR`. The service does not look at the Host header.

## Run

```sh
cp example.env .env
set -a; source .env; set +a
GOWORK=off go run ./cmd/ps5-update
```

```sh
GOWORK=off go test ./...
GOWORK=off go vet ./... && gofmt -l .
docker build -t ps5-update .
```

## Configuration

| Variable | Required | Default | Meaning |
|---|---|---|---|
| `PS5_ADDR` | no | `:8080` | HTTP listen address |
| `PS5_UPDATE_VERSION` | no | `13.60` | version announced when the console reports none (`NN.NN` or `NN.NN.NN`) |
| `PS5_LOG_LEVEL` | no | `info` | debug, info, warn, error |

The other `PS5_*` variables of ps5-common are accepted and ignored.

## Release

Tag `v*.*.*` publishes `ghcr.io/openpak/ps5-update`; deployed hosts auto-update from it. `vendor/` is committed
(`go mod vendor` after changing ps5-common).
