package proxmox

import (
	"testing"

	"github.com/Telmate/terraform-provider-proxmox/v2/proxmox/Internal/resource/guest/qemu/cloudinit"
	"github.com/Telmate/terraform-provider-proxmox/v2/proxmox/Internal/resource/guest/qemu/disk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

// Verifies the cloud-init disk warning against the real resource schema, for both disk syntaxes.
func Test_resourceVmQemu_cloudInitDiskWarning(t *testing.T) {
	ciDisks := func(controller, slot string) []any {
		return []any{map[string]any{controller: []any{map[string]any{
			slot: []any{map[string]any{"cloudinit": []any{map[string]any{"storage": "local-lvm"}}}}}}}}
	}
	tests := []struct {
		name  string
		input map[string]any
		warn  bool
	}{
		{name: `no cloud-init settings, no disk`,
			input: map[string]any{"name": "test"}},
		{name: `cloud-init settings, no disk`,
			input: map[string]any{"name": "test", "ciuser": "root", "ipconfig0": "ip=dhcp"},
			warn:  true},
		{name: `cloud-init settings, only a regular disk`,
			input: map[string]any{"name": "test", "ciuser": "root",
				"disks": []any{map[string]any{"scsi": []any{map[string]any{
					"scsi0": []any{map[string]any{"disk": []any{map[string]any{"storage": "local-lvm", "size": "10G"}}}}}}}}},
			warn: true},
		{name: `cloud-init settings, disks.ide cloud-init disk`,
			input: map[string]any{"name": "test", "ciuser": "root", "disks": ciDisks("ide", "ide2")}},
		{name: `cloud-init settings, disks.sata cloud-init disk`,
			input: map[string]any{"name": "test", "ciuser": "root", "disks": ciDisks("sata", "sata0")}},
		{name: `cloud-init settings, disks.scsi cloud-init disk`,
			input: map[string]any{"name": "test", "ciuser": "root", "disks": ciDisks("scsi", "scsi1")}},
		{name: `cloud-init settings, disk list cloud-init disk`,
			input: map[string]any{"name": "test", "ciuser": "root",
				"disk": []any{map[string]any{"slot": "ide2", "type": "cloudinit", "storage": "local-lvm"}}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceVmQemu().Schema, test.input)
			storages, diags := disk.SDK(d)
			require.False(t, diags.HasError())
			warnings := cloudinit.WarningNoDisk(d, disk.HasCloudInit(storages))
			if !test.warn {
				require.Empty(t, warnings)
				return
			}
			require.Len(t, warnings, 1)
			require.Equal(t, diag.Warning, warnings[0].Severity)
		})
	}
}
