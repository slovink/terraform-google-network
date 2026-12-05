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
)

// Stages: deploy -> validate -> teardown. To iterate locally while keeping the VPC up:
//
//	SKIP_teardown=true go test -tags integration ./integration/ -run TestNetworkIntegration
//	SKIP_deploy=true SKIP_teardown=true go test ...   # re-run validate only
//	SKIP_deploy=true SKIP_validate=true go test ...   # destroy when done
//
// The env var suffix must match the stage name exactly (lowercase).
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
		terraform.Destroy(t, test_structure.LoadTerraformOptions(t, dir))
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
		opts := test_structure.LoadTerraformOptions(t, dir)
		projectID := opts.Vars["project_id"].(string)

		vpcName := terraform.Output(t, opts, "vpc_name")
		assert.Contains(t, terraform.Output(t, opts, "self_link"), vpcName)

		// verify against the real API, not just Terraform state.
		// Stdout only: gcloud prints update notices/warnings on stderr.
		out := shell.RunCommandAndGetStdOut(t, shell.Command{
			Command: "gcloud",
			Args: []string{"compute", "networks", "describe", vpcName,
				"--project", projectID,
				"--format=value(routingConfig.routingMode,mtu,autoCreateSubnetworks)"},
		})
		assert.Equal(t, "GLOBAL\t1500\tFalse", strings.TrimSpace(out))

		// idempotency: a second plan must show no changes
		exit := terraform.PlanExitCode(t, opts)
		assert.Equal(t, 0, exit, "re-plan after apply should be empty")
	})
}
