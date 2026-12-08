package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/josemjsilva/terraform-provider-bitwarden/internal/bitwarden"
)

var (
	itemTypeCodes = map[string]int{
		"login":       bitwarden.ItemTypeLogin,
		"secure_note": bitwarden.ItemTypeSecureNote,
		"card":        bitwarden.ItemTypeCard,
		"identity":    bitwarden.ItemTypeIdentity,
		"ssh_key":     bitwarden.ItemTypeSSHKey,
	}
	fieldTypeCodes = map[string]int{
		"text":    bitwarden.FieldTypeText,
		"hidden":  bitwarden.FieldTypeHidden,
		"boolean": bitwarden.FieldTypeBoolean,
	}
	uriMatchCodes = map[string]int{
		"domain":      0,
		"host":        1,
		"starts_with": 2,
		"exact":       3,
		"regex":       4,
		"never":       5,
	}
)

type itemModel struct {
	ID              types.String   `tfsdk:"id"`
	Type            types.String   `tfsdk:"type"`
	Name            types.String   `tfsdk:"name"`
	Notes           types.String   `tfsdk:"notes"`
	FolderID        types.String   `tfsdk:"folder_id"`
	OrganizationID  types.String   `tfsdk:"organization_id"`
	CollectionIDs   types.Set      `tfsdk:"collection_ids"`
	Favorite        types.Bool     `tfsdk:"favorite"`
	Reprompt        types.Bool     `tfsdk:"reprompt"`
	PermanentDelete types.Bool     `tfsdk:"permanent_delete"`
	Fields          []fieldModel   `tfsdk:"fields"`
	Login           *loginModel    `tfsdk:"login"`
	Card            *cardModel     `tfsdk:"card"`
	Identity        *identityModel `tfsdk:"identity"`
	SSHKey          *sshKeyModel   `tfsdk:"ssh_key"`
}

type fieldModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
	Type  types.String `tfsdk:"type"`
}

type loginModel struct {
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	TOTP     types.String `tfsdk:"totp"`
	URIs     []uriModel   `tfsdk:"uris"`
}

type uriModel struct {
	URI   types.String `tfsdk:"uri"`
	Match types.String `tfsdk:"match"`
}

type cardModel struct {
	CardholderName types.String `tfsdk:"cardholder_name"`
	Brand          types.String `tfsdk:"brand"`
	Number         types.String `tfsdk:"number"`
	ExpMonth       types.String `tfsdk:"exp_month"`
	ExpYear        types.String `tfsdk:"exp_year"`
	Code           types.String `tfsdk:"code"`
}

type identityModel struct {
	Title          types.String `tfsdk:"title"`
	FirstName      types.String `tfsdk:"first_name"`
	MiddleName     types.String `tfsdk:"middle_name"`
	LastName       types.String `tfsdk:"last_name"`
	Address1       types.String `tfsdk:"address1"`
	Address2       types.String `tfsdk:"address2"`
	Address3       types.String `tfsdk:"address3"`
	City           types.String `tfsdk:"city"`
	State          types.String `tfsdk:"state"`
	PostalCode     types.String `tfsdk:"postal_code"`
	Country        types.String `tfsdk:"country"`
	Company        types.String `tfsdk:"company"`
	Email          types.String `tfsdk:"email"`
	Phone          types.String `tfsdk:"phone"`
	SSN            types.String `tfsdk:"ssn"`
	Username       types.String `tfsdk:"username"`
	PassportNumber types.String `tfsdk:"passport_number"`
	LicenseNumber  types.String `tfsdk:"license_number"`
}

// strPair links a flat string attribute to its key in the Bitwarden JSON.
type sshKeyModel struct {
	PrivateKey     types.String `tfsdk:"private_key"`
	PublicKey      types.String `tfsdk:"public_key"`
	KeyFingerprint types.String `tfsdk:"key_fingerprint"`
}

type strPair struct {
	key string
	val *types.String
}

func (c *cardModel) pairs() []strPair {
	return []strPair{
		{"cardholderName", &c.CardholderName}, {"brand", &c.Brand}, {"number", &c.Number},
		{"expMonth", &c.ExpMonth}, {"expYear", &c.ExpYear}, {"code", &c.Code},
	}
}

func (i *identityModel) pairs() []strPair {
	return []strPair{
		{"title", &i.Title}, {"firstName", &i.FirstName}, {"middleName", &i.MiddleName},
		{"lastName", &i.LastName}, {"address1", &i.Address1}, {"address2", &i.Address2},
		{"address3", &i.Address3}, {"city", &i.City}, {"state", &i.State},
		{"postalCode", &i.PostalCode}, {"country", &i.Country}, {"company", &i.Company},
		{"email", &i.Email}, {"phone", &i.Phone}, {"ssn", &i.SSN}, {"username", &i.Username},
		{"passportNumber", &i.PassportNumber}, {"licenseNumber", &i.LicenseNumber},
	}
}

// applyTo writes the managed attributes onto raw, an item as returned by the
// CLI (or an empty map for a new item). Anything else in raw is left as is.
func (m *itemModel) applyTo(ctx context.Context, raw map[string]any) diag.Diagnostics {
	var diags diag.Diagnostics

	raw["type"] = itemTypeCodes[m.Type.ValueString()]
	raw["name"] = m.Name.ValueString()
	raw["notes"] = optString(m.Notes)
	raw["folderId"] = optString(m.FolderID)
	raw["organizationId"] = optString(m.OrganizationID)
	raw["favorite"] = m.Favorite.ValueBool()
	raw["reprompt"] = 0
	if m.Reprompt.ValueBool() {
		raw["reprompt"] = 1
	}

	var collectionIDs []string
	if !m.CollectionIDs.IsNull() {
		diags.Append(m.CollectionIDs.ElementsAs(ctx, &collectionIDs, false)...)
	}
	raw["collectionIds"] = collectionIDs

	fields := []any{}
	for _, f := range m.Fields {
		fields = append(fields, map[string]any{
			"name":  f.Name.ValueString(),
			"value": optString(f.Value),
			"type":  fieldTypeCodes[f.Type.ValueString()],
		})
	}
	// Linked fields aren't managed here; keep the ones already on the item.
	if old, ok := raw["fields"].([]any); ok {
		for _, f := range old {
			if fm, ok := f.(map[string]any); ok && fm["type"] == float64(bitwarden.FieldTypeLinked) {
				fields = append(fields, fm)
			}
		}
	}
	raw["fields"] = fields

	switch m.Type.ValueString() {
	case "login":
		l := m.Login
		if l == nil {
			l = &loginModel{}
		}
		lm := subMap(raw, "login")
		lm["username"] = optString(l.Username)
		lm["password"] = optString(l.Password)
		lm["totp"] = optString(l.TOTP)
		uris := []any{}
		for _, u := range l.URIs {
			var match any
			if !u.Match.IsNull() {
				match = uriMatchCodes[u.Match.ValueString()]
			}
			uris = append(uris, map[string]any{"uri": u.URI.ValueString(), "match": match})
		}
		lm["uris"] = uris
		raw["login"] = lm
	case "secure_note":
		raw["secureNote"] = map[string]any{"type": 0}
	case "card":
		c := m.Card
		if c == nil {
			c = &cardModel{}
		}
		cm := subMap(raw, "card")
		writePairs(cm, c.pairs())
		raw["card"] = cm
	case "identity":
		i := m.Identity
		if i == nil {
			i = &identityModel{}
		}
		im := subMap(raw, "identity")
		writePairs(im, i.pairs())
		raw["identity"] = im
	case "ssh_key":
		if m.SSHKey == nil {
			break // ValidateConfig requires the block
		}
		pub, fp, err := sshPublicParts(m.SSHKey.PrivateKey.ValueString())
		if err != nil {
			diags.AddError("Invalid SSH private key", err.Error())
			return diags
		}
		raw["sshKey"] = map[string]any{
			"privateKey":     m.SSHKey.PrivateKey.ValueString(),
			"publicKey":      pub,
			"keyFingerprint": fp,
		}
	}
	return diags
}

// readFrom updates m in place from an item returned by the CLI. It is called on
// the prior state/plan so attributes that only exist in Terraform (like
// permanent_delete) are kept, and an explicitly empty block (`login = {}`)
// stays non-null.
func (m *itemModel) readFrom(ctx context.Context, raw map[string]any) diag.Diagnostics {
	var diags diag.Diagnostics

	it, err := bitwarden.DecodeItem(raw)
	if err != nil {
		diags.AddError("Unable to parse item", err.Error())
		return diags
	}
	typeName, ok := reverse(itemTypeCodes, it.Type)
	if !ok {
		diags.AddError("Unsupported item type", fmt.Sprintf("Item %s has type %d, which this provider does not manage.", it.ID, it.Type))
		return diags
	}

	m.ID = types.StringValue(it.ID)
	m.Type = types.StringValue(typeName)
	m.Name = types.StringValue(it.Name)
	m.Notes = optValue(it.Notes)
	m.FolderID = optValue(it.FolderID)
	m.OrganizationID = optValue(it.OrganizationID)
	m.Favorite = types.BoolValue(it.Favorite)
	m.Reprompt = types.BoolValue(it.Reprompt != 0)

	if len(it.CollectionIDs) == 0 {
		m.CollectionIDs = types.SetNull(types.StringType)
	} else {
		var d diag.Diagnostics
		m.CollectionIDs, d = types.SetValueFrom(ctx, types.StringType, it.CollectionIDs)
		diags.Append(d...)
	}

	m.Fields = nil
	for _, f := range it.Fields {
		name, ok := reverse(fieldTypeCodes, f.Type)
		if !ok {
			continue // linked fields
		}
		m.Fields = append(m.Fields, fieldModel{Name: optValue(f.Name), Value: optValue(f.Value), Type: types.StringValue(name)})
	}

	hadLogin, hadCard, hadIdentity := m.Login != nil, m.Card != nil, m.Identity != nil
	priorSSH := m.SSHKey
	m.Login, m.Card, m.Identity, m.SSHKey = nil, nil, nil, nil

	switch it.Type {
	case bitwarden.ItemTypeLogin:
		if it.Login == nil {
			break
		}
		l := loginModel{
			Username: optValue(it.Login.Username),
			Password: optValue(it.Login.Password),
			TOTP:     optValue(it.Login.TOTP),
		}
		for _, u := range it.Login.URIs {
			um := uriModel{URI: optValue(u.URI), Match: types.StringNull()}
			if u.Match != nil {
				if name, ok := reverse(uriMatchCodes, *u.Match); ok {
					um.Match = types.StringValue(name)
				}
			}
			l.URIs = append(l.URIs, um)
		}
		if hadLogin || !l.Username.IsNull() || !l.Password.IsNull() || !l.TOTP.IsNull() || len(l.URIs) > 0 {
			m.Login = &l
		}
	case bitwarden.ItemTypeCard:
		var c cardModel
		if readPairs(subMap(raw, "card"), c.pairs()) || hadCard {
			m.Card = &c
		}
	case bitwarden.ItemTypeIdentity:
		var i identityModel
		if readPairs(subMap(raw, "identity"), i.pairs()) || hadIdentity {
			m.Identity = &i
		}
	case bitwarden.ItemTypeSSHKey:
		var k sshKeyModel
		if readPairs(subMap(raw, "sshKey"), []strPair{
			{"privateKey", &k.PrivateKey}, {"publicKey", &k.PublicKey}, {"keyFingerprint", &k.KeyFingerprint},
		}) {
			// Keys usually end with a newline that may not survive the round
			// trip; keep the configured value when only whitespace differs.
			if priorSSH != nil && strings.TrimSpace(priorSSH.PrivateKey.ValueString()) == strings.TrimSpace(k.PrivateKey.ValueString()) {
				k.PrivateKey = priorSSH.PrivateKey
			}
			m.SSHKey = &k
		}
	}
	return diags
}

func subMap(raw map[string]any, key string) map[string]any {
	if m, ok := raw[key].(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func writePairs(dst map[string]any, pairs []strPair) {
	for _, p := range pairs {
		dst[p.key] = optString(*p.val)
	}
}

// readPairs fills the pairs from src and reports whether any value was set.
func readPairs(src map[string]any, pairs []strPair) bool {
	set := false
	for _, p := range pairs {
		s, _ := src[p.key].(string)
		if s == "" {
			*p.val = types.StringNull()
			continue
		}
		*p.val = types.StringValue(s)
		set = true
	}
	return set
}

// optString maps a null attribute to JSON null.
func optString(v types.String) any {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueString()
}

// optValue treats a missing and an empty string the same: Bitwarden doesn't
// reliably distinguish them.
func optValue(p *string) types.String {
	if p == nil || *p == "" {
		return types.StringNull()
	}
	return types.StringValue(*p)
}

func reverse(codes map[string]int, code int) (string, bool) {
	for name, c := range codes {
		if c == code {
			return name, true
		}
	}
	return "", false
}
