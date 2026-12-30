package provider

import (
	"context"
	"fmt"

	"github.com/cryptkeeperhq/terraform-provider-cryptkeeper/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type secretNamespaceResource struct {
	client *client.Client
}

type secretNamespaceModel struct {
	ID   types.String `tfsdk:"id"`
	Path types.String `tfsdk:"path"`
	Tags types.Map    `tfsdk:"tags"`
}

func NewSecretNamespaceResource() resource.Resource { return &secretNamespaceResource{} }

func (r *secretNamespaceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_secret_namespace"
}

func (r *secretNamespaceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a versioned KV secret namespace (path) in CryptKeeper.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"path": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
			},
		},
	}
}

func (r *secretNamespaceResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*client.Client)
	}
}

func (r *secretNamespaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan secretNamespaceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	tags := map[string]string{}
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := r.client.Do(ctx, "POST", "/paths", map[string]interface{}{
		"path":        plan.Path.ValueString(),
		"engine_type": "kv",
		"tags":        tags,
	}, &created); err != nil {
		resp.Diagnostics.AddError("Failed to create secret namespace", err.Error())
		return
	}
	plan.ID = types.StringValue(created.ID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *secretNamespaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state secretNamespaceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := r.client.Do(ctx, "GET", "/paths/"+state.ID.ValueString(), nil, &out); err != nil {
		resp.Diagnostics.AddError("Failed to read secret namespace", err.Error())
		return
	}
	state.Path = types.StringValue(out.Path)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *secretNamespaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan secretNamespaceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	tags := map[string]string{}
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	if err := r.client.Do(ctx, "PATCH", fmt.Sprintf("/paths/%s/tags", plan.ID.ValueString()), map[string]interface{}{"tags": tags}, nil); err != nil {
		resp.Diagnostics.AddError("Failed to update namespace tags", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *secretNamespaceResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
	// Namespaces are preserved in CryptKeeper for audit continuity; removing from state only.
}
