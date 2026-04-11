package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &networkResource{}

func NewNetworkResource() resource.Resource {
	return &networkResource{}
}

type networkResource struct {
	tracker *allocationTracker
}

type networkResourceModel struct {
	ID      types.String `tfsdk:"id"`
	FirstIP types.String `tfsdk:"first_ip"`
	LastIP  types.String `tfsdk:"last_ip"`
	Size    types.Int64  `tfsdk:"size"`
}

func (r *networkResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network"
}

func (r *networkResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Defines an IP address range from which `ipam_ip` resources can allocate addresses.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The network identifier (derived from the IP range).",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"first_ip": schema.StringAttribute{
				MarkdownDescription: "First IP address in the allocation range (inclusive).",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"last_ip": schema.StringAttribute{
				MarkdownDescription: "Last IP address in the allocation range (inclusive).",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"size": schema.Int64Attribute{
				MarkdownDescription: "Number of available IP addresses in the range.",
				Computed:            true,
			},
		},
	}
}

func (r *networkResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	tracker, ok := req.ProviderData.(*allocationTracker)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *allocationTracker, got: %T", req.ProviderData),
		)
		return
	}
	r.tracker = tracker
}

func (r *networkResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan networkResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := fmt.Sprintf("%s-%s", plan.FirstIP.ValueString(), plan.LastIP.ValueString())
	plan.ID = types.StringValue(id)
	plan.Size = types.Int64Value(NetworkSize(plan.FirstIP.ValueString(), plan.LastIP.ValueString()))

	if err := r.tracker.RegisterNetwork(id, plan.FirstIP.ValueString(), plan.LastIP.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to register network", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *networkResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state networkResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Re-register the network in the tracker so IP resources can allocate from it.
	id := state.ID.ValueString()
	if err := r.tracker.RegisterNetwork(id, state.FirstIP.ValueString(), state.LastIP.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to register network in tracker", err.Error())
		return
	}

	state.Size = types.Int64Value(NetworkSize(state.FirstIP.ValueString(), state.LastIP.ValueString()))

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *networkResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
	// All attributes trigger ForceNew — Update is never called.
}

func (r *networkResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
	// Nothing to clean up — the network is purely a state-managed definition.
}
