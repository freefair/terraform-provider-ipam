---
page_title: "ipam_network Resource"
description: |-
  Defines an IP address range from which ipam_ip resources can allocate addresses.
---

# ipam_network

Defines an IP address range from which `ipam_ip` resources can allocate addresses. The range is inclusive on both ends.

## Example Usage

```hcl
resource "ipam_network" "k8s" {
  first_ip = "10.0.1.1"
  last_ip  = "10.0.1.254"
}
```

## Argument Reference

- `first_ip` - (Required) First IP address in the allocation range (inclusive). Changes trigger replacement.
- `last_ip` - (Required) Last IP address in the allocation range (inclusive). Changes trigger replacement.

## Attribute Reference

- `id` - The network identifier (derived from the IP range).
- `size` - Number of available IP addresses in the range.
