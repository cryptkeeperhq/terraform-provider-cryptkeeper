package provider

import (
	"context"
	"os"
	"strings"

	"github.com/cryptkeeperhq/terraform-provider-cryptkeeper/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &CryptKeeperProvider{}

type CryptKeeperProvider struct {
	version string
}

type providerModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Token    types.String `tfsdk:"token"`
	CACert   types.String `tfsdk:"cacert"`
	Insecure types.Bool   `tfsdk:"insecure"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &CryptKeeperProvider{version: version}
	}
}

func (p *CryptKeeperProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cryptkeeper"
	resp.Version = p.version
}

func (p *CryptKeeperProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage CryptKeeper Post-Quantum KMS keys, Cloud CMKs, Secrets Vault namespaces, and RBAC bindings.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "CryptKeeper server base URL (or set CRYPTKEEPER_URL).",
			},
			"token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "CryptKeeper Bearer JWT or ck_... Service Token (or set CRYPTKEEPER_TOKEN).",
			},
			"cacert": schema.StringAttribute{
				Optional:    true,
				Description: "Path to PEM CA certificate bundle (or set CRYPTKEEPER_CACERT).",
			},
			"insecure": schema.BoolAttribute{
				Optional:    true,
				Description: "Skip TLS verification (dev only; or set CRYPTKEEPER_INSECURE=true).",
			},
		},
	}
}

func (p *CryptKeeperProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := os.Getenv("CRYPTKEEPER_URL")
	if !cfg.Endpoint.IsNull() && cfg.Endpoint.ValueString() != "" {
		endpoint = cfg.Endpoint.ValueString()
	}
	if endpoint == "" {
		resp.Diagnostics.AddError("Missing CryptKeeper Endpoint", "Set endpoint in provider block or CRYPTKEEPER_URL.")
		return
	}

	token := os.Getenv("CRYPTKEEPER_TOKEN")
	if !cfg.Token.IsNull() && cfg.Token.ValueString() != "" {
		token = cfg.Token.ValueString()
	}
	if token == "" {
		resp.Diagnostics.AddError("Missing CryptKeeper Token", "Set token in provider block or CRYPTKEEPER_TOKEN.")
		return
	}

	cacert := os.Getenv("CRYPTKEEPER_CACERT")
	if !cfg.CACert.IsNull() && cfg.CACert.ValueString() != "" {
		cacert = cfg.CACert.ValueString()
	}

	insecure := strings.EqualFold(os.Getenv("CRYPTKEEPER_INSECURE"), "true")
	if !cfg.Insecure.IsNull() {
		insecure = cfg.Insecure.ValueBool()
	}

	c, err := client.New(endpoint, token, cacert, insecure)
	if err != nil {
		resp.Diagnostics.AddError("Failed to initialize CryptKeeper client", err.Error())
		return
	}
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *CryptKeeperProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewKMSKeyResource,
		NewSecretNamespaceResource,
		NewRoleBindingResource,
	}
}

func (p *CryptKeeperProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewSecretDataSource,
	}
}
