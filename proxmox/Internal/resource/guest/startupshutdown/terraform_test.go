package startupshutdown

import (
	"testing"

	pveSDK "github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/Telmate/terraform-provider-proxmox/v2/proxmox/Internal/util"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func Test_Terraform(t *testing.T) {
	resource := map[string]*schema.Schema{
		Root:       Schema(),
		LegacyRoot: LegacySchema()}
	tests := []struct {
		name   string
		state  map[string]any
		input  *pveSDK.StartupAndShutdown
		output []any
	}{
		{name: `nil, not in state`,
			state:  map[string]any{},
			output: []any{}},
		{name: `nil, in state`,
			state: map[string]any{Root: []any{map[string]any{
				schemaOrder:           -1,
				SchemaShutdownTimeout: -1,
				schemaStartupDelay:    -1}}},
			output: []any{map[string]any{
				schemaOrder:           -1,
				SchemaShutdownTimeout: -1,
				schemaStartupDelay:    -1}}},
		{name: `set, not in state`,
			state: map[string]any{},
			input: &pveSDK.StartupAndShutdown{
				Order:           util.Pointer(pveSDK.GuestStartupOrder(3)),
				ShutdownTimeout: util.Pointer(pveSDK.TimeDuration(60)),
				StartupDelay:    util.Pointer(pveSDK.TimeDuration(10))},
			output: []any{map[string]any{
				schemaOrder:           3,
				SchemaShutdownTimeout: 60,
				schemaStartupDelay:    10}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resource, test.state)
			Terraform(test.input, d)
			require.Equal(t, test.output, d.Get(Root))
		})
	}
}
