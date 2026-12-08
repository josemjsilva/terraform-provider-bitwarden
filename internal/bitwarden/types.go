package bitwarden

import "encoding/json"

// Item type codes used by the Bitwarden API.
const (
	ItemTypeLogin      = 1
	ItemTypeSecureNote = 2
	ItemTypeCard       = 3
	ItemTypeIdentity   = 4
	ItemTypeSSHKey     = 5
)

// Custom field type codes.
const (
	FieldTypeText    = 0
	FieldTypeHidden  = 1
	FieldTypeBoolean = 2
	FieldTypeLinked  = 3
)

type Folder struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

type Item struct {
	ID             string   `json:"id"`
	OrganizationID *string  `json:"organizationId"`
	CollectionIDs  []string `json:"collectionIds"`
	FolderID       *string  `json:"folderId"`
	Type           int      `json:"type"`
	Name           string   `json:"name"`
	Notes          *string  `json:"notes"`
	Favorite       bool     `json:"favorite"`
	Reprompt       int      `json:"reprompt"`
	Fields         []Field  `json:"fields"`
	Login          *Login   `json:"login"`
	DeletedDate    *string  `json:"deletedDate"`
}

type Field struct {
	Name  *string `json:"name"`
	Value *string `json:"value"`
	Type  int     `json:"type"`
}

type Login struct {
	Username *string    `json:"username"`
	Password *string    `json:"password"`
	TOTP     *string    `json:"totp"`
	URIs     []LoginURI `json:"uris"`
}

type LoginURI struct {
	URI   *string `json:"uri"`
	Match *int    `json:"match"`
}

// DecodeItem converts a raw item returned by the CLI into a typed Item.
func DecodeItem(raw map[string]any) (*Item, error) {
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var it Item
	if err := json.Unmarshal(b, &it); err != nil {
		return nil, err
	}
	return &it, nil
}

type Organization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Collection struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organizationId"`
	Name           string `json:"name"`
}
