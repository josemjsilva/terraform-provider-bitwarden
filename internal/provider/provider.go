package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/josemjsilva/terraform-provider-bitwarden/internal/bitwarden"
)

var _ provider.Provider = &bitwardenProvider{}

type bitwardenProvider struct {
	version string
}

type providerModel struct {
	CLIPath        types.String `tfsdk:"cli_path"`
	AppDataDir     types.String `tfsdk:"app_data_dir"`
	ServerURL      types.String `tfsdk:"server_url"`
	Session        types.String `tfsdk:"session"`
	ClientID       types.String `tfsdk:"client_id"`
	ClientSecret   types.String `tfsdk:"client_secret"`
	MasterPassword types.String `tfsdk:"master_password"`
	Sync           types.Bool   `tfsdk:"sync"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &bitwardenProvider{version: version}
	}
}

func (p *bitwardenProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "bitwarden"
	resp.Version = p.version
}

func (p *bitwardenProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage a Bitwarden vault through the official `bw` CLI. " +
			"Authenticates with an existing unlocked CLI session, or logs in with an API key and unlocks with the master password.",
		Attributes: map[string]schema.Attribute{
			"cli_path": schema.StringAttribute{
				Description: "Path to the `bw` executable. Defaults to `BW_CLI_PATH`, then `bw` on the PATH.",
				Optional:    true,
			},
			"app_data_dir": schema.StringAttribute{
				Description: "Directory where the CLI keeps its state. Defaults to `BITWARDENCLI_APPDATA_DIR`, then the CLI's own default. " +
					"Set it to keep the provider's login separate from your interactive one.",
				Optional: true,
			},
			"server_url": schema.StringAttribute{
				Description: "Bitwarden server URL, e.g. for self-hosted or EU instances. Only applied when the provider logs in with an API key.",
				Optional:    true,
			},
			"session": schema.StringAttribute{
				Description: "Session key of an already unlocked CLI (`bw unlock --raw`). Defaults to `BW_SESSION`.",
				Optional:    true,
				Sensitive:   true,
			},
			"client_id": schema.StringAttribute{
				Description: "Personal API key client_id, used when the CLI is not logged in. Defaults to `BW_CLIENTID`.",
				Optional:    true,
				Sensitive:   true,
			},
			"client_secret": schema.StringAttribute{
				Description: "Personal API key client_secret, used when the CLI is not logged in. Defaults to `BW_CLIENTSECRET`.",
				Optional:    true,
				Sensitive:   true,
			},
			"master_password": schema.StringAttribute{
				Description: "Master password used to unlock the vault when no valid session is available. Defaults to `BW_PASSWORD`.",
				Optional:    true,
				Sensitive:   true,
			},
			"sync": schema.BoolAttribute{
				Description: "Run `bw sync` when the provider starts so reads reflect the server, not a stale local cache. Defaults to true.",
				Optional:    true,
			},
		},
	}
}

func (p *bitwardenProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	for name, v := range map[string]types.String{
		"cli_path": cfg.CLIPath, "app_data_dir": cfg.AppDataDir, "server_url": cfg.ServerURL,
		"session": cfg.Session, "client_id": cfg.ClientID, "client_secret": cfg.ClientSecret,
		"master_password": cfg.MasterPassword,
	} {
		if v.IsUnknown() {
			resp.Diagnostics.AddError("Unknown provider configuration",
				"The provider attribute "+name+" must be known before planning.")
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	opts := bitwarden.Options{
		CLIPath:        withEnv(cfg.CLIPath, "BW_CLI_PATH"),
		AppDataDir:     withEnv(cfg.AppDataDir, "BITWARDENCLI_APPDATA_DIR"),
		ServerURL:      cfg.ServerURL.ValueString(),
		Session:        withEnv(cfg.Session, "BW_SESSION"),
		ClientID:       withEnv(cfg.ClientID, "BW_CLIENTID"),
		ClientSecret:   withEnv(cfg.ClientSecret, "BW_CLIENTSECRET"),
		MasterPassword: withEnv(cfg.MasterPassword, "BW_PASSWORD"),
		Sync:           cfg.Sync.IsNull() || cfg.Sync.ValueBool(),
	}

	client, err := bitwarden.New(ctx, opts)
	if err != nil {
		resp.Diagnostics.AddError("Unable to access the Bitwarden vault", err.Error())
		return
	}
	resp.ResourceData = client
	resp.DataSourceData = client
}

func (p *bitwardenProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewFolderResource,
		NewItemResource,
	}
}

func (p *bitwardenProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewOrganizationDataSource,
		NewCollectionDataSource,
	}
}

func withEnv(v types.String, env string) string {
	if !v.IsNull() {
		return v.ValueString()
	}
	return os.Getenv(env)
}
