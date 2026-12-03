package disk

import (
	"testing"

	pveAPI "github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/stretchr/testify/require"
)

func Test_HasCloudInit(t *testing.T) {
	ci := &pveAPI.QemuCloudInitDisk{Storage: "local-lvm"}
	tests := []struct {
		name   string
		input  *pveAPI.QemuStorages
		output bool
	}{
		{name: `nil`},
		{name: `empty`, input: &pveAPI.QemuStorages{}},
		{name: `defaults`, input: &pveAPI.QemuStorages{
			Ide:    sdk_Disks_QemuIdeDisksDefault(),
			Sata:   sdk_Disks_QemuSataDisksDefault(),
			Scsi:   sdk_Disks_QemuScsiDisksDefault(),
			VirtIO: sdk_Disks_QemuVirtIODisksDefault()}},
		{name: `ide`, output: true, input: &pveAPI.QemuStorages{
			Ide: &pveAPI.QemuIdeDisks{Disk_1: &pveAPI.QemuIdeStorage{CloudInit: ci}}}},
		{name: `sata`, output: true, input: &pveAPI.QemuStorages{
			Sata: &pveAPI.QemuSataDisks{Disk_5: &pveAPI.QemuSataStorage{CloudInit: ci}}}},
		{name: `scsi`, output: true, input: &pveAPI.QemuStorages{
			Scsi: &pveAPI.QemuScsiDisks{Disk_30: &pveAPI.QemuScsiStorage{CloudInit: ci}}}},
		{name: `marked for deletion`, input: &pveAPI.QemuStorages{
			Ide: &pveAPI.QemuIdeDisks{Disk_2: &pveAPI.QemuIdeStorage{CloudInit: ci, Delete: true}}}},
		{name: `cdrom only`, input: &pveAPI.QemuStorages{
			Ide: &pveAPI.QemuIdeDisks{Disk_2: &pveAPI.QemuIdeStorage{CdRom: &pveAPI.QemuCdRom{Passthrough: true}}}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.output, HasCloudInit(test.input))
		})
	}
}
