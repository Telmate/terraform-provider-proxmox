package proxmox

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"

	pveSDK "github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/kdomanski/iso9660"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	isoContentType = "iso"
)

func resourceCloudInitDisk() *schema.Resource {
	return &schema.Resource{
		CreateContext:                  resourceCloudInitDiskCreate,
		ReadContext:                    resourceCloudInitDiskRead,
		DeleteContext:                  resourceCloudInitDiskDelete,
		ValidateRawResourceConfigFuncs: []schema.ValidateRawResourceConfigFunc{validateCloudInitDiskData},
		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"pve_node": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"storage": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"user_data": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"meta_data": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"vendor_data": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"network_config": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"sha256": {
				Type:     schema.TypeString,
				Computed: true,
				ForceNew: true,
			},
			"size": {
				Type:     schema.TypeString,
				Computed: true,
				ForceNew: true,
			},
		},
	}
}

// validateCloudInitDiskData warns when a file cloud-init requires would be left out of the ISO.
func validateCloudInitDiskData(_ context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
	if req.RawConfig.IsNull() || !req.RawConfig.IsKnown() {
		return
	}
	for _, key := range []string{"user_data", "meta_data"} {
		value := req.RawConfig.GetAttr(key)
		if value.IsNull() || (value.IsKnown() && value.AsString() == "") {
			resp.Diagnostics = append(resp.Diagnostics, diag.Diagnostic{
				Severity:      diag.Warning,
				Summary:       key + " is not set",
				Detail:        "cloud-init ignores the disk unless both user_data and meta_data are set.",
				AttributePath: cty.GetAttrPath(key),
			})
		}
	}
}

func createCloudInitISO(metaData, userData, vendorData, networkConfig string) (io.Reader, string, error) {
	isoWriter, err := iso9660.NewWriter()
	if err != nil {
		return nil, "", err
	}
	defer isoWriter.Cleanup()

	if metaData != "" {
		err = isoWriter.AddFile(strings.NewReader(metaData), "meta-data")
		if err != nil {
			return nil, "", err
		}
	}

	if userData != "" {
		err = isoWriter.AddFile(strings.NewReader(userData), "user-data")
		if err != nil {
			return nil, "", err
		}
	}

	if vendorData != "" {
		err = isoWriter.AddFile(strings.NewReader(vendorData), "vendor-data")
		if err != nil {
			return nil, "", err
		}
	}

	if networkConfig != "" {
		err = isoWriter.AddFile(strings.NewReader(networkConfig), "network-config")
		if err != nil {
			return nil, "", err
		}
	}

	var b bytes.Buffer
	err = isoWriter.WriteTo(&b, "cidata")
	if err != nil {
		return nil, "", err
	}

	// Calculate the ISO sha256 sum
	sum := fmt.Sprintf("%x", sha256.Sum256(b.Bytes()))

	return bytes.NewReader(b.Bytes()), sum, nil
}

func resourceCloudInitDiskCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	pconf := m.(*providerConfiguration)
	client := pconf.Client

	r, sum, err := createCloudInitISO(d.Get("meta_data").(string), d.Get("user_data").(string), d.Get("vendor_data").(string), d.Get("network_config").(string))
	if err != nil {
		return diag.FromErr(err)
	}

	fileName := fmt.Sprintf("tf-ci-%s.iso", d.Get("name").(string))
	err = client.Upload(ctx, d.Get("pve_node").(string), d.Get("storage").(string), isoContentType, fileName, r)
	if err != nil {
		return diag.FromErr(err)
	}

	d.Set("sha256", sum)

	// The volume ID is the storage name and the file name
	volId := fmt.Sprintf("%s:%s/%s", d.Get("storage").(string), isoContentType, fileName)
	d.SetId(volId)

	return resourceCloudInitDiskRead(ctx, d, m)
}

func resourceCloudInitDiskRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	pconf := m.(*providerConfiguration)
	client := pconf.Client

	var isoFound bool
	storageContent, err := client.GetStorageContent(ctx, d.Get("storage").(string), pveSDK.NodeName(d.Get("pve_node").(string)))
	if err != nil {
		return diag.FromErr(err)
	}
	contents := storageContent["data"].([]interface{})
	for c := range contents {
		storageContentMap := contents[c].(map[string]interface{})
		if storageContentMap["volid"].(string) == d.Id() {
			size := storageContentMap["size"].(float64)
			d.Set("size", ByteCountIEC(int64(size)))
			isoFound = true
			break
		}
	}
	if !isoFound {
		// ISO not found so we (re)create it
		d.SetId("")
	}

	return nil
}

func resourceCloudInitDiskDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	pconf := m.(*providerConfiguration)
	client := pconf.Client

	storage := strings.SplitN(d.Id(), ":", 2)[0]
	isoURL := fmt.Sprintf("/nodes/%s/storage/%s/content/%s", d.Get("pve_node").(string), storage, d.Id())
	err := client.Delete(ctx, isoURL)
	if err != nil {
		return diag.FromErr(err)
	}
	return nil
}
