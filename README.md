# go-api

A tiny HTTP API built with only the Go standard library (`net/http`, `encoding/json`). No third-party dependencies.

## Run

```sh
go run .
```

The server listens on `http://localhost:8080`.

## Endpoints

### `GET /ping`

```sh
curl -i http://localhost:8080/ping
# {"message":"pong"}
```

### `POST /echo`

Returns the JSON you send. Bodies are limited to 1 MB.

```sh
curl -X POST http://localhost:8080/echo -d '{"name":"gopher"}'
# {"name":"gopher"}
```

Errors:

```sh
# Invalid JSON (or a body over 1 MB) -> 400
curl -i -X POST http://localhost:8080/echo -d 'not json'

# Unsupported method -> 405
curl -i http://localhost:8080/echo
```

## Logging

Every request is logged with its method, path and duration, e.g. `GET /ping 41µs`.

## Test

```sh
go test ./...
go vet ./...
```
