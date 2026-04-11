package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ provider.Provider = &ipamProvider{}

type ipamProvider struct {
	version string
	tracker *allocationTracker
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &ipamProvider{
			version: version,
			tracker: newAllocationTracker(),
		}
	}
}

func (p *ipamProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "ipam"
	resp.Version = p.version
}

func (p *ipamProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The ipam provider manages IP address allocation from defined network ranges. " +
			"All allocations are stored in the Terraform state — no external registry or binary required.",
	}
}

func (p *ipamProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Store the tracker in the response so resources can access it.
	resp.ResourceData = p.tracker
}

func (p *ipamProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewNetworkResource,
		NewIPResource,
	}
}

func (p *ipamProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
