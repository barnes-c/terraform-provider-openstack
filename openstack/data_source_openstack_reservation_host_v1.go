package openstack

import (
	"context"
	"maps"

	"github.com/gophercloud/gophercloud/v2/openstack/reservation/v1/hosts"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceReservationHostV1() *schema.Resource {
	s := map[string]*schema.Schema{
		"region": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},

		"host_id": {
			Type:          schema.TypeString,
			Optional:      true,
			Computed:      true,
			ConflictsWith: []string{"hypervisor_hostname"},
		},

		"extra_capabilities": {
			Type:     schema.TypeMap,
			Computed: true,
			Elem:     &schema.Schema{Type: schema.TypeString},
		},
	}

	maps.Copy(s, reservationHostV1ComputedSchema())

	s["hypervisor_hostname"] = &schema.Schema{
		Type:          schema.TypeString,
		Optional:      true,
		Computed:      true,
		ConflictsWith: []string{"host_id"},
	}

	return &schema.Resource{
		ReadContext: dataSourceReservationHostV1Read,
		Schema:      s,
	}
}

func dataSourceReservationHostV1Read(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	config := meta.(*Config)

	reservationClient, err := config.ReservationV1Client(ctx, GetRegion(d, config))
	if err != nil {
		return diag.Errorf("Error creating OpenStack reservation client: %s", err)
	}

	var host *hosts.Host

	if v, ok := d.GetOk("host_id"); ok {
		host, err = hosts.Get(ctx, reservationClient, v.(string)).Extract()
		if err != nil {
			return diag.Errorf("Unable to retrieve openstack_reservation_host_v1 %s: %s", v, err)
		}
	} else {
		allPages, err := hosts.List(reservationClient, hosts.ListOpts{}).AllPages(ctx)
		if err != nil {
			return diag.Errorf("Unable to query openstack_reservation_host_v1: %s", err)
		}

		allHosts, err := hosts.ExtractHosts(allPages)
		if err != nil {
			return diag.Errorf("Unable to retrieve openstack_reservation_host_v1: %s", err)
		}

		hostname := d.Get("hypervisor_hostname").(string)

		var matches []hosts.Host

		for _, h := range allHosts {
			if hostname == "" || h.HypervisorHostname == hostname {
				matches = append(matches, h)
			}
		}

		if len(matches) < 1 {
			return diag.Errorf("Your query returned no results. Please change your search criteria and try again")
		}

		if len(matches) > 1 {
			tflog.Debug(ctx, "Multiple results found", map[string]any{
				"hosts": matches,
			})

			return diag.Errorf("Your query returned more than one result. Please try a more specific search criteria, or use host_id")
		}

		host = &matches[0]
	}

	d.SetId(host.ID)
	d.Set("host_id", host.ID)

	if err := reservationHostV1SetAttributes(d, host, GetRegion(d, config)); err != nil {
		return diag.Errorf("Error setting openstack_reservation_host_v1 %s attributes: %s", host.ID, err)
	}

	return nil
}
