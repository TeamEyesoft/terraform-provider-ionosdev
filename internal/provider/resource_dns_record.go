package provider

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/TeamEyesoft/terraform-provider-ionosdev/internal/ionosdns"
)

// recordTypes are the record types of the DNS API (OpenAPI 1.0.2)
var recordTypes = []string{
	"A", "AAAA", "CNAME", "MX", "NS", "SOA", "SRV", "TXT", "CAA",
	"TLSA", "SMIMEA", "SSHFP", "DS", "HTTPS", "SVCB", "CERT", "URI", "RP", "LOC", "OPENPGPKEY",
}

func resourceDnsRecord() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceDnsRecordCreate,
		ReadContext:   resourceDnsRecordRead,
		UpdateContext: resourceDnsRecordUpdate,
		DeleteContext: resourceDnsRecordDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceDnsRecordImport,
		},
		Schema: map[string]*schema.Schema{
			"zone_id": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.NoZeroValues,
			},
			"id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"name": {
				Type:             schema.TypeString,
				Required:         true,
				ForceNew:         true,
				DiffSuppressFunc: suppressNameDiff,
			},
			"type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
				StateFunc: func(v interface{}) string {
					return strings.ToUpper(v.(string))
				},
				ValidateFunc: validation.StringInSlice(recordTypes, true),
			},
			"content": {
				Type:             schema.TypeString,
				Required:         true,
				DiffSuppressFunc: suppressContentDiff,
			},
			"ttl": {
				Type:             schema.TypeInt,
				Required:         true,
				ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(60)),
			},
			"prio": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateDiagFunc: validation.ToDiagFunc(validation.IntBetween(0, 65535)),
				Default:          0,
			},
			"disabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
		},
	}
}

// suppressNameDiff ignores the name changes that the API would normalize to the current name (e.g. case).
func suppressNameDiff(k, old, new string, d *schema.ResourceData) bool {
	if strings.EqualFold(old, new) {
		return true
	}

	record := newRecord()
	record.Name = ptr(new)
	record.Type = ptr(getRecordType(d.Get("type")))
	record.Content = ptr(d.Get("content").(string))

	normalized := normalize(record)
	return normalized != nil && normalized.Name != nil && *normalized.Name == old
}

// suppressContentDiff ignores the content changes that the API would normalize to the current content
// (e.g. quotes of the TXT records).
func suppressContentDiff(k, old, new string, d *schema.ResourceData) bool {
	if strings.TrimSpace(old) == strings.TrimSpace(new) {
		return true
	}

	recordType := getRecordType(d.Get("type"))
	// The API stores the TXT contents quoted: compared locally, the normalizer endpoint is not in the API
	// documentation anymore (OpenAPI 1.0.2)
	if recordType == "TXT" && old != "" && txtValue(old) == txtValue(new) {
		return true
	}

	record := newRecord()
	record.Type = ptr(recordType)
	record.Content = ptr(new)

	normalized := normalize(record)
	return normalized != nil && normalized.Content != nil && *normalized.Content == old
}

// txtValue returns the value of a TXT content: the concatenation of its strings when it is quoted
// ("v=spf1 " "-all" -> v=spf1 -all), the content itself otherwise.
func txtValue(content string) string {
	content = strings.TrimSpace(content)
	if !strings.HasPrefix(content, `"`) {
		return content
	}

	var value strings.Builder
	inString := false
	for i := 0; i < len(content); i++ {
		c := content[i]
		switch {
		case !inString && c == '"':
			inString = true
		case !inString && (c == ' ' || c == '\t'):
			// Between two strings
		case !inString:
			// Not a list of quoted strings
			return content
		case c == '\\' && i+1 < len(content):
			i++
			value.WriteByte(content[i])
		case c == '"':
			inString = false
		default:
			value.WriteByte(c)
		}
	}
	if inString {
		return content
	}
	return value.String()
}

func normalize(record ionosdns.Record) *ionosdns.Record {
	if sdkBundle.DnsApiClient == nil {
		return nil
	}
	normalized, err := sdkBundle.DnsApiClient.NormalizeRecord(context.TODO(), record)
	if err != nil {
		log.Printf("[WARN] Error getting the normalized content from API: %v", err)
		return nil
	}
	return normalized
}

func resourceDnsRecordCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(SdkBundle).DnsApiClient
	var diags diag.Diagnostics

	record := createRecord(d)
	zoneId := d.Get("zone_id").(string)

	createdRecords, err := client.CreateRecords(ctx, zoneId, []ionosdns.Record{record})
	if err != nil {
		return appendError(diags, "Unable to create zone record", err)
	}
	if len(createdRecords) == 0 || createdRecords[0].Id == nil {
		return append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "Unable to create zone record",
			Detail:   "The API did not return the created record",
		})
	}

	d.SetId(*createdRecords[0].Id)

	return resourceDnsRecordRead(ctx, d, m)
}

// newRecord returns a record with its API defaults (enabled).
func newRecord() ionosdns.Record {
	return ionosdns.Record{Disabled: ptr(false)}
}

func createRecord(d *schema.ResourceData) ionosdns.Record {
	record := newRecord()

	record.Name = ptr(d.Get("name").(string))
	record.Type = ptr(getRecordType(d.Get("type")))
	record.Content = ptr(d.Get("content").(string))
	record.Ttl = ptr(int32(d.Get("ttl").(int)))
	record.Prio = ptr(int32(d.Get("prio").(int)))
	record.Disabled = ptr(d.Get("disabled").(bool))

	return record
}

func resourceDnsRecordRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	c := m.(SdkBundle).DnsApiClient
	var diags diag.Diagnostics

	zoneId := d.Get("zone_id").(string)
	recordId := d.Id()

	record, err := c.GetRecord(ctx, zoneId, recordId)
	if err != nil {
		return appendError(diags, "Unable to read record", err)
	}

	if record.Name != nil {
		d.Set("name", *record.Name)
	}
	if record.Type != nil {
		d.Set("type", *record.Type)
	}
	if record.Content != nil {
		d.Set("content", *record.Content)
	}
	if record.Ttl != nil {
		d.Set("ttl", *record.Ttl)
	}
	if record.Prio != nil {
		d.Set("prio", *record.Prio)
	}
	if record.Disabled != nil {
		d.Set("disabled", *record.Disabled)
	}

	return diags
}

func resourceDnsRecordUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	c := m.(SdkBundle).DnsApiClient
	var diags diag.Diagnostics

	zoneId := d.Get("zone_id").(string)
	recordId := d.Id()

	// The disabled flag is always sent: the API would otherwise enable a disabled record
	recordUpdate := ionosdns.RecordUpdate{Disabled: ptr(d.Get("disabled").(bool))}

	if d.HasChange("content") {
		recordUpdate.Content = ptr(d.Get("content").(string))
	}

	if d.HasChange("ttl") {
		recordUpdate.Ttl = ptr(int32(d.Get("ttl").(int)))
	}

	if d.HasChange("prio") {
		recordUpdate.Prio = ptr(int32(d.Get("prio").(int)))
	}

	updatedRecord, err := c.UpdateRecord(ctx, zoneId, recordId, recordUpdate)
	if err != nil {
		return appendError(diags, "Unable to update record", err)
	}

	if updatedRecord.Id != nil {
		d.SetId(*updatedRecord.Id)
	}

	return resourceDnsRecordRead(ctx, d, m)
}

func resourceDnsRecordDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	c := m.(SdkBundle).DnsApiClient
	var diags diag.Diagnostics

	zoneId := d.Get("zone_id").(string)
	recordId := d.Id()

	if err := c.DeleteRecord(ctx, zoneId, recordId); err != nil {
		return appendError(diags, "Unable to delete record", err)
	}

	return diags
}

// resourceDnsRecordImport imports a record from its "<zone_id>/<record_id>" id.
func resourceDnsRecordImport(ctx context.Context, d *schema.ResourceData, m interface{}) ([]*schema.ResourceData, error) {
	zoneId, recordId, ok := strings.Cut(d.Id(), "/")
	if !ok || zoneId == "" || recordId == "" || strings.Contains(recordId, "/") {
		return nil, fmt.Errorf("invalid import id %q, expected <zone_id>/<record_id>", d.Id())
	}

	d.SetId(recordId)
	if err := d.Set("zone_id", zoneId); err != nil {
		return nil, err
	}
	return []*schema.ResourceData{d}, nil
}

func getRecordType(value interface{}) string {
	return strings.ToUpper(value.(string))
}

func ptr[T any](v T) *T {
	return &v
}
