package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/josemjsilva/terraform-provider-bitwarden/internal/bitwarden"
)

var (
	_ datasource.DataSourceWithConfigure = &organizationDataSource{}
	_ datasource.DataSourceWithConfigure = &collectionDataSource{}
)

func NewOrganizationDataSource() datasource.DataSource {
	return &organizationDataSource{}
}

func NewCollectionDataSource() datasource.DataSource {
	return &collectionDataSource{}
}

func configureDataSource(req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) *bitwarden.Client {
	if req.ProviderData == nil {
		return nil
	}
	client, ok := req.ProviderData.(*bitwarden.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("Expected *bitwarden.Client, got %T.", req.ProviderData))
	}
	return client
}

// findByName returns the one entry whose name matches, ignoring case.
func findByName[T any](kind, name string, all []T, nameOf func(T) string) (T, error) {
	var matches []T
	var names []string
	for _, v := range all {
		names = append(names, fmt.Sprintf("%q", nameOf(v)))
		if strings.EqualFold(nameOf(v), name) {
			matches = append(matches, v)
		}
	}
	var zero T
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		if len(names) == 0 {
			return zero, fmt.Errorf("no %s named %q: none are available to this account", kind, name)
		}
		return zero, fmt.Errorf("no %s named %q. Available: %s", kind, name, strings.Join(names, ", "))
	default:
		return zero, fmt.Errorf("%d %ss are named %q; rename one so the name is unique", len(matches), kind, name)
	}
}

type organizationDataSource struct {
	client *bitwarden.Client
}

type organizationModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func (d *organizationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization"
}

func (d *organizationDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Looks up an organization (a shared vault) by name, to store items in it.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Description: "Organization name. Matching ignores case.",
				Required:    true,
			},
			"id": schema.StringAttribute{
				Description: "Organization ID, for `bitwarden_item.organization_id`.",
				Computed:    true,
			},
		},
	}
}

func (d *organizationDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *organizationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg organizationModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	orgs, err := d.client.ListOrganizations(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing organizations", err.Error())
		return
	}
	org, err := findByName("organization", cfg.Name.ValueString(), orgs, func(o bitwarden.Organization) string { return o.Name })
	if err != nil {
		resp.Diagnostics.AddError("Organization not found", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, organizationModel{ID: types.StringValue(org.ID), Name: types.StringValue(org.Name)})...)
}

type collectionDataSource struct {
	client *bitwarden.Client
}

type collectionModel struct {
	ID             types.String `tfsdk:"id"`
	OrganizationID types.String `tfsdk:"organization_id"`
	Name           types.String `tfsdk:"name"`
}

func (d *collectionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_collection"
}

func (d *collectionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Looks up a collection in an organization by name, to store items in it.",
		Attributes: map[string]schema.Attribute{
			"organization_id": schema.StringAttribute{
				Description: "ID of the organization that owns the collection.",
				Required:    true,
			},
			"name": schema.StringAttribute{
				Description: "Collection name, including any parent path, e.g. `Infra/Prod`. Matching ignores case.",
				Required:    true,
			},
			"id": schema.StringAttribute{
				Description: "Collection ID, for `bitwarden_item.collection_ids`.",
				Computed:    true,
			},
		},
	}
}

func (d *collectionDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSource(req, resp)
}

func (d *collectionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg collectionModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cols, err := d.client.ListCollections(ctx, cfg.OrganizationID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error listing collections", err.Error())
		return
	}
	col, err := findByName("collection", cfg.Name.ValueString(), cols, func(c bitwarden.Collection) string { return c.Name })
	if err != nil {
		resp.Diagnostics.AddError("Collection not found", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, collectionModel{
		ID:             types.StringValue(col.ID),
		OrganizationID: types.StringValue(col.OrganizationID),
		Name:           types.StringValue(col.Name),
	})...)
}
