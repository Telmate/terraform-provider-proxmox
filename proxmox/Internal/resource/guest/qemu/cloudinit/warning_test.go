package cloudinit

import (
	"testing"

	"github.com/Telmate/terraform-provider-proxmox/v2/proxmox/Internal/resource/guest/sshkeys"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func testSchema() map[string]*schema.Schema {
	s := map[string]*schema.Schema{
		RootCustom:       SchemaCiCustom(),
		RootNameServers:  SchemaNameServers(),
		RootPassword:     SchemaPassword(),
		RootSearchDomain: SchemaSearchDomain(),
		RootUpgrade:      SchemaUpgrade(),
		RootUser:         SchemaUser(),
		sshkeys.Root:     sshkeys.Schema()}
	for _, key := range networkConfigKeys {
		s[key] = SchemaNetworkConfig()
	}
	return s
}

func Test_WarningNoDisk(t *testing.T) {
	tests := []struct {
		name    string
		input   map[string]any
		ciDisk  bool
		summary string
		detail  []string
	}{
		{name: `no settings, no disk`,
			input: map[string]any{}},
		{name: `ciupgrade false, no disk`,
			input: map[string]any{RootUpgrade: false}},
		{name: `settings, with disk`,
			input:  map[string]any{RootUser: "root", RootPassword: "pass"},
			ciDisk: true},
		{name: `user and password, no disk`,
			input:  map[string]any{RootUser: "root", RootPassword: "pass"},
			detail: []string{RootPassword, RootUser}},
		{name: `ipconfig and upgrade, no disk`,
			input:  map[string]any{RootNetworkConfig0: "ip=dhcp", RootUpgrade: true},
			detail: []string{RootUpgrade, RootNetworkConfig0}},
		{name: `last ipconfig, no disk`,
			input:  map[string]any{RootNetworkConfig15: "ip=dhcp"},
			detail: []string{RootNetworkConfig15}},
		{name: `sshkeys, no disk`,
			input:  map[string]any{sshkeys.Root: "ssh-ed25519 AAAA test"},
			detail: []string{sshkeys.Root}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, testSchema(), test.input)
			diags := WarningNoDisk(d, test.ciDisk)
			if test.detail == nil {
				require.Empty(t, diags)
				return
			}
			require.Len(t, diags, 1)
			require.Equal(t, diag.Warning, diags[0].Severity)
			for _, key := range test.detail {
				require.Contains(t, diags[0].Detail, key)
			}
			require.Contains(t, diags[0].Detail, guideURL)
			require.Equal(t, test.detail, configuredSettings(d))
		})
	}
}
