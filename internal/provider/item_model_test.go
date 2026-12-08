package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestApplyToPreservesUnmanagedData(t *testing.T) {
	var raw map[string]any
	_ = json.Unmarshal([]byte(`{
		"id": "abc", "type": 1, "name": "old",
		"passwordHistory": [{"password": "older"}],
		"fields": [{"name": "u", "value": null, "type": 3, "linkedId": 100}],
		"login": {"username": "a", "password": "b", "fido2Credentials": [{"k": 1}]}
	}`), &raw)

	m := itemModel{
		Type:          types.StringValue("login"),
		Name:          types.StringValue("new"),
		CollectionIDs: types.SetNull(types.StringType),
		Fields:        []fieldModel{{Name: types.StringValue("port"), Value: types.StringValue("5432"), Type: types.StringValue("text")}},
		Login:         &loginModel{Username: types.StringValue("admin")},
	}
	if diags := m.applyTo(context.Background(), raw); diags.HasError() {
		t.Fatal(diags)
	}

	if raw["name"] != "new" || raw["passwordHistory"] == nil {
		t.Errorf("top-level data not preserved: %v", raw)
	}
	login := raw["login"].(map[string]any)
	if login["username"] != "admin" || login["password"] != nil || login["fido2Credentials"] == nil {
		t.Errorf("login not merged correctly: %v", login)
	}
	if fields := raw["fields"].([]any); len(fields) != 2 {
		t.Errorf("want managed + linked field, got %v", fields)
	}
}

func TestReadFromTreatsEmptyAsNull(t *testing.T) {
	var raw map[string]any
	_ = json.Unmarshal([]byte(`{
		"id": "abc", "type": 3, "name": "card", "notes": "", "folderId": null,
		"collectionIds": [], "favorite": true, "reprompt": 1,
		"fields": [{"name": "u", "value": null, "type": 3}],
		"card": {"brand": "Visa", "number": "", "code": null}
	}`), &raw)

	m := itemModel{PermanentDelete: types.BoolValue(true)}
	if diags := m.readFrom(context.Background(), raw); diags.HasError() {
		t.Fatal(diags)
	}

	if m.Type.ValueString() != "card" || !m.Notes.IsNull() || !m.CollectionIDs.IsNull() {
		t.Errorf("unexpected top-level values: %+v", m)
	}
	if !m.Favorite.ValueBool() || !m.Reprompt.ValueBool() || !m.PermanentDelete.ValueBool() {
		t.Errorf("bools not mapped or prior state lost: %+v", m)
	}
	if m.Fields != nil {
		t.Errorf("linked fields should be skipped, got %v", m.Fields)
	}
	if m.Card == nil || m.Card.Brand.ValueString() != "Visa" || !m.Card.Number.IsNull() {
		t.Errorf("card not mapped: %+v", m.Card)
	}
}
