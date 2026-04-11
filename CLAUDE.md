# terraform-provider-ipam

## Overview

Terraform provider for IP address management. Allocates IPs from defined network ranges, fully in Terraform state.

## Architecture

- `main.go` — Provider entry point
- `internal/provider/provider.go` — Provider definition, creates shared `allocationTracker`, registers resources
- `internal/provider/tracker.go` — In-memory allocation tracker (thread-safe via `sync.Mutex`)
- `internal/provider/resource_network.go` — `ipam_network` resource (defines IP range)
- `internal/provider/resource_ip.go` — `ipam_ip` resource (allocates from range)
- Uses `terraform-plugin-framework` (not SDKv2)

## Key Design Decisions

- **In-memory tracker**: Provider shares an `allocationTracker` across resources via `resp.ResourceData`.
- **Read-before-Create ordering**: Terraform calls Read on existing resources before Create on new ones, so the tracker knows all allocated IPs before allocating new ones.
- **Stable allocations**: Once assigned, an IP stays in state. Removing other hosts doesn't shift IPs.
- **ForceNew on all inputs**: Both `network_id` and `host` trigger replacement — no in-place update needed.

## Build & Test

```bash
go build -v .
go test -v ./...                           # Unit tests (tracker)
TF_ACC=1 go test -v -timeout 120m ./...    # Acceptance tests
```

## Release

Tag with `vX.Y.Z` to trigger GoReleaser via GitHub Actions. Requires `GPG_PRIVATE_KEY` and `PASSPHRASE` secrets.
