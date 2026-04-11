# Terraform Provider: IPAM

[![Tests](https://github.com/freefair/terraform-provider-ipam/actions/workflows/test.yml/badge.svg)](https://github.com/freefair/terraform-provider-ipam/actions/workflows/test.yml)
[![Registry](https://img.shields.io/badge/terraform-registry-blueviolet)](https://registry.terraform.io/providers/freefair/ipam/latest)

IP address management for Terraform. Allocates IP addresses from defined network ranges, fully managed in the Terraform state — no external database, API, or binary required.

Replaces patterns like `data "external"` + `local-exec` provisioners with proper Terraform resources that have a full CRUD lifecycle.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.26 (to build the provider)

## Installation

```hcl
terraform {
  required_providers {
    ipam = {
      source  = "freefair/ipam"
      version = "~> 0.1"
    }
  }
}
```

## Usage

Define a network range with `ipam_network`, then allocate individual addresses with `ipam_ip`:

```hcl
resource "ipam_network" "k8s" {
  first_ip = "10.0.1.1"
  last_ip  = "10.0.1.254"
}

resource "ipam_ip" "cp1" {
  network_id = ipam_network.k8s.id
  host       = "cp-1"
}

resource "ipam_ip" "cp2" {
  network_id = ipam_network.k8s.id
  host       = "cp-2"
}

resource "ipam_ip" "worker1" {
  network_id = ipam_network.k8s.id
  host       = "worker-1"
}

output "ips" {
  value = {
    cp1     = ipam_ip.cp1.ip_address
    cp2     = ipam_ip.cp2.ip_address
    worker1 = ipam_ip.worker1.ip_address
  }
}
```

## Resources

| Resource | Description |
|----------|-------------|
| [ipam_network](docs/resources/network.md) | Defines an IP address range for allocation |
| [ipam_ip](docs/resources/ip.md) | Allocates a single IP address from a network range |

Full documentation is available on the [Terraform Registry](https://registry.terraform.io/providers/freefair/ipam/latest/docs).

## How It Works

The provider maintains an in-memory allocation tracker during each Terraform run:

1. Terraform calls `Read` on all existing `ipam_ip` resources first, registering their IPs as allocated.
2. `Create` on new `ipam_ip` resources finds the next free IP in the range.
3. Allocations are **stable** — once assigned, an IP stays with its host. Removing other hosts does not shift existing allocations.

No external state is needed. Everything lives in the Terraform state file.

## Developing the Provider

### Building

```bash
make build
```

### Testing

Run unit tests:

```bash
make test
```

Run acceptance tests (requires Terraform binary):

```bash
make testacc
```

### Additional Targets

```bash
make vet    # Run go vet
make fmt    # Format code with gofmt
```

### Using a Local Build

To use a locally built provider, add a `dev_overrides` block to your `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "freefair/ipam" = "/path/to/go/bin"
  }
  direct {}
}
```

Then build and install:

```bash
make install
```

### Releasing

Releases are automated via GitHub Actions and [GoReleaser](https://goreleaser.com/). Push a tag to trigger a release:

```bash
git tag v0.1.0
git push origin v0.1.0
```

Binaries are built for Linux, macOS, Windows (amd64/arm64) and FreeBSD (amd64).

## License

[MIT](LICENSE)
