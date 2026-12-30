package provider

import (
	"context"
	"fmt"
	"net/url"

	"github.com/cryptkeeperhq/terraform-provider-cryptkeeper/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type secretDataSource struct {
	client *client.Client
}

type secretDataModel struct {
	Path    types.String `tfsdk:"path"`
	Key     types.String `tfsdk:"key"`
	Value   types.String `tfsdk:"value"`
	Version types.Int64  `tfsdk:"version"`
}

func NewSecretDataSource() datasource.DataSource { return &secretDataSource{} }

func (d *secretDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_secret"
}

func (d *secretDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads and decrypts a secret from CryptKeeper Secrets Vault.",
		Attributes: map[string]schema.Attribute{
			"path":    schema.StringAttribute{Required: true},
			"key":     schema.StringAttribute{Required: true},
			"value":   schema.StringAttribute{Computed: true, Sensitive: true},
			"version": schema.Int64Attribute{Computed: true},
		},
	}
}

func (d *secretDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.client = req.ProviderData.(*client.Client)
	}
}

func (d *secretDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg secretDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q := fmt.Sprintf("/secrets/version?path=%s&key=%s", url.QueryEscape(cfg.Path.ValueString()), url.QueryEscape(cfg.Key.ValueString()))
	var out struct {
		Value   string `json:"value"`
		Version int64  `json:"version"`
	}
	if err := d.client.Do(ctx, "GET", q, nil, &out); err != nil {
		resp.Diagnostics.AddError("Failed to read CryptKeeper secret", err.Error())
		return
	}
	cfg.Value = types.StringValue(out.Value)
	cfg.Version = types.Int64Value(out.Version)
	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}
