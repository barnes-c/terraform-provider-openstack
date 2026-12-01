---
subcategory: "Reservation / Blazar"
layout: "openstack"
page_title: "OpenStack: openstack_reservation_host_v1"
sidebar_current: "docs-openstack-datasource-reservation-host-v1"
description: |-
  Get information on a host in the Blazar V1 freepool.
---

# openstack\_reservation\_host\_v1

Use this data source to get information on a host enrolled in the Blazar V1
freepool.

~> **Note:** This usually requires admin privileges.

## Example Usage

```hcl
data "openstack_reservation_host_v1" "host_1" {
  hypervisor_hostname = "compute-1.example.com"
}
```

## Argument Reference

* `region` - (Optional) The region in which to obtain the V1 Reservation client.
    If omitted, the `region` argument of the provider is used.

* `host_id` - (Optional) The Blazar ID of the host. Conflicts with
    `hypervisor_hostname`.

* `hypervisor_hostname` - (Optional) The name Nova knows the hypervisor by.
    Conflicts with `host_id`.

## Attributes Reference

`id` is set to the Blazar ID of the found host. In addition, the following
attributes are exported:

* `region` - See Argument Reference above.
* `host_id` - See Argument Reference above.
* `hypervisor_hostname` - See Argument Reference above.
* `extra_capabilities` - A map of operator-defined capabilities of the host.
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
