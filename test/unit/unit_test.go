//go:build unit

package unit

import (
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
	"github.com/stretchr/testify/assert"
)

const vpcAddr = "module.vpc.google_compute_network.vpc[0]"

func TestNetworkPlan(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		vars        map[string]interface{}
		wantRouting string
		wantMtu     float64
	}{
		{"defaults", map[string]interface{}{}, "REGIONAL", 1460},
		{"global-1500", map[string]interface{}{"routing_mode": "GLOBAL", "mtu": 1500}, "GLOBAL", 1500},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// copy fixture so parallel plans don't share .terraform dirs
			dir := test_structure.CopyTerraformFolderToTemp(t, "../..", "examples/basic")

			vars := map[string]interface{}{
				"project_id": "dummy-project-id",
				"region":     "asia-northeast1",
				// GCE names must be lowercase; random.UniqueId() can contain capitals
				"name": "ut-" + strings.ToLower(random.UniqueId()),
			}
			for k, v := range tc.vars {
				vars[k] = v
			}

			opts := &terraform.Options{TerraformDir: dir, Vars: vars, PlanFilePath: "tf.plan"}
			plan := terraform.InitAndPlanAndShowWithStruct(t, opts)

			terraform.RequirePlannedValuesMapKeyExists(t, plan, vpcAddr)
			vpc := plan.ResourcePlannedValuesMap[vpcAddr]

			assert.Equal(t, tc.wantRouting, vpc.AttributeValues["routing_mode"])
			assert.EqualValues(t, tc.wantMtu, vpc.AttributeValues["mtu"])
			assert.Equal(t, false, vpc.AttributeValues["auto_create_subnetworks"])
			assert.Equal(t, true, vpc.AttributeValues["delete_default_routes_on_create"])
		})
	}
}
