package provider

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/josemjsilva/terraform-provider-bitwarden/internal/bitwarden"
)

var (
	_ resource.Resource                   = &itemResource{}
	_ resource.ResourceWithImportState    = &itemResource{}
	_ resource.ResourceWithValidateConfig = &itemResource{}
	_ resource.ResourceWithModifyPlan     = &itemResource{}
)

func NewItemResource() resource.Resource {
	return &itemResource{}
}

type itemResource struct {
	client *bitwarden.Client
}

func (r *itemResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_item"
}

// optStr is an optional string attribute. Empty strings are rejected because
// Bitwarden stores them as null, which would show up as a perpetual diff.
func optStr(desc string, sensitive bool) schema.StringAttribute {
	return schema.StringAttribute{
		Description: desc,
		Optional:    true,
		Sensitive:   sensitive,
		Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
	}
}

func (r *itemResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A vault item: a login, secure note, card, identity or SSH key.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"type": schema.StringAttribute{
				Description:   "One of `login`, `secure_note`, `card`, `identity` or `ssh_key`. Changing it recreates the item.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.OneOf("login", "secure_note", "card", "identity", "ssh_key")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"notes":     optStr("Free-form notes. This is the content of a secure note.", true),
			"folder_id": optStr("ID of the folder that holds the item.", false),
			"organization_id": schema.StringAttribute{
				Description: "Organization vault to store the item in; omit for your personal vault. Requires `collection_ids`. " +
					"Setting it on an existing personal item moves the item into the organization in place. " +
					"Changing or removing it recreates the item, because Bitwarden can't move items out of an organization.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.AlsoRequires(path.MatchRoot("collection_ids")),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(
					func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						resp.RequiresReplace = !req.StateValue.IsNull()
					},
					"Moving an item out of an organization recreates it.",
					"Moving an item out of an organization recreates it.",
				)},
			},
			"collection_ids": schema.SetAttribute{
				Description: "Collections of the organization that the item belongs to (at least one). Changes are applied in place.",
				ElementType: types.StringType,
				Optional:    true,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.AlsoRequires(path.MatchRoot("organization_id")),
				},
			},
			"favorite": schema.BoolAttribute{
				Description: "Mark the item as a favorite.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"reprompt": schema.BoolAttribute{
				Description: "Ask for the master password before showing the item.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"permanent_delete": schema.BoolAttribute{
				Description: "On destroy, delete the item permanently instead of moving it to the trash.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"fields": schema.ListNestedAttribute{
				Description: "Custom fields.",
				Optional:    true,
				Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":  schema.StringAttribute{Required: true},
						"value": optStr("Field value. Use `true`/`false` for boolean fields.", true),
						"type": schema.StringAttribute{
							Description: "One of `text`, `hidden` or `boolean`. Defaults to `text`.",
							Optional:    true,
							Computed:    true,
							Default:     stringdefault.StaticString("text"),
							Validators:  []validator.String{stringvalidator.OneOf("text", "hidden", "boolean")},
						},
					},
				},
			},
			"login": schema.SingleNestedAttribute{
				Description: "Login details. Only valid when `type = \"login\"`.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"username": optStr("", false),
					"password": optStr("", true),
					"totp":     optStr("TOTP secret or otpauth:// URI.", true),
					"uris": schema.ListNestedAttribute{
						Optional:   true,
						Validators: []validator.List{listvalidator.SizeAtLeast(1)},
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"uri": schema.StringAttribute{Required: true},
								"match": schema.StringAttribute{
									Description: "URI match detection: `domain`, `host`, `starts_with`, `exact`, `regex` or `never`. Unset uses the account default.",
									Optional:    true,
									Validators:  []validator.String{stringvalidator.OneOf("domain", "host", "starts_with", "exact", "regex", "never")},
								},
							},
						},
					},
				},
			},
			"card": schema.SingleNestedAttribute{
				Description: "Card details. Only valid when `type = \"card\"`.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"cardholder_name": optStr("", false),
					"brand":           optStr("", false),
					"number":          optStr("", true),
					"exp_month":       optStr("Expiry month, `1` to `12`.", false),
					"exp_year":        optStr("Expiry year, e.g. `2030`.", false),
					"code":            optStr("Security code.", true),
				},
			},
			"identity": schema.SingleNestedAttribute{
				Description: "Identity details. Only valid when `type = \"identity\"`.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"title":           optStr("", false),
					"first_name":      optStr("", false),
					"middle_name":     optStr("", false),
					"last_name":       optStr("", false),
					"address1":        optStr("", false),
					"address2":        optStr("", false),
					"address3":        optStr("", false),
					"city":            optStr("", false),
					"state":           optStr("", false),
					"postal_code":     optStr("", false),
					"country":         optStr("", false),
					"company":         optStr("", false),
					"email":           optStr("", false),
					"phone":           optStr("", false),
					"ssn":             optStr("", true),
					"username":        optStr("", false),
					"passport_number": optStr("", true),
					"license_number":  optStr("", true),
				},
			},
			"ssh_key": schema.SingleNestedAttribute{
				Description: "SSH key details. Required when `type = \"ssh_key\"`.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"private_key": schema.StringAttribute{
						Description: "Unencrypted private key in OpenSSH format, e.g. `tls_private_key.x.private_key_openssh`.",
						Required:    true,
						Sensitive:   true,
					},
					"public_key": schema.StringAttribute{
						Description: "Public key in authorized_keys format, derived from the private key.",
						Computed:    true,
					},
					"key_fingerprint": schema.StringAttribute{
						Description: "SHA256 fingerprint of the key, derived from the private key.",
						Computed:    true,
					},
				},
			},
		},
	}
}

func (r *itemResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var itemType types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("type"), &itemType)...)
	if resp.Diagnostics.HasError() || itemType.IsNull() || itemType.IsUnknown() {
		return
	}
	for _, block := range []string{"login", "card", "identity", "ssh_key"} {
		var obj types.Object
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(block), &obj)...)
		if !obj.IsNull() && itemType.ValueString() != block {
			resp.Diagnostics.AddAttributeError(path.Root(block), "Attribute not allowed for this item type",
				"`"+block+"` can only be set when type = \""+block+"\".")
		}
		if obj.IsNull() && block == "ssh_key" && itemType.ValueString() == "ssh_key" {
			resp.Diagnostics.AddAttributeError(path.Root(block), "Missing SSH key", "`ssh_key` is required when type = \"ssh_key\".")
		}
	}

	var privateKey types.String
	keyPath := path.Root("ssh_key").AtName("private_key")
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, keyPath, &privateKey)...)
	if !privateKey.IsNull() && !privateKey.IsUnknown() {
		if _, _, err := sshPublicParts(privateKey.ValueString()); err != nil {
			resp.Diagnostics.AddAttributeError(keyPath, "Invalid SSH private key", err.Error())
		}
	}
}

// ModifyPlan fills in the SSH public key and fingerprint at plan time, so they
// can be referenced (and reviewed) before apply.
func (r *itemResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var sshKey types.Object
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("ssh_key"), &sshKey)...)
	if sshKey.IsNull() || sshKey.IsUnknown() {
		return
	}
	var privateKey types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("ssh_key").AtName("private_key"), &privateKey)...)
	if privateKey.IsUnknown() {
		return
	}
	pub, fp, err := sshPublicParts(privateKey.ValueString())
	if err != nil {
		return // reported by ValidateConfig
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("ssh_key").AtName("public_key"), pub)...)
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("ssh_key").AtName("key_fingerprint"), fp)...)
}

func (r *itemResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *itemResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan itemModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	raw := map[string]any{}
	resp.Diagnostics.Append(plan.applyTo(ctx, raw)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateItem(ctx, raw)
	if err != nil {
		resp.Diagnostics.AddError("Error creating item", err.Error())
		return
	}
	resp.Diagnostics.Append(plan.readFrom(ctx, created)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *itemResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state itemModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	raw, err := r.client.GetItem(ctx, state.ID.ValueString())
	if errors.Is(err, bitwarden.ErrNotFound) || (err == nil && raw["deletedDate"] != nil) {
		// Gone, or sitting in the trash.
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading item", err.Error())
		return
	}
	resp.Diagnostics.Append(state.readFrom(ctx, raw)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *itemResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state itemModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// permanent_delete only lives in Terraform; don't touch the vault for it.
	state.PermanentDelete = plan.PermanentDelete
	if reflect.DeepEqual(plan, state) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}
	id := plan.ID.ValueString()

	// A plain edit ignores organization and collection changes; they have
	// their own CLI commands.
	if !plan.OrganizationID.IsNull() {
		var collectionIDs []string
		resp.Diagnostics.Append(plan.CollectionIDs.ElementsAs(ctx, &collectionIDs, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		var err error
		switch {
		case state.OrganizationID.IsNull():
			_, err = r.client.MoveItem(ctx, id, plan.OrganizationID.ValueString(), collectionIDs)
		case !plan.CollectionIDs.Equal(state.CollectionIDs):
			_, err = r.client.EditItemCollections(ctx, id, plan.OrganizationID.ValueString(), collectionIDs)
		}
		if err != nil {
			resp.Diagnostics.AddError("Error moving item", err.Error())
			return
		}
	}

	// Start from the current item so unmanaged data (password history,
	// passkeys, attachments, linked fields) survives the edit.
	raw, err := r.client.GetItem(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("Error reading item before update", err.Error())
		return
	}
	resp.Diagnostics.Append(plan.applyTo(ctx, raw)...)
	if resp.Diagnostics.HasError() {
		return
	}
	updated, err := r.client.EditItem(ctx, id, raw)
	if err != nil {
		resp.Diagnostics.AddError("Error updating item", err.Error())
		return
	}
	resp.Diagnostics.Append(plan.readFrom(ctx, updated)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *itemResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state itemModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteItem(ctx, state.ID.ValueString(), state.PermanentDelete.ValueBool())
	if err != nil && !errors.Is(err, bitwarden.ErrNotFound) {
		resp.Diagnostics.AddError("Error deleting item", err.Error())
	}
}

func (r *itemResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("permanent_delete"), false)...)
}
