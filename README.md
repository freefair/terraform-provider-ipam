# terraform-provider-ipam

A Terraform provider for IP address management (IPAM). Allocates IP addresses from defined network ranges, fully managed in the Terraform state. No external registry, database, or binary required.

## Overview

Replaces patterns like `data "external"` + `local-exec` provisioners with proper Terraform resources that have a full CRUD lifecycle.

## Usage

```hcl
terraform {
  required_providers {
    ipam = {
      source = "freefair/ipam"
    }
  }
}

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

# Use allocated IPs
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
| `ipam_network` | Defines an IP address range for allocation |
| `ipam_ip` | Allocates a single IP from a network range |

## How Allocation Works

The provider tracks allocations in-memory during each Terraform run:

1. `Read()` on existing resources registers their IPs as allocated.
2. `Create()` on new resources finds the next free IP in the range.
3. Allocations are stable: removing a host does not change other hosts' IPs.

## Development

```bash
go build -v .
go test -v ./...
TF_ACC=1 go test -v -timeout 120m ./...
```

## License

MIT
