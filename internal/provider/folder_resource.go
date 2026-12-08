package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/josemjsilva/terraform-provider-bitwarden/internal/bitwarden"
)

var (
	_ resource.Resource                = &folderResource{}
	_ resource.ResourceWithImportState = &folderResource{}
)

func NewFolderResource() resource.Resource {
	return &folderResource{}
}

type folderResource struct {
	client *bitwarden.Client
}

type folderModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func (r *folderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_folder"
}

func (r *folderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A folder in your personal vault.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description: "Folder name. Use `/` to nest folders, e.g. `Infra/Prod`.",
				Required:    true,
			},
		},
	}
}

func (r *folderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*bitwarden.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("Expected *bitwarden.Client, got %T.", req.ProviderData))
		return
	}
	r.client = client
}

func (r *folderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan folderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, err := r.client.CreateFolder(ctx, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating folder", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, folderModel{ID: types.StringValue(f.ID), Name: types.StringValue(f.Name)})...)
}

func (r *folderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state folderModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, err := r.client.GetFolder(ctx, state.ID.ValueString())
	if errors.Is(err, bitwarden.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading folder", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, folderModel{ID: types.StringValue(f.ID), Name: types.StringValue(f.Name)})...)
}

func (r *folderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan folderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, err := r.client.EditFolder(ctx, plan.ID.ValueString(), plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error updating folder", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, folderModel{ID: types.StringValue(f.ID), Name: types.StringValue(f.Name)})...)
}

func (r *folderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state folderModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteFolder(ctx, state.ID.ValueString())
	if err != nil && !errors.Is(err, bitwarden.ErrNotFound) {
		resp.Diagnostics.AddError("Error deleting folder", err.Error())
	}
}

func (r *folderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
