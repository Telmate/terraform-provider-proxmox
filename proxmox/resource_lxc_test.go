package proxmox

import (
	"context"
	"iter"
	"testing"

	pveSDK "github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/stretchr/testify/require"
)

type guestListMock struct {
	pveSDK.GuestInterface
	raw pveSDK.RawGuestResources
}

func (g guestListMock) List(context.Context) (pveSDK.RawGuestResources, error) { return g.raw, nil }

func Test_lxcCloneSource(t *testing.T) {
	newGuestRef := func(id pveSDK.GuestID, node pveSDK.NodeName, guest pveSDK.GuestType) *pveSDK.VmRef {
		ref := pveSDK.NewVmRef(id)
		ref.SetNode(string(node))
		ref.SetVmType(guest)
		return ref
	}
	guestBuilder := func(id pveSDK.GuestID, name pveSDK.GuestName, node pveSDK.NodeName, guestType pveSDK.GuestType) pveSDK.RawGuestResource {
		return &rawGuestResourceMock{
			GetIDFunc:   func() pveSDK.GuestID { return id },
			GetNameFunc: func() pveSDK.GuestName { return name },
			GetNodeFunc: func() pveSDK.NodeName { return node },
			GetTypeFunc: func() pveSDK.GuestType { return guestType }}
	}
	client := guestListMock{raw: &rawGuestResourcesMock{
		IterFunc: func() iter.Seq[pveSDK.RawGuestResource] {
			return func(yield func(pveSDK.RawGuestResource) bool) {
				for _, e := range []pveSDK.RawGuestResource{
					guestBuilder(100, "vm-template", "node1", pveSDK.GuestQemu),
					guestBuilder(101, "ubuntu-template", "node2", pveSDK.GuestLxc),
				} {
					if !yield(e) {
						return
					}
				}
			}
		}}}
	tests := []struct {
		name   string
		input  string
		output *pveSDK.VmRef
		err    bool
	}{
		{name: `clone by ID`,
			input:  "101",
			output: newGuestRef(101, "node2", pveSDK.GuestLxc)},
		{name: `clone by name`,
			input:  "ubuntu-template",
			output: newGuestRef(101, "node2", pveSDK.GuestLxc)},
		{name: `clone by ID of qemu guest`,
			input: "100",
			err:   true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			name, id := lxcCloneSource(test.input)
			vmr, err := guestGetSourceVmr(context.Background(), client, name, id, "node1", pveSDK.GuestLxc, "clone", "clone")
			if test.err {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.output, vmr)
		})
	}
}
