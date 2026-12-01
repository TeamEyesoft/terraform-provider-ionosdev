// Package provider implements the ionosdev Terraform provider: DNS records in IONOS Hosting.
package provider

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/meta"

	"github.com/TeamEyesoft/terraform-provider-ionosdev/internal/ionosdns"
)

const apiKeyEnvVar = "IONOS_API_KEY"

// SdkBundle is the provider meta given to the resources and data sources.
type SdkBundle struct {
	DnsApiClient *ionosdns.Client
}

// sdkBundle is the configured provider meta, used by the DiffSuppressFunc functions (which do not receive it).
var sdkBundle SdkBundle

// New returns the provider.
func New() *schema.Provider {
	provider := &schema.Provider{
		Schema: map[string]*schema.Schema{
			"url": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("IONOS_API_URL", nil),
			},
			"auth_header": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("IONOS_AUTH_HEADER", "X-API-Key"),
			},
			"api_key": {
				Type:        schema.TypeString,
				Required:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc(apiKeyEnvVar, nil),
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"ionosdev_dns_record": resourceDnsRecord(),
			// Legacy name (ionos-developer/ionosdeveloper provider), kept to migrate the existing states
			"ionosdeveloper_dns_record": deprecated(resourceDnsRecord(), "ionosdev_dns_record"),
		},
		DataSourcesMap: map[string]*schema.Resource{
			"ionosdev_dns_zone":       dataSourceDnsZone(),
			"ionosdeveloper_dns_zone": deprecated(dataSourceDnsZone(), "ionosdev_dns_zone"),
		},
	}

	provider.ConfigureContextFunc = func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
		terraformVersion := provider.TerraformVersion
		if terraformVersion == "" {
			// Terraform 0.12 introduced this field to the protocol
			terraformVersion = "0.11+compatible"
		}
		log.Printf("[DEBUG] Setting terraformVersion to %s", terraformVersion)

		bundle, diags := providerConfigure(d, terraformVersion)
		if diags.HasError() {
			return nil, diags
		}
		sdkBundle = bundle
		return bundle, diags
	}

	return provider
}

func deprecated(r *schema.Resource, replacement string) *schema.Resource {
	r.DeprecationMessage = fmt.Sprintf(
		"Legacy name of the ionos-developer/ionosdeveloper provider, use %s instead (see the migration guide).", replacement)
	return r
}

func providerConfigure(d *schema.ResourceData, terraformVersion string) (SdkBundle, diag.Diagnostics) {
	apiKey := d.Get("api_key").(string)
	if apiKey == "" {
		return SdkBundle{}, diag.Diagnostics{{
			Severity: diag.Error,
			Summary:  "Unable to create Ionos Developer client",
			Detail:   "api_key not provided",
		}}
	}

	client := ionosdns.NewClient(ionosdns.Config{
		URL:        d.Get("url").(string),
		AuthHeader: d.Get("auth_header").(string),
		APIKey:     apiKey,
		UserAgent: fmt.Sprintf(
			"terraform-provider/hashicorp-terraform/%s_terraform-plugin-sdk/%s_os/%s_arch/%s",
			terraformVersion, meta.SDKVersionString(), runtime.GOOS, runtime.GOARCH),
		Debug: os.Getenv("IONOS_DEBUG") != "",
	})

	return SdkBundle{DnsApiClient: client}, nil
}
