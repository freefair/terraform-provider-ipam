---
page_title: "ipam Provider"
description: |-
  The ipam provider manages IP address allocation from defined network ranges, fully in Terraform state.
---

# ipam Provider

The ipam provider manages IP address allocation from defined network ranges. All allocations are stored in the Terraform state — no external registry, database, or binary is required.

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

resource "ipam_ip" "cp2" {
  network_id = ipam_network.k8s.id
  host       = "cp-2"
}
```

## Provider Configuration

This provider requires no configuration.

```hcl
provider "ipam" {}
```
