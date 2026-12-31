package proxmox

import (
	"context"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestValidateCloudInitDiskData(t *testing.T) {
	set := cty.StringVal("data")
	empty := cty.StringVal("")
	null := cty.NullVal(cty.String)
	unknown := cty.UnknownVal(cty.String)

	tests := []struct {
		name     string
		userData cty.Value
		metaData cty.Value
		warnings int
	}{
		{"both set", set, set, 0},
		{"meta_data missing", set, null, 1},
		{"user_data empty", empty, set, 1},
		{"both missing", null, null, 2},
		{"unknown until apply", unknown, unknown, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := schema.ValidateResourceConfigFuncRequest{RawConfig: cty.ObjectVal(map[string]cty.Value{
				"user_data": test.userData,
				"meta_data": test.metaData,
			})}
			resp := &schema.ValidateResourceConfigFuncResponse{}
			validateCloudInitDiskData(context.Background(), req, resp)
			if len(resp.Diagnostics) != test.warnings {
				t.Errorf("got %d warnings, want %d", len(resp.Diagnostics), test.warnings)
			}
		})
	}
}
