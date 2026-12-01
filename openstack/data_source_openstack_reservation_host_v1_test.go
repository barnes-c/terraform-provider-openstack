package openstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccReservationV1HostDataSource_basic(t *testing.T) {
	hypervisorHostname := testAccReservationV1HypervisorHostname(t)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckAdminOnly(t)
			testAccPreCheckReservation(t)
		},
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccReservationV1HostDataSourceBasic(hypervisorHostname),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"data.openstack_reservation_host_v1.by_hostname", "id",
						"openstack_reservation_host_v1.host_1", "id"),
					resource.TestCheckResourceAttrPair(
						"data.openstack_reservation_host_v1.by_id", "hypervisor_hostname",
						"openstack_reservation_host_v1.host_1", "hypervisor_hostname"),
					resource.TestCheckResourceAttr("data.openstack_reservation_host_v1.by_hostname", "extra_capabilities.gpu", "a100"),
					resource.TestCheckResourceAttrPair(
						"data.openstack_reservation_host_v1.by_id", "vcpus",
						"openstack_reservation_host_v1.host_1", "vcpus"),
				),
			},
		},
	})
}

func testAccReservationV1HostDataSourceBasic(hypervisorHostname string) string {
	return fmt.Sprintf(`
%s

data "openstack_reservation_host_v1" "by_hostname" {
  hypervisor_hostname = openstack_reservation_host_v1.host_1.hypervisor_hostname
}

data "openstack_reservation_host_v1" "by_id" {
  host_id = openstack_reservation_host_v1.host_1.id
}
`, testAccReservationV1HostBasic(hypervisorHostname))
}
