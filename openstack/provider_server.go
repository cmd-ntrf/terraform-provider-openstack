package openstack

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-mux/tf5muxserver"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type computeInstanceV2SnapshotActionServer struct {
	tfprotov5.ProviderServer
	provider *schema.Provider
}

func ProviderServer() tfprotov5.ProviderServer {
	provider := Provider()
	muxServer, err := tf5muxserver.NewMuxServer(context.Background(),
		provider.GRPCProvider,
		func() tfprotov5.ProviderServer {
			return &computeInstanceV2SnapshotActionServer{
				ProviderServer: schema.NewGRPCProviderServer(&schema.Provider{}),
				provider:       provider,
			}
		},
	)
	if err != nil {
		panic(fmt.Sprintf("error creating mux provider server: %s", err))
	}

	return muxServer.ProviderServer()
}

func (s *computeInstanceV2SnapshotActionServer) GetMetadata(ctx context.Context, req *tfprotov5.GetMetadataRequest) (*tfprotov5.GetMetadataResponse, error) {
	return &tfprotov5.GetMetadataResponse{
		Actions: []tfprotov5.ActionMetadata{
			{TypeName: computeInstanceV2SnapshotActionName},
		},
	}, nil
}

func (s *computeInstanceV2SnapshotActionServer) GetProviderSchema(ctx context.Context, req *tfprotov5.GetProviderSchemaRequest) (*tfprotov5.GetProviderSchemaResponse, error) {
	return &tfprotov5.GetProviderSchemaResponse{
		ActionSchemas: map[string]*tfprotov5.ActionSchema{
			computeInstanceV2SnapshotActionName: actionComputeInstanceV2SnapshotSchema(),
		},
	}, nil
}

func (s *computeInstanceV2SnapshotActionServer) PrepareProviderConfig(ctx context.Context, req *tfprotov5.PrepareProviderConfigRequest) (*tfprotov5.PrepareProviderConfigResponse, error) {
	return &tfprotov5.PrepareProviderConfigResponse{}, nil
}

func (s *computeInstanceV2SnapshotActionServer) ConfigureProvider(ctx context.Context, req *tfprotov5.ConfigureProviderRequest) (*tfprotov5.ConfigureProviderResponse, error) {
	return &tfprotov5.ConfigureProviderResponse{}, nil
}
