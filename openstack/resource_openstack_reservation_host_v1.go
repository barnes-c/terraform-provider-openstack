package openstack

import (
	"context"
	"maps"

	"github.com/gophercloud/gophercloud/v2/openstack/reservation/v1/hosts"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceReservationHostV1() *schema.Resource {
	s := map[string]*schema.Schema{
		"region": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
			ForceNew: true,
		},

		// Blazar accepts the Nova hypervisor hostname or ID here, and
		// reports the hostname in hypervisor_hostname.
		"name": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},

		"extra_capabilities": {
			Type:     schema.TypeMap,
			Optional: true,
			Elem:     &schema.Schema{Type: schema.TypeString},
		},
	}

	maps.Copy(s, reservationHostV1ComputedSchema())

	return &schema.Resource{
		CreateContext: resourceReservationHostV1Create,
		ReadContext:   resourceReservationHostV1Read,
		UpdateContext: resourceReservationHostV1Update,
		DeleteContext: resourceReservationHostV1Delete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: s,
	}
}

func resourceReservationHostV1Create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	reservationClient, err := config.ReservationV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("Error creating OpenStack reservation client: %s", err)
	}

	createOpts := hosts.CreateOpts{
		Name:              d.Get("name").(string),
		ExtraCapabilities: d.Get("extra_capabilities").(map[string]any),
	}

	tflog.Debug(ctx, "openstack_reservation_host_v1 create options", map[string]any{
		"createOpts": createOpts,
	})

	host, err := hosts.Create(ctx, reservationClient, createOpts).Extract()
	if err != nil {
		return diag.Errorf("Error creating openstack_reservation_host_v1: %s", err)
	}

	d.SetId(host.ID)

	return resourceReservationHostV1Read(ctx, d, meta)
}

func resourceReservationHostV1Read(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	reservationClient, err := config.ReservationV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("Error creating OpenStack reservation client: %s", err)
	}

	host, err := hosts.Get(ctx, reservationClient, d.Id()).Extract()
	if err != nil {
		return diag.FromErr(CheckDeleted(d, err, "Error retrieving openstack_reservation_host_v1"))
	}

	tflog.Debug(ctx, "Retrieved openstack_reservation_host_v1", map[string]any{
		"id":   d.Id(),
		"host": host,
	})

	// name may be a hypervisor ID, so only fill it in on import.
	if d.Get("name").(string) == "" {
		d.Set("name", host.HypervisorHostname)
	}

	if err := reservationHostV1SetAttributes(d, host, GetRegion(d, config)); err != nil {
		return diag.Errorf("Error setting openstack_reservation_host_v1 %s attributes: %s", d.Id(), err)
	}

	return nil
}

func resourceReservationHostV1Update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	reservationClient, err := config.ReservationV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("Error creating OpenStack reservation client: %s", err)
	}

	if d.HasChange("extra_capabilities") {
		o, n := d.GetChange("extra_capabilities")

		updateOpts := hosts.UpdateOpts{
			ExtraCapabilities: expandReservationHostV1UpdateExtraCapabilities(o.(map[string]any), n.(map[string]any)),
		}

		tflog.Debug(ctx, "openstack_reservation_host_v1 update options", map[string]any{
			"id":         d.Id(),
			"updateOpts": updateOpts,
		})

		_, err = hosts.Update(ctx, reservationClient, d.Id(), updateOpts).Extract()
		if err != nil {
			return diag.Errorf("Error updating openstack_reservation_host_v1 %s: %s", d.Id(), err)
		}
	}

	return resourceReservationHostV1Read(ctx, d, meta)
}

func resourceReservationHostV1Delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	reservationClient, err := config.ReservationV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("Error creating OpenStack reservation client: %s", err)
	}

	err = hosts.Delete(ctx, reservationClient, d.Id()).ExtractErr()
	if err != nil {
		return diag.FromErr(CheckDeleted(d, err, "Error deleting openstack_reservation_host_v1"))
	}

	return nil
}
