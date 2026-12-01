package openstack

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/reservation/v1/hosts"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccReservationV1Host_basic(t *testing.T) {
	hypervisorHostname := testAccReservationV1HypervisorHostname(t)

	var host hosts.Host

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
				Check: resource.ComposeTestCheckFunc(
					testAccCheckReservationV1HostExists(t.Context(), "openstack_reservation_host_v1.host_1", &host),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "name", hypervisorHostname),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "hypervisor_hostname", hypervisorHostname),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.%", "2"),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.gpu", "a100"),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.rack", "r1"),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "reservable", "true"),
					resource.TestCheckResourceAttrSet("openstack_reservation_host_v1.host_1", "vcpus"),
					resource.TestCheckResourceAttrSet("openstack_reservation_host_v1.host_1", "memory_mb"),
					resource.TestCheckResourceAttrSet("openstack_reservation_host_v1.host_1", "created_at"),
				),
			},
			{
				Config: testAccReservationV1HostUpdate(hypervisorHostname),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckReservationV1HostExists(t.Context(), "openstack_reservation_host_v1.host_1", &host),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.%", "3"),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.gpu", "h100"),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.rack", "r1"),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.nic", "100g"),
				),
			},
		},
	})
}

// Blazar removes an extra capability set to null only since 2026.2.
func TestAccReservationV1Host_removeCapabilities(t *testing.T) {
	testAccSkipReleasesBelow(t, "stable/2026.2")

	hypervisorHostname := testAccReservationV1HypervisorHostname(t)

	var host hosts.Host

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
				Check: resource.ComposeTestCheckFunc(
					testAccCheckReservationV1HostExists(t.Context(), "openstack_reservation_host_v1.host_1", &host),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.%", "2"),
				),
			},
			{
				Config: testAccReservationV1HostOneCapability(hypervisorHostname),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckReservationV1HostExists(t.Context(), "openstack_reservation_host_v1.host_1", &host),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.%", "1"),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.gpu", "a100"),
					resource.TestCheckNoResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.rack"),
				),
			},
			{
				Config: testAccReservationV1HostNoCapabilities(hypervisorHostname),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckReservationV1HostExists(t.Context(), "openstack_reservation_host_v1.host_1", &host),
					resource.TestCheckResourceAttr("openstack_reservation_host_v1.host_1", "extra_capabilities.%", "0"),
				),
			},
		},
	})
}

func testAccCheckReservationV1HostDestroy(ctx context.Context) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		config := testAccProvider.Meta().(*Config)

		reservationClient, err := config.ReservationV1Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating OpenStack reservation client: %w", err)
		}

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "openstack_reservation_host_v1" {
				continue
			}

			_, err := hosts.Get(ctx, reservationClient, rs.Primary.ID).Extract()
			if err == nil {
				return errors.New("Host still exists")
			}
		}

		return nil
	}
}

func testAccCheckReservationV1HostExists(ctx context.Context, n string, host *hosts.Host) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return errors.New("No ID is set")
		}

		config := testAccProvider.Meta().(*Config)

		reservationClient, err := config.ReservationV1Client(ctx, osRegionName)
		if err != nil {
			return fmt.Errorf("Error creating OpenStack reservation client: %w", err)
		}

		found, err := hosts.Get(ctx, reservationClient, rs.Primary.ID).Extract()
		if err != nil {
			return err
		}

		if found.ID != rs.Primary.ID {
			return errors.New("Host not found")
		}

		*host = *found

		return nil
	}
}

func testAccReservationV1HostBasic(hypervisorHostname string) string {
	return fmt.Sprintf(`
resource "openstack_reservation_host_v1" "host_1" {
  name = "%s"

  extra_capabilities = {
    gpu  = "a100"
    rack = "r1"
  }
}
`, hypervisorHostname)
}

func testAccReservationV1HostUpdate(hypervisorHostname string) string {
	return fmt.Sprintf(`
resource "openstack_reservation_host_v1" "host_1" {
  name = "%s"

  extra_capabilities = {
    gpu  = "h100"
    rack = "r1"
    nic  = "100g"
  }
}
`, hypervisorHostname)
}

func testAccReservationV1HostOneCapability(hypervisorHostname string) string {
	return fmt.Sprintf(`
resource "openstack_reservation_host_v1" "host_1" {
  name = "%s"

  extra_capabilities = {
    gpu = "a100"
  }
}
`, hypervisorHostname)
}

func testAccReservationV1HostNoCapabilities(hypervisorHostname string) string {
	return fmt.Sprintf(`
resource "openstack_reservation_host_v1" "host_1" {
  name = "%s"
}
`, hypervisorHostname)
}
