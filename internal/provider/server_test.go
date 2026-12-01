package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// legacyState is a state written by ionos-developer/ionosdeveloper 0.0.1
const legacyState = `{"content":"target.example.net","disabled":false,"id":"rec-1","name":"www.example.com","prio":0,"ttl":3600,"type":"CNAME","zone_id":"zone-1"}`

func TestMoveResourceStateCapability(t *testing.T) {
	s := NewServer()
	schemas, err := s.GetProviderSchema(context.Background(), &tfprotov5.GetProviderSchemaRequest{})
	if err != nil || !schemas.ServerCapabilities.MoveResourceState {
		t.Fatalf("MoveResourceState not advertised: %v", err)
	}
	metadata, err := s.GetMetadata(context.Background(), &tfprotov5.GetMetadataRequest{})
	if err != nil || !metadata.ServerCapabilities.MoveResourceState {
		t.Fatalf("MoveResourceState not advertised in the metadata: %v", err)
	}
}

func TestMoveResourceState(t *testing.T) {
	s := NewServer()
	ctx := context.Background()
	schemas, _ := s.GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
	targetType := schemas.ResourceSchemas["ionosdev_dns_record"].ValueType()

	for _, source := range []string{"registry.terraform.io/ionos-developer/ionosdeveloper", "registry.terraform.io/teameyesoft/ionosdev"} {
		resp, err := s.MoveResourceState(ctx, &tfprotov5.MoveResourceStateRequest{
			SourceProviderAddress: source,
			SourceTypeName:        "ionosdeveloper_dns_record",
			TargetTypeName:        "ionosdev_dns_record",
			SourceState:           &tfprotov5.RawState{JSON: []byte(legacyState)},
			SourcePrivate:         []byte(`{"schema_version":"0"}`),
		})
		if err != nil || len(resp.Diagnostics) > 0 {
			t.Fatalf("%s: move failed: %v %v", source, err, resp.Diagnostics)
		}
		value, err := resp.TargetState.Unmarshal(targetType)
		if err != nil {
			t.Fatal(err)
		}
		var attributes map[string]tftypes.Value
		if err := value.As(&attributes); err != nil {
			t.Fatal(err)
		}
		for name, want := range map[string]string{"id": "rec-1", "zone_id": "zone-1", "name": "www.example.com", "type": "CNAME", "content": "target.example.net"} {
			var got string
			if err := attributes[name].As(&got); err != nil || got != want {
				t.Errorf("%s: %s = %q, want %q", source, name, got, want)
			}
		}
		if string(resp.TargetPrivate) != `{"schema_version":"0"}` {
			t.Errorf("%s: private state not kept: %s", source, resp.TargetPrivate)
		}
	}
}

func TestMoveResourceStateUnsupported(t *testing.T) {
	resp, err := NewServer().MoveResourceState(context.Background(), &tfprotov5.MoveResourceStateRequest{
		SourceProviderAddress: "registry.terraform.io/hashicorp/null",
		SourceTypeName:        "null_resource",
		TargetTypeName:        "ionosdev_dns_record",
		SourceState:           &tfprotov5.RawState{JSON: []byte(`{"id":"1"}`)},
	})
	if err != nil || len(resp.Diagnostics) == 0 || resp.TargetState != nil {
		t.Fatalf("move from null_resource must be refused: %v %v", err, resp)
	}
}
