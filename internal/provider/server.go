package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
)

// legacyTypes are the resource types of the ionos-developer/ionosdeveloper provider that can be moved
// (moved block, Terraform >= 1.8) to the resource types of this provider. Their schemas are identical.
var legacyTypes = map[string]string{
	"ionosdeveloper_dns_record": "ionosdev_dns_record",
}

// server adds to the SDKv2 server the moves from the legacy resource types, which SDKv2 does not support.
type server struct {
	tfprotov5.ProviderServer
}

// NewServer returns the gRPC server of the provider.
func NewServer() tfprotov5.ProviderServer {
	return &server{ProviderServer: New().GRPCProvider()}
}

func (s *server) GetMetadata(ctx context.Context, req *tfprotov5.GetMetadataRequest) (*tfprotov5.GetMetadataResponse, error) {
	resp, err := s.ProviderServer.GetMetadata(ctx, req)
	if resp != nil {
		resp.ServerCapabilities = withMoveResourceState(resp.ServerCapabilities)
	}
	return resp, err
}

func (s *server) GetProviderSchema(ctx context.Context, req *tfprotov5.GetProviderSchemaRequest) (*tfprotov5.GetProviderSchemaResponse, error) {
	resp, err := s.ProviderServer.GetProviderSchema(ctx, req)
	if resp != nil {
		resp.ServerCapabilities = withMoveResourceState(resp.ServerCapabilities)
	}
	return resp, err
}

func withMoveResourceState(capabilities *tfprotov5.ServerCapabilities) *tfprotov5.ServerCapabilities {
	if capabilities == nil {
		capabilities = &tfprotov5.ServerCapabilities{}
	}
	capabilities.MoveResourceState = true
	return capabilities
}

func (s *server) MoveResourceState(ctx context.Context, req *tfprotov5.MoveResourceStateRequest) (*tfprotov5.MoveResourceStateResponse, error) {
	if legacyTypes[req.SourceTypeName] != req.TargetTypeName {
		return s.ProviderServer.MoveResourceState(ctx, req)
	}

	moveError := func(err error) (*tfprotov5.MoveResourceStateResponse, error) {
		return &tfprotov5.MoveResourceStateResponse{Diagnostics: []*tfprotov5.Diagnostic{{
			Severity: tfprotov5.DiagnosticSeverityError,
			Summary:  "Unable to move resource state",
			Detail:   fmt.Sprintf("Moving %s to %s: %v", req.SourceTypeName, req.TargetTypeName, err),
		}}}, nil
	}

	if req.SourceSchemaVersion != 0 {
		return moveError(fmt.Errorf("unsupported source schema version %d", req.SourceSchemaVersion))
	}
	if req.SourceState == nil {
		return moveError(fmt.Errorf("no source state"))
	}

	schemas, err := s.ProviderServer.GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
	if err != nil {
		return nil, err
	}
	targetSchema, ok := schemas.ResourceSchemas[req.TargetTypeName]
	if !ok {
		return moveError(fmt.Errorf("unknown target type"))
	}

	// Same schema: the state is decoded with the target type, and kept as is
	targetType := targetSchema.ValueType()
	value, err := req.SourceState.Unmarshal(targetType)
	if err != nil {
		return moveError(err)
	}
	state, err := tfprotov5.NewDynamicValue(targetType, value)
	if err != nil {
		return moveError(err)
	}

	return &tfprotov5.MoveResourceStateResponse{
		TargetState:   &state,
		TargetPrivate: req.SourcePrivate,
	}, nil
}
