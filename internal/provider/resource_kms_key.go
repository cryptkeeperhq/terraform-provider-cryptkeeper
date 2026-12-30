package provider

import (
	"context"
	"fmt"

	"github.com/cryptkeeperhq/terraform-provider-cryptkeeper/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type kmsKeyResource struct {
	client *client.Client
}

type kmsKeyModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	Algorithm      types.String `tfsdk:"algorithm"`
	BackendID      types.String `tfsdk:"backend_id"`
	KeyMode        types.String `tfsdk:"key_mode"`
	KeyPolicy      types.String `tfsdk:"key_policy"`
	Tags           types.Map    `tfsdk:"tags"`
	State          types.String `tfsdk:"state"`
	ExternalRef    types.String `tfsdk:"external_ref"`
	CurrentVersion types.Int64  `tfsdk:"current_version"`
}

type apiManagedKey struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Description    string            `json:"description"`
	Algorithm      string            `json:"algorithm"`
	BackendID      string            `json:"backend_id"`
	KeyMode        string            `json:"key_mode"`
	State          string            `json:"state"`
	ExternalRef    string            `json:"external_ref"`
	CurrentVersion int64             `json:"current_version"`
	Tags           map[string]string `json:"tags"`
}

func NewKMSKeyResource() resource.Resource { return &kmsKeyResource{} }

func (r *kmsKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kms_key"
}

func (r *kmsKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provisions a Post-Quantum, Classical, or Cloud-Native/BYOK CMK managed by CryptKeeper.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"description": schema.StringAttribute{Optional: true},
			"algorithm": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"backend_id": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString("postgres"),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"key_mode": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString("local"),
				Description:   "local, cloud-native, or cloud-byok",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"key_policy": schema.StringAttribute{Optional: true},
			"tags": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
			},
			"state": schema.StringAttribute{Computed: true},
			"external_ref": schema.StringAttribute{
				Computed:    true,
				Description: "AWS KMS Key ARN or Azure Key Vault Key URL for Cloud CMKs.",
			},
			"current_version": schema.Int64Attribute{Computed: true},
		},
	}
}

func (r *kmsKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*client.Client)
	}
}

func (r *kmsKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan kmsKeyModel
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

	body := map[string]interface{}{
		"name":        plan.Name.ValueString(),
		"description": plan.Description.ValueString(),
		"algorithm":   plan.Algorithm.ValueString(),
		"backend_id":  plan.BackendID.ValueString(),
		"key_mode":    plan.KeyMode.ValueString(),
		"key_policy":  plan.KeyPolicy.ValueString(),
		"tags":        tags,
	}
	var created apiManagedKey
	if err := r.client.Do(ctx, "POST", "/kms/keys", body, &created); err != nil {
		resp.Diagnostics.AddError("Failed to create CryptKeeper KMS key", err.Error())
		return
	}

	plan.ID = types.StringValue(created.ID)
	plan.State = types.StringValue(created.State)
	plan.ExternalRef = types.StringValue(created.ExternalRef)
	plan.CurrentVersion = types.Int64Value(created.CurrentVersion)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *kmsKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state kmsKeyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		Key apiManagedKey `json:"key"`
	}
	if err := r.client.Do(ctx, "GET", "/kms/keys/"+state.ID.ValueString(), nil, &out); err != nil {
		resp.Diagnostics.AddError("Failed to read CryptKeeper KMS key", err.Error())
		return
	}
	state.State = types.StringValue(out.Key.State)
	state.ExternalRef = types.StringValue(out.Key.ExternalRef)
	state.CurrentVersion = types.Int64Value(out.Key.CurrentVersion)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *kmsKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan kmsKeyModel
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
	if err := r.client.Do(ctx, "PATCH", fmt.Sprintf("/kms/keys/%s/tags", plan.ID.ValueString()), map[string]interface{}{"tags": tags}, nil); err != nil {
		resp.Diagnostics.AddError("Failed to update KMS key tags", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *kmsKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state kmsKeyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Deactivate key on destroy (respects dual-control quorum policy if full destruction is gated)
	if err := r.client.Do(ctx, "PUT", fmt.Sprintf("/kms/keys/%s/state", state.ID.ValueString()), map[string]string{"state": "Deactivated"}, nil); err != nil {
		resp.Diagnostics.AddError("Failed to deactivate KMS key on destroy", err.Error())
	}
}
