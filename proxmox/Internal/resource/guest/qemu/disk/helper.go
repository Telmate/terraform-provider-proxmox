package disk

import (
	pveAPI "github.com/Telmate/proxmox-api-go/proxmox"
)

func default_format(rawFormat string) pveAPI.QemuDiskFormat {
	if rawFormat == "" {
		return pveAPI.QemuDiskFormat("raw")
	}
	return pveAPI.QemuDiskFormat(rawFormat)
}

// HasCloudInit reports whether any of the storages is a cloud-init disk.
func HasCloudInit(storages *pveAPI.QemuStorages) bool {
	if storages == nil {
		return false
	}
	if storages.Ide != nil {
		for _, e := range []*pveAPI.QemuIdeStorage{
			storages.Ide.Disk_0, storages.Ide.Disk_1, storages.Ide.Disk_2, storages.Ide.Disk_3} {
			if e != nil && !e.Delete && e.CloudInit != nil {
				return true
			}
		}
	}
	if storages.Sata != nil {
		for _, e := range []*pveAPI.QemuSataStorage{
			storages.Sata.Disk_0, storages.Sata.Disk_1, storages.Sata.Disk_2,
			storages.Sata.Disk_3, storages.Sata.Disk_4, storages.Sata.Disk_5} {
			if e != nil && !e.Delete && e.CloudInit != nil {
				return true
			}
		}
	}
	if storages.Scsi != nil {
		s := storages.Scsi
		for _, e := range []*pveAPI.QemuScsiStorage{
			s.Disk_0, s.Disk_1, s.Disk_2, s.Disk_3, s.Disk_4, s.Disk_5, s.Disk_6, s.Disk_7,
			s.Disk_8, s.Disk_9, s.Disk_10, s.Disk_11, s.Disk_12, s.Disk_13, s.Disk_14, s.Disk_15,
			s.Disk_16, s.Disk_17, s.Disk_18, s.Disk_19, s.Disk_20, s.Disk_21, s.Disk_22, s.Disk_23,
			s.Disk_24, s.Disk_25, s.Disk_26, s.Disk_27, s.Disk_28, s.Disk_29, s.Disk_30} {
			if e != nil && !e.Delete && e.CloudInit != nil {
				return true
			}
		}
	}
	return false
}
