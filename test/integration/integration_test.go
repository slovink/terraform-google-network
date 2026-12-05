//go:build integration

package integration

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/gcp"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/shell"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Stages: deploy -> validate -> teardown. To iterate locally while keeping the VPC up:
//
//	SKIP_teardown=true go test -tags integration ./integration/ -run TestNetworkIntegration
//	SKIP_deploy=true SKIP_teardown=true go test ...   # re-run validate only
//	SKIP_deploy=true SKIP_validate=true go test ...   # destroy when done
//
// The env var suffix must match the stage name exactly (lowercase).
//
// What this test checks:
//   - outputs are populated and well-formed (name, id, self_link)
//   - real resource properties match inputs (gcloud, not Terraform state)
//   - idempotency: re-plan after apply is empty
//   - clean destroy: destroy succeeds and the network is really gone
//   - labels computed by the module (managedby, environment, terratest=true).
//     google_compute_network has no labels field in the GCP API, so these are
//     checked on the module's `labels` output, not on the real network.
func TestNetworkIntegration(t *testing.T) {
	t.Parallel()

	// With any SKIP_* var set this returns the real examples/basic folder (not a temp copy),
	// so the saved options and state survive between local runs.
	dir := test_structure.CopyTerraformFolderToTemp(t, "../..", "examples/basic")

	projectID := gcp.GetGoogleProjectIDFromEnvVar(t) // GOOGLE_CLOUD_PROJECT
	region := os.Getenv("GOOGLE_REGION")
	if region == "" {
		region = "asia-northeast1"
	}
	// GCE names must be lowercase; random.UniqueId() can contain capitals
	name := fmt.Sprintf("it-net-%s", strings.ToLower(random.UniqueId()))

	defer test_structure.RunTestStage(t, "teardown", func() {
		opts := test_structure.LoadTerraformOptions(t, dir)
		vpcName := terraform.Output(t, opts, "vpc_name")

		// Fails the test on dependency-ordering or deletion-protection errors.
		terraform.Destroy(t, opts)

		// Destroy returning 0 is not enough: confirm the network is really gone.
		_, err := shell.RunCommandAndGetStdOutE(t, networkDescribe(vpcName, opts.Vars["project_id"].(string), "value(name)"))
		assert.Error(t, err, "network %s still exists after destroy", vpcName)
	})

	test_structure.RunTestStage(t, "deploy", func() {
		opts := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
			TerraformDir: dir,
			Vars: map[string]interface{}{
				"project_id":   projectID,
				"region":       region,
				"name":         name,
				"routing_mode": "GLOBAL",
				"mtu":          1500,
			},
		})
		test_structure.SaveTerraformOptions(t, dir, opts)
		terraform.InitAndApply(t, opts)
	})

	test_structure.RunTestStage(t, "validate", func() {
		// Read inputs back from the saved options: when deploy is skipped,
		// `name` above is a fresh random value, not the one that was deployed.
		opts := test_structure.LoadTerraformOptions(t, dir)
		projectID := opts.Vars["project_id"].(string)
		name := opts.Vars["name"].(string)

		// 1. Outputs populated and well-formed.
		// Labels module builds the id as "<name>-<environment>", the module appends "-vpc".
		vpcName := terraform.Output(t, opts, "vpc_name")
		vpcID := terraform.Output(t, opts, "vpc_id")
		selfLink := terraform.Output(t, opts, "self_link")

		require.Equal(t, name+"-test-vpc", vpcName)
		assert.Equal(t, fmt.Sprintf("projects/%s/global/networks/%s", projectID, vpcName), vpcID)
		assert.Equal(t,
			fmt.Sprintf("https://www.googleapis.com/compute/v1/projects/%s/global/networks/%s", projectID, vpcName),
			selfLink)

		// 2. Real resource properties match inputs (API, not state).
		// Stdout only: gcloud prints update notices/warnings on stderr.
		out := shell.RunCommandAndGetStdOut(t, networkDescribe(vpcName, projectID,
			"value(routingConfig.routingMode,mtu,autoCreateSubnetworks)"))
		assert.Equal(t, "GLOBAL\t1500\tFalse", strings.TrimSpace(out))

		// 3. Idempotency: a second plan must show no changes (exit 2 = changes).
		exit := terraform.PlanExitCode(t, opts)
		assert.Equal(t, 0, exit, "re-plan after apply should be empty")

		// 5. Labels computed by the module.
		labels := terraform.OutputMap(t, opts, "labels")
		assert.Equal(t, "test", labels["Environment"])
		assert.Equal(t, "contact@slovink.com", labels["Managedby"])
		assert.Equal(t, "true", labels["terratest"])
		assert.Equal(t, name+"-test", labels["Name"])
	})
}

func networkDescribe(vpcName, projectID, format string) shell.Command {
	return shell.Command{
		Command: "gcloud",
		Args: []string{"compute", "networks", "describe", vpcName,
			"--project", projectID,
			"--format=" + format},
	}
}
