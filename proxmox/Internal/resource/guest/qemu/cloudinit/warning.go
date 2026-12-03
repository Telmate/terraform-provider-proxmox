package cloudinit

import (
	"strings"

	"github.com/Telmate/terraform-provider-proxmox/v2/proxmox/Internal/resource/guest/sshkeys"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const guideURL = "https://registry.terraform.io/providers/Telmate/proxmox/latest/docs/guides/cloud_init"

// WarningNoDisk returns a warning when cloud-init settings are configured but the guest has no cloud-init disk.
// Proxmox only passes cloud-init settings to the guest through a cloud-init disk, so without one they are silently ignored.
func WarningNoDisk(d *schema.ResourceData, hasCloudInitDisk bool) diag.Diagnostics {
	if hasCloudInitDisk {
		return nil
	}
	return warningNoDisk(configuredSettings(d))
}

// configuredSettings returns the cloud-init settings that are set to a non-zero value.
func configuredSettings(d *schema.ResourceData) []string {
	settings := make([]string, 0)
	for _, key := range append([]string{
		RootCustom,
		RootNameServers,
		RootPassword,
		RootSearchDomain,
		RootUpgrade,
		RootUser,
		sshkeys.Root}, networkConfigKeys...) {
		if _, ok := d.GetOk(key); ok {
			settings = append(settings, key)
		}
	}
	return settings
}

func warningNoDisk(settings []string) diag.Diagnostics {
	if len(settings) == 0 {
		return nil
	}
	return diag.Diagnostics{{
		Severity: diag.Warning,
		Summary:  "cloud-init settings are configured but no cloud-init disk is attached",
		Detail: "The following settings are not passed to the guest without a cloud-init disk: " + strings.Join(settings, ", ") + ". " +
			"Add a disk of type cloudinit on an ide, sata or scsi slot, see " + guideURL}}
}
