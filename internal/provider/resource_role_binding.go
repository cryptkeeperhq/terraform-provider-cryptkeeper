package provider

import (
	"context"

	"github.com/cryptkeeperhq/terraform-provider-cryptkeeper/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type roleBindingResource struct {
	client *client.Client
}

type roleBindingModel struct {
	ID               types.String `tfsdk:"id"`
	PrincipalType    types.String `tfsdk:"principal_type"`
	PrincipalID      types.String `tfsdk:"principal_id"`
	Role             types.String `tfsdk:"role"`
	ResourceType     types.String `tfsdk:"resource_type"`
	ResourcePatterns types.List   `tfsdk:"resource_patterns"`
	Actions          types.List   `tfsdk:"actions"`
}

func NewRoleBindingResource() resource.Resource { return &roleBindingResource{} }

func (r *roleBindingResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_role_binding"
}

func (r *roleBindingResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a resource-scoped RBAC binding for a user, service_token, or mtls_cert (KMIP client CN).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"principal_type": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString("user"),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"principal_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"role": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"resource_type": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString("*"),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"resource_patterns": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
			},
			"actions": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (r *roleBindingResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*client.Client)
	}
}

func (r *roleBindingResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan roleBindingModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var patterns, actions []string
	if !plan.ResourcePatterns.IsNull() && !plan.ResourcePatterns.IsUnknown() {
		resp.Diagnostics.Append(plan.ResourcePatterns.ElementsAs(ctx, &patterns, false)...)
	}
	if !plan.Actions.IsNull() && !plan.Actions.IsUnknown() {
		resp.Diagnostics.Append(plan.Actions.ElementsAs(ctx, &actions, false)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := r.client.Do(ctx, "POST", "/access/bindings", map[string]interface{}{
		"principal_type":    plan.PrincipalType.ValueString(),
		"principal_id":      plan.PrincipalID.ValueString(),
		"role":              plan.Role.ValueString(),
		"resource_type":     plan.ResourceType.ValueString(),
		"resource_patterns": patterns,
		"actions":           actions,
	}, &created); err != nil {
		resp.Diagnostics.AddError("Failed to create RBAC role binding", err.Error())
		return
	}
	plan.ID = types.StringValue(created.ID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *roleBindingResource) Read(_ context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state roleBindingModel
	resp.Diagnostics.Append(req.State.Get(context.Background(), &state)...)
	resp.Diagnostics.Append(resp.State.Set(context.Background(), &state)...)
}

func (r *roleBindingResource) Update(_ context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan roleBindingModel
	resp.Diagnostics.Append(req.Plan.Get(context.Background(), &plan)...)
	resp.Diagnostics.Append(resp.State.Set(context.Background(), &plan)...)
}

func (r *roleBindingResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state roleBindingModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Do(ctx, "DELETE", "/access/bindings/"+state.ID.ValueString(), nil, nil); err != nil {
		resp.Diagnostics.AddError("Failed to delete RBAC role binding", err.Error())
	}
}
