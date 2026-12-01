package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/TeamEyesoft/terraform-provider-ionosdev/internal/ionosdns"
)

const testApiKey = "prefix.secret"

func TestProvider(t *testing.T) {
	if err := New().InternalValidate(); err != nil {
		t.Fatal(err)
	}
}

// fakeApi is an in-memory IONOS DNS API with a single zone.
type fakeApi struct {
	// noNormalizer answers 404 to the normalizer endpoint (not documented anymore)
	noNormalizer bool
	// splitTxt stores the long TXT contents as strings of 255 characters at most, as DNS servers do
	splitTxt bool
	mu       sync.Mutex
	nextId   int
	records  map[string]ionosdns.RecordResponse
	requests []string
	updates  []ionosdns.RecordUpdate
}

const fakeZoneId = "11af3414-ebba-11e9-8df5-66fbe8a334b4"

// normalizeRecord mimics the API: lower-case names, quoted TXT contents.
func normalizeRecord(r ionosdns.Record) ionosdns.Record {
	if r.Name != nil {
		r.Name = ptr(strings.ToLower(*r.Name))
	}
	if r.Type != nil && *r.Type == "TXT" && r.Content != nil && !strings.HasPrefix(*r.Content, `"`) {
		r.Content = ptr(`"` + *r.Content + `"`)
	}
	return r
}

func (f *fakeApi) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)

	if r.Header.Get("X-API-Key") != testApiKey {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `[{"code":"UNAUTHORIZED","message":"The customer is not authorized to do this operation."}]`)
		return
	}

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/"), "/")
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v1/zones":
		json.NewEncoder(w).Encode([]ionosdns.Zone{
			{Name: ptr("other.com"), Id: ptr("other"), Type: ptr("NATIVE")},
			{Name: ptr("example.com"), Id: ptr(fakeZoneId), Type: ptr("NATIVE")},
		})

	case r.Method == http.MethodPost && r.URL.Path == "/v1/records/normalizer" && !f.noNormalizer:
		var record ionosdns.Record
		json.NewDecoder(r.Body).Decode(&record)
		json.NewEncoder(w).Encode(normalizeRecord(record))

	case len(parts) == 3 && parts[0] == "zones" && parts[2] == "records" && r.Method == http.MethodPost:
		var records []ionosdns.Record
		json.NewDecoder(r.Body).Decode(&records)
		var created []ionosdns.RecordResponse
		for _, record := range records {
			record = normalizeRecord(record)
			if f.splitTxt && *record.Type == "TXT" {
				record.Content = ptr(splitTxt(*record.Content))
			}
			f.nextId++
			id := fmt.Sprintf("record-%d", f.nextId)
			response := ionosdns.RecordResponse{
				Id: &id, Name: record.Name, RootName: ptr("example.com"), Type: record.Type, Content: record.Content,
				Ttl: record.Ttl, Prio: record.Prio, Disabled: record.Disabled,
			}
			f.records[id] = response
			created = append(created, response)
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(created)

	case len(parts) == 4 && parts[0] == "zones" && parts[1] == fakeZoneId && parts[2] == "records":
		record, ok := f.records[parts[3]]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `[{"code":"RECORD_NOT_FOUND","message":"Record does not exist."}]`)
			return
		}
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(record)
		case http.MethodPut:
			var update ionosdns.RecordUpdate
			json.NewDecoder(r.Body).Decode(&update)
			f.updates = append(f.updates, update)
			if update.Content != nil {
				record.Content = normalizeRecord(ionosdns.Record{Type: record.Type, Content: update.Content}).Content
			}
			if update.Ttl != nil {
				record.Ttl = update.Ttl
			}
			if update.Prio != nil {
				record.Prio = update.Prio
			}
			if update.Disabled != nil {
				record.Disabled = update.Disabled
			}
			f.records[parts[3]] = record
			json.NewEncoder(w).Encode(record)
		case http.MethodDelete:
			delete(f.records, parts[3])
		}

	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func factories() map[string]func() (tfprotov5.ProviderServer, error) {
	return map[string]func() (tfprotov5.ProviderServer, error){
		"ionosdev": func() (tfprotov5.ProviderServer, error) { return NewServer(), nil },
	}
}

// saveId stores the id of a resource, to check later that it was updated in place
func saveId(name string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok || rs.Primary.ID == "" {
			return fmt.Errorf("%s: no id", name)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func checkId(name string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		return resource.TestCheckResourceAttr(name, "id", *id)(s)
	}
}

func testConfig(url, records string) string {
	return fmt.Sprintf(`
provider "ionosdev" {
  url     = %q
  api_key = %q
}

data "ionosdev_dns_zone" "selected" {
  name = "example.com"
}
%s
`, url, testApiKey, records)
}

func TestAccDnsRecord(t *testing.T) {
	api := &fakeApi{records: map[string]ionosdns.RecordResponse{}}
	server := httptest.NewServer(api)
	defer server.Close()

	recordsV1 := `
resource "ionosdev_dns_record" "cname" {
  zone_id = data.ionosdev_dns_zone.selected.id
  name    = "WWW.${data.ionosdev_dns_zone.selected.name}"
  type    = "cname"
  content = "www.cname.com"
  ttl     = 3600
}

resource "ionosdev_dns_record" "txt" {
  zone_id = data.ionosdev_dns_zone.selected.id
  name    = "email.example.com"
  type    = "TXT"
  content = "v=spf1 include:_spf.example.net -all"
  ttl     = 3600
}

resource "ionosdev_dns_record" "mx" {
  zone_id = data.ionosdev_dns_zone.selected.id
  name    = "example.com"
  type    = "MX"
  content = "mx00.example.net"
  ttl     = 3600
  prio    = 10
}
`
	recordsV2 := strings.Replace(strings.Replace(recordsV1,
		`content = "www.cname.com"
  ttl     = 3600`, `content = "www2.cname.com"
  ttl     = 600`, 1),
		"prio    = 10", "prio    = 20\n  disabled = true", 1)

	var cnameId, mxId string
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: factories(),
		CheckDestroy: func(*terraform.State) error {
			if len(api.records) != 0 {
				return fmt.Errorf("records left after destroy: %v", api.records)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				// Creation; the name / type / TXT normalizations by the API must not cause a diff afterwards
				Config: testConfig(server.URL, recordsV1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.ionosdev_dns_zone.selected", "id", fakeZoneId),
					saveId("ionosdev_dns_record.cname", &cnameId),
					saveId("ionosdev_dns_record.mx", &mxId),
					resource.TestCheckResourceAttr("ionosdev_dns_record.cname", "name", "www.example.com"),
					resource.TestCheckResourceAttr("ionosdev_dns_record.cname", "type", "CNAME"),
					resource.TestCheckResourceAttr("ionosdev_dns_record.cname", "content", "www.cname.com"),
					resource.TestCheckResourceAttr("ionosdev_dns_record.cname", "ttl", "3600"),
					resource.TestCheckResourceAttr("ionosdev_dns_record.cname", "prio", "0"),
					resource.TestCheckResourceAttr("ionosdev_dns_record.cname", "disabled", "false"),
					resource.TestCheckResourceAttr("ionosdev_dns_record.txt", "content", `"v=spf1 include:_spf.example.net -all"`),
					resource.TestCheckResourceAttr("ionosdev_dns_record.mx", "prio", "10"),
				),
			},
			{
				// In-place update of content / ttl / prio / disabled
				Config: testConfig(server.URL, recordsV2),
				Check: resource.ComposeTestCheckFunc(
					checkId("ionosdev_dns_record.cname", &cnameId),
					resource.TestCheckResourceAttr("ionosdev_dns_record.cname", "content", "www2.cname.com"),
					resource.TestCheckResourceAttr("ionosdev_dns_record.cname", "ttl", "600"),
					checkId("ionosdev_dns_record.mx", &mxId),
					resource.TestCheckResourceAttr("ionosdev_dns_record.mx", "prio", "20"),
					resource.TestCheckResourceAttr("ionosdev_dns_record.mx", "disabled", "true"),
				),
			},
			{
				// No diff after a refresh
				Config:   testConfig(server.URL, recordsV2),
				PlanOnly: true,
			},
			{
				// Import from "<zone_id>/<record_id>"
				ResourceName:      "ionosdev_dns_record.mx",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(*terraform.State) (string, error) { return fakeZoneId + "/" + mxId, nil },
			},
			{
				ResourceName:  "ionosdev_dns_record.mx",
				ImportState:   true,
				ImportStateId: "record-3",
				ExpectError:   regexp.MustCompile(`expected <zone_id>/<record_id>`),
			},
		},
	})
}

func TestAccInvalidApiKey(t *testing.T) {
	api := &fakeApi{records: map[string]ionosdns.RecordResponse{}}
	server := httptest.NewServer(api)
	defer server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: factories(),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
provider "ionosdev" {
  url     = %q
  api_key = "wrong"
}

data "ionosdev_dns_zone" "selected" {
  name = "example.com"
}
`, server.URL),
			ExpectError: regexp.MustCompile(`(?s)Unable to get DNS zone.*UNAUTHORIZED`),
		}},
	})
}

// splitTxt splits a quoted TXT content into strings of 255 characters
func splitTxt(content string) string {
	value := strings.Trim(content, `"`)
	var parts []string
	for len(value) > 255 {
		parts = append(parts, `"`+value[:255]+`"`)
		value = value[255:]
	}
	return strings.Join(append(parts, `"`+value+`"`), " ")
}

// TestAccTxtWithoutNormalizer checks that the TXT records do not cause diffs without the normalizer endpoint
func TestAccTxtWithoutNormalizer(t *testing.T) {
	api := &fakeApi{records: map[string]ionosdns.RecordResponse{}, noNormalizer: true, splitTxt: true}
	server := httptest.NewServer(api)
	defer server.Close()

	dkim := "v=DKIM1; h=sha256; k=rsa; p=" + strings.Repeat("MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA", 8)
	records := func(ttl int) string {
		return fmt.Sprintf(`
resource "ionosdev_dns_record" "spf" {
  zone_id = data.ionosdev_dns_zone.selected.id
  name    = "email.example.com"
  type    = "TXT"
  content = "v=spf1 include:_spf.tem.scaleway.com -all"
  ttl     = %[1]d
}

resource "ionosdev_dns_record" "dkim" {
  zone_id = data.ionosdev_dns_zone.selected.id
  name    = "project._domainkey.email.example.com"
  type    = "TXT"
  content = %[2]q
  ttl     = %[1]d
}

resource "ionosdev_dns_record" "https" {
  zone_id = data.ionosdev_dns_zone.selected.id
  name    = "example.com"
  type    = "HTTPS"
  content = "1 . alpn=h2"
  ttl     = %[1]d
}
`, ttl, dkim)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: factories(),
		Steps: []resource.TestStep{
			{
				// The plan after the apply must be empty: quoted / split TXT contents in the state
				Config: testConfig(server.URL, records(3600)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("ionosdev_dns_record.spf", "content", `"v=spf1 include:_spf.tem.scaleway.com -all"`),
					resource.TestCheckResourceAttr("ionosdev_dns_record.dkim", "content", splitTxt(dkim)),
					resource.TestCheckResourceAttr("ionosdev_dns_record.https", "type", "HTTPS"),
				),
			},
			{
				// A ttl change does not send the content
				Config: testConfig(server.URL, records(600)),
				Check: func(*terraform.State) error {
					for _, update := range api.updates {
						if update.Content != nil {
							return fmt.Errorf("content sent in an update: %q", *update.Content)
						}
					}
					if len(api.updates) != 3 {
						return fmt.Errorf("%d updates, want 3", len(api.updates))
					}
					return nil
				},
			},
		},
	})
}
