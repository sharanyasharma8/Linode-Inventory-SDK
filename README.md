# Linode Inventory SDK

A typed, read-only Go SDK for retrieving compute inventory through the Linode API v4. The client provides authenticated access to instance listings, individual instance details, and available region metadata.

The SDK includes automatic pagination, JSON-based instance filters, configurable HTTP transport, context-aware requests, structured API errors, and bounded retries for transient responses. It uses the Go standard library and has no third-party runtime dependencies.

The client sends GET requests only. It does not create, update, or delete cloud resources.

## Capabilities

- Instance inventory: list a page of instances, retrieve all pages, or fetch an instance by ID.
- Region metadata: retrieve available regions, including their capabilities and status.
- Pagination: configure page number and page size, with a default page size of 100 and supported values from 25 to 500.
- Filtering: pass JSON-compatible filter values through the API's `X-Filter` request header.
- Authentication: send the access token using bearer authentication.
- Request control: pass a context to every request and supply a custom HTTP client, base URL, and user agent.
- Resilience: retry transient HTTP 429, 502, 503, and 504 responses, respecting rate-limit retry headers where available.
- Error handling: inspect structured API error details or use sentinel errors with `errors.Is`.

## Requirements

- Go 1.27.0 or newer.
- An API access token with read-only permission for the endpoints you intend to use.

Set the token in the `LINODE_TOKEN` environment variable. Do not commit access tokens or other credentials to source control.

## Installation

```sh
go get github.com/sharanyasharma8/Linode-Inventory-SDK
```

## Quick start

The following example lists all compute instances and prints their identifiers, labels, regions, and statuses.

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
    token := os.Getenv("LINODE_TOKEN")
    if token == "" {
        log.Fatal("set LINODE_TOKEN before running this example")
    }

    client, err := linode.NewClient(token)
    if err != nil {
        log.Fatal(err)
    }

    instances, err := client.ListAllInstances(context.Background(), linode.ListOptions{})
    if err != nil {
        log.Fatal(err)
    }

    for _, instance := range instances {
        fmt.Printf("%d %s %s %s\n", instance.ID, instance.Label, instance.Region, instance.Status)
    }
}
```

Run the example from the repository root:

```sh
export LINODE_TOKEN="your-read-only-token"
go run ./examples/list-instances
```

The example performs read operations only. It does not provision or modify resources.

## API coverage

The SDK currently exposes these methods:

| Method | Purpose |
| --- | --- |
| `ListInstances` | Retrieve one page of compute instances. |
| `ListAllInstances` | Retrieve every page of compute instances. |
| `GetInstance` | Retrieve one instance by its numeric ID. |
| `ListRegions` | Retrieve available regions and their metadata. |

Instance responses are decoded into typed `Instance` and `InstanceSpecs` values. The data includes the instance ID, label, region, type, status, IPv4 addresses, creation and update timestamps, and disk, memory, transfer, vCPU, and GPU specifications.

Region responses are decoded into typed `Region` values with the region ID, label, country, capabilities, status, and site type.

## Pagination and filtering

Use `ListOptions` to configure instance listings.

- `Page` selects the page to retrieve. A value of 0 uses page 1.
- `PageSize` selects the number of results per page. A value of 0 uses 100. Supported explicit values are 25 through 500.
- `Filter` accepts a JSON-compatible map that is serialized and sent in the `X-Filter` header.

For example:

```go
opts := linode.ListOptions{
    Page:     1,
    PageSize: 50,
    Filter: map[string]any{
        "status": "running",
    },
}

page, err := client.ListInstances(ctx, opts)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Returned %d instances across %d pages\n", page.Results, page.Pages)
```

Use `ListAllInstances` when the caller needs all matching instances rather than one page. It follows the page count returned by the API and preserves the supplied page size and filter.

## Client configuration

Client behavior can be customized with options passed to `NewClient`.

```go
client, err := linode.NewClient(
    token,
    linode.WithBaseURL("https://api.linode.com/v4"),
    linode.WithUserAgent("inventory-service/1.0"),
    linode.WithMaxRetries(2),
)
if err != nil {
    log.Fatal(err)
}
```

Available options:

- `WithBaseURL` sets a custom HTTP or HTTPS API base URL. The default is `https://api.linode.com/v4`.
- `WithHTTPClient` supplies a custom `*http.Client`. Use it to configure transport behavior, proxies, or a different timeout. The default client timeout is 30 seconds.
- `WithUserAgent` sets the request user agent. The SDK uses its own default when this option is omitted.
- `WithMaxRetries` sets the maximum number of retries for retryable responses. The default is 2, and accepted values range from 0 to 5. Set it to 0 to disable retries.

Every API method accepts a `context.Context`. Request cancellation and deadlines are propagated to the outgoing HTTP request.

## Retry behavior

GET requests are retried for HTTP 429, 502, 503, and 504 responses. The client uses `Retry-After` and `X-RateLimit-Reset` when those headers provide a usable delay. If neither header provides a delay, it uses a short exponential backoff.

The client will not wait longer than 30 seconds for a single retry. If the requested delay exceeds that limit, the API error is returned without waiting. Context cancellation interrupts a retry wait.

## Error handling

HTTP failures are returned as `*APIError`. The error contains the HTTP status code and any structured field and reason details returned by the API.

Use `errors.As` to inspect the API error. This example is a standalone helper:

```go
package main

import (
    "errors"
    "fmt"

    linode "github.com/sharanyasharma8/Linode-Inventory-SDK"
)

func printAPIError(err error) {
    var apiErr *linode.APIError
    if errors.As(err, &apiErr) {
        fmt.Println("HTTP status:", apiErr.StatusCode)
        for _, reason := range apiErr.Errors {
            fmt.Println(reason.Field, reason.Reason)
        }
    }
}
```

Use `errors.Is` to check common response categories:

| Sentinel error | HTTP status |
| --- | --- |
| `ErrUnauthorized` | 401 |
| `ErrPermissionDenied` | 403 |
| `ErrNotFound` | 404 |
| `ErrValidation` | 422 |
| `ErrRateLimited` | 429 |
| `ErrServer` | 5xx |

Other failures, including transport errors, request cancellation, response decoding failures, and invalid client options, are returned as ordinary Go errors with contextual messages.

## Tests and quality checks

The test suite uses `httptest.Server` to exercise HTTP requests, response decoding, pagination, filters, error mapping, retry behavior, timeouts, and context cancellation. Tests do not require a live account, access token, or cloud resources.

Run the checks locally from the repository root:

```sh
test -z "$(gofmt -l .)"
go vet ./...
go test ./...
go test -race ./...
go build ./...
```

The GitHub Actions workflow runs the same formatting, vet, unit test, race test, and build checks using Go 1.27.5.

## Repository layout

```text
client.go                    HTTP client, authentication, and request handling
errors.go                    Structured API errors and error categories
instances.go                 Instance models and instance endpoints
options.go                   Client configuration options
pagination.go                Pagination and filter options
regions.go                   Region model and region endpoint
examples/list-instances/     Runnable inventory example
```

## License

This project is released under the MIT License.

Link: https://github.com/sharanyasharma8/Linode-Inventory-SDK
Link: https://github.com/sharanyasharma8/Linode-Inventory-SDK/blob/main/LICENSE
