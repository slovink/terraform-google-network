//go:build integration

package integration

import (
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNetwork(t *testing.T) {
	// Unique name taaki parallel/purane runs se conflict na ho
	name := "it-" + strings.ToLower(random.UniqueId())

	opts := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../../examples/basic",

		Vars: map[string]interface{}{
			"project_id": "pinnacles-data-center",
			"region":     "asia-northeast1",
			"name":       name,
		},
	})

	defer terraform.Destroy(t, opts)

	terraform.InitAndApply(t, opts)

	actualNetworkName := terraform.Output(t, opts, "network_name")
	networkSelfLink := terraform.Output(t, opts, "network_self_link")

	require.NotEmpty(t, actualNetworkName)
	require.NotEmpty(t, networkSelfLink)

	assert.Contains(t, networkSelfLink, "/networks/")
	assert.True(t, strings.HasSuffix(networkSelfLink, "/networks/"+actualNetworkName),
		"self_link should end with /networks/<network_name>")
}
