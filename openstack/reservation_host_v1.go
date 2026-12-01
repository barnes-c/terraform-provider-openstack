package openstack

import (
	"fmt"
	"time"

	"github.com/gophercloud/gophercloud/v2/openstack/reservation/v1/hosts"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func reservationHostV1ComputedSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"hypervisor_hostname": {
			Type:     schema.TypeString,
			Computed: true,
		},

		"hypervisor_type": {
			Type:     schema.TypeString,
			Computed: true,
		},

		"hypervisor_version": {
			Type:     schema.TypeInt,
			Computed: true,
		},

		"service_name": {
			Type:     schema.TypeString,
			Computed: true,
		},

		"vcpus": {
			Type:     schema.TypeInt,
			Computed: true,
		},

		"cpu_info": {
			Type:     schema.TypeString,
			Computed: true,
		},

		"memory_mb": {
			Type:     schema.TypeInt,
			Computed: true,
		},

		"local_gb": {
			Type:     schema.TypeInt,
			Computed: true,
		},

		"availability_zone": {
			Type:     schema.TypeString,
			Computed: true,
		},

		"status": {
			Type:     schema.TypeString,
			Computed: true,
		},

		"reservable": {
			Type:     schema.TypeBool,
			Computed: true,
		},

		"created_at": {
			Type:     schema.TypeString,
			Computed: true,
		},

		"updated_at": {
			Type:     schema.TypeString,
			Computed: true,
		},
	}
}

// expandReservationHostV1UpdateExtraCapabilities returns the extra
// capabilities to send on update. Blazar deletes a capability set to null.
func expandReservationHostV1UpdateExtraCapabilities(o, n map[string]any) map[string]any {
	capabilities := make(map[string]any, len(n))

	for k, v := range n {
		if o[k] != v {
			capabilities[k] = v
		}
	}

	for k := range o {
		if _, ok := n[k]; !ok {
			capabilities[k] = nil
		}
	}

	return capabilities
}

func flattenReservationHostV1ExtraCapabilities(in map[string]any) map[string]string {
	out := make(map[string]string, len(in))

	for k, v := range in {
		if s, ok := v.(string); ok {
			out[k] = s
		} else {
			out[k] = fmt.Sprint(v)
		}
	}

	return out
}

func reservationHostV1SetAttributes(d *schema.ResourceData, host *hosts.Host, region string) error {
	d.Set("region", region)
	d.Set("hypervisor_hostname", host.HypervisorHostname)
	d.Set("hypervisor_type", host.HypervisorType)
	d.Set("hypervisor_version", host.HypervisorVersion)
	d.Set("service_name", host.ServiceName)
	d.Set("vcpus", host.VCPUs)
	d.Set("cpu_info", host.CPUInfo)
	d.Set("memory_mb", host.MemoryMB)
	d.Set("local_gb", host.LocalGB)
	d.Set("availability_zone", host.AvailabilityZone)
	d.Set("status", host.Status)
	d.Set("reservable", host.Reservable)
	d.Set("created_at", host.CreatedAt.UTC().Format(time.RFC3339))

	updatedAt := ""
	if host.UpdatedAt != nil {
		updatedAt = host.UpdatedAt.UTC().Format(time.RFC3339)
	}

	d.Set("updated_at", updatedAt)

	if err := d.Set("extra_capabilities", flattenReservationHostV1ExtraCapabilities(host.ExtraCapabilities)); err != nil {
		return fmt.Errorf("Unable to set extra_capabilities: %w", err)
	}

	return nil
}
