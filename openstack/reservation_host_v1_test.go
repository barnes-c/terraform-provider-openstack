package openstack

import (
	"context"
	"os"
	"testing"

	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/hypervisors"
	"github.com/stretchr/testify/assert"
)

func TestUnitExpandReservationHostV1UpdateExtraCapabilities(t *testing.T) {
	o := map[string]any{"gpu": "a100", "rack": "r1", "zone": "a"}
	n := map[string]any{"gpu": "h100", "zone": "a", "nic": "100g"}

	expected := map[string]any{"gpu": "h100", "rack": nil, "nic": "100g"}

	assert.Equal(t, expected, expandReservationHostV1UpdateExtraCapabilities(o, n))
	assert.Empty(t, expandReservationHostV1UpdateExtraCapabilities(o, o))
}

func TestUnitFlattenReservationHostV1ExtraCapabilities(t *testing.T) {
	in := map[string]any{"gpu": "a100", "cores": float64(64), "smt": true}
	expected := map[string]string{"gpu": "a100", "cores": "64", "smt": "true"}

	assert.Equal(t, expected, flattenReservationHostV1ExtraCapabilities(in))
}

// testAccReservationV1HypervisorHostname returns the name of a hypervisor to
// enrol into the Blazar freepool.
func testAccReservationV1HypervisorHostname(t *testing.T) string {
	if os.Getenv("TF_ACC") == "" {
		return ""
	}

	testAccPreCheckReservation(t)
	testAccPreCheckAdminOnly(t)

	ctx := context.Background()

	config, err := testAccAuthFromEnv(ctx)
	if err != nil {
		t.Fatal(err)
	}

	computeClient, err := config.ComputeV2Client(ctx, osRegionName)
	if err != nil {
		t.Fatal(err)
	}

	allPages, err := hypervisors.List(computeClient, nil).AllPages(ctx)
	if err != nil {
		t.Fatal(err)
	}

	allHypervisors, err := hypervisors.ExtractHypervisors(allPages)
	if err != nil {
		t.Fatal(err)
	}

	if len(allHypervisors) == 0 {
		t.Skip("No hypervisor available to enrol into the Blazar freepool")
	}

	return allHypervisors[0].HypervisorHostname
}
