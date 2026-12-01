---
subcategory: "Reservation / Blazar"
layout: "openstack"
page_title: "OpenStack: openstack_reservation_host_v1"
sidebar_current: "docs-openstack-reservation-host-v1"
description: |-
  Manages a Blazar V1 host resource within OpenStack.
---

# openstack\_reservation\_host\_v1

Manages a Blazar V1 host resource within OpenStack.

Enrolling a compute host adds it to the Blazar freepool, so it can be reserved
by leases. Nova no longer schedules regular servers on an enrolled host.

~> **Note:** This usually requires admin privileges.

## Example Usage

```hcl
resource "openstack_reservation_host_v1" "host_1" {
  name = "compute-1.example.com"

  extra_capabilities = {
    gpu  = "a100"
    rack = "r1"
  }
}
```

## Argument Reference

The following arguments are supported:

* `region` - (Optional) The region in which to obtain the V1 Reservation client.
    If omitted, the `region` argument of the provider is used. Changing this
    enrols a new host.

* `name` - (Required) The Nova hypervisor hostname or ID of the host to enrol.
    Changing this enrols a new host.

* `extra_capabilities` - (Optional) A map of operator-defined capabilities of
    the host. Leases can select hosts on them with `resource_properties`.
    Removing a capability requires Blazar 2026.2 (Hibiscus) or later; older
    releases can only add or change capabilities.

## Attributes Reference

The following attributes are exported:

* `id` - The Blazar ID of the host. It differs from the Nova hypervisor ID.
* `region` - See Argument Reference above.
* `name` - See Argument Reference above.
* `extra_capabilities` - See Argument Reference above.
* `hypervisor_hostname` - The name Nova knows the hypervisor by.
* `hypervisor_type` - The virtualisation technology of the hypervisor.
* `hypervisor_version` - The version of the hypervisor software.
* `service_name` - The name of the nova-compute service running on the host.
* `vcpus` - The number of VCPUs of the host.
* `cpu_info` - The hypervisor's description of the host CPU, as JSON.
* `memory_mb` - The amount of memory of the host in MB.
* `local_gb` - The amount of local disk of the host in GB.
* `availability_zone` - The availability zone of the host.
* `status` - The status of the host.
* `reservable` - Whether the host can be allocated to new reservations.
* `created_at` - The time at which the host was enrolled.
* `updated_at` - The time at which the host was last updated.

## Import

Hosts can be imported using the Blazar `id`, e.g.

```shell
terraform import openstack_reservation_host_v1.host_1 1
```
