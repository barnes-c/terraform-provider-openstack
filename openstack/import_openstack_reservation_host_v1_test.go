package openstack

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccReservationV1Host_importBasic(t *testing.T) {
	hypervisorHostname := testAccReservationV1HypervisorHostname(t)

	resourceName := "openstack_reservation_host_v1.host_1"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
			testAccPreCheckReservation(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckReservationV1HostDestroy(t.Context()),
		Steps: []resource.TestStep{
			{
				Config: testAccReservationV1HostBasic(hypervisorHostname),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
