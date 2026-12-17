# Linode Inventory SDK

A small Go client for reading compute instance and region details through the Linode API v4. The package uses the Go standard library and does not create or change cloud resources.

## Requirements

- Go 1.27 or newer
- A personal access token with the `linodes:read_only` scope for instance requests

## Install

```sh
go get github.com/sharanyasharma8/Linode-Inventory-SDK
```

## Quick start

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    linode "github.com/sharanyasharma8/Linode-Inventory-SDK"
)

func main() {
    client, err := linode.NewClient(os.Getenv("LINODE_TOKEN"))
    if err != nil {
        log.Fatal(err)
    }

    instances, err := client.ListAllInstances(context.Background(), linode.ListOptions{})
    if err != nil {
        log.Fatal(err)
    }

    for _, instance := range instances {
        fmt.Println(instance.ID, instance.Label, instance.Region, instance.Status)
    }
}
```

Set `LINODE_TOKEN` in your environment before running the program. Never commit a token to source control.

## Supported methods

- `NewClient` creates an authenticated client.
- `ListInstances` retrieves one page of instances.
- `ListAllInstances` reads every page.
- `GetInstance` retrieves one instance by ID.
- `ListRegions` retrieves available regions.

`ListOptions` supports a page number, a page size from 25 to 500, and a JSON filter map. Filters are sent in the `X-Filter` header.

## Client options

```go
client, err := linode.NewClient(
    token,
    linode.WithBaseURL("https://api.linode.com/v4"),
    linode.WithUserAgent("my-inventory/1.0"),
    linode.WithMaxRetries(2),
)
```

`WithHTTPClient` accepts a custom `*http.Client`. This is useful for tests and for setting a different timeout. The default client timeout is 30 seconds.

Every request accepts a `context.Context`. Cancellation and deadlines are passed to the HTTP request.

## Errors and retries

HTTP errors are returned as `*APIError`. Use `errors.As` to read its status code and structured reasons. Use `errors.Is` with `ErrUnauthorized`, `ErrPermissionDenied`, `ErrNotFound`, `ErrValidation`, `ErrRateLimited`, or `ErrServer` to check common status groups.

GET requests retry up to the configured maximum for HTTP 429, 502, 503, and 504. The client checks `Retry-After` and `X-RateLimit-Reset`, uses a short backoff when those headers are absent, and stops rather than waiting longer than 30 seconds for one retry. Context cancellation interrupts a retry wait. Set `WithMaxRetries(0)` to disable retries.

## Run the example

```sh
export LINODE_TOKEN="your-read-only-token"
go run ./examples/list-instances
```

The example only lists resources. It does not provision or modify them.

## Tests

All tests use `httptest.Server`; no live account or cloud resources are needed.

```sh
gofmt -w .
go vet ./...
go test ./...
go test -race ./...
go build ./...
```

The GitHub Actions workflow runs the same checks on pushes and pull requests.
