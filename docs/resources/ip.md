---
page_title: "ipam_ip Resource"
description: |-
  Allocates a single IP address from an ipam_network range.
---

# ipam_ip

Allocates a single IP address from an `ipam_network` range. The allocation is stable — once assigned, the IP remains in the Terraform state across subsequent applies.

## Example Usage

```hcl
resource "ipam_network" "k8s" {
  first_ip = "10.0.1.1"
  last_ip  = "10.0.1.254"
}

resource "ipam_ip" "cp1" {
  network_id = ipam_network.k8s.id
  host       = "cp-1"
}

resource "ipam_ip" "worker1" {
  network_id = ipam_network.k8s.id
  host       = "worker-1"
}
```

## Argument Reference

- `network_id` - (Required) The ID of the `ipam_network` to allocate from. Changes trigger replacement.
- `host` - (Required) A hostname or label identifying this allocation. Changes trigger replacement.

## Attribute Reference

- `id` - The allocation identifier (`network_id/host`).
- `ip_address` - The allocated IPv4 address.

## How Allocation Works

The provider maintains an in-memory tracker during each Terraform run:

1. `Read()` on existing `ipam_ip` resources registers their IPs as allocated.
2. `Create()` on new `ipam_ip` resources finds the next free IP in the range.
3. Terraform calls Read on all existing resources before Create on new ones, so the tracker always knows which IPs are taken.

This means allocations are stable: removing a host does not change other hosts' IPs.
