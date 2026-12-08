// Package bitwarden is a thin wrapper around the official `bw` CLI.
package bitwarden

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// ErrNotFound is returned when the requested object does not exist in the vault.
var ErrNotFound = errors.New("object not found")

// Options controls how the client locates the CLI and authenticates.
type Options struct {
	CLIPath        string
	AppDataDir     string
	ServerURL      string
	Session        string
	ClientID       string
	ClientSecret   string
	MasterPassword string
	Sync           bool
}

// Client runs `bw` commands against an unlocked vault.
type Client struct {
	bin     string
	appData string
	session string

	// The CLI keeps its state in a single local data file, so concurrent
	// invocations can clobber each other. Serialize every call.
	mu sync.Mutex
}

type status struct {
	Status    string `json:"status"`
	ServerURL string `json:"serverUrl"`
	UserEmail string `json:"userEmail"`
}

// New returns a client with an unlocked vault, logging in and unlocking as needed.
func New(ctx context.Context, opts Options) (*Client, error) {
	bin := opts.CLIPath
	if bin == "" {
		bin = "bw"
	}
	c := &Client{bin: bin, appData: opts.AppDataDir, session: opts.Session}

	st, err := c.status(ctx)
	if err != nil {
		return nil, err
	}

	switch st.Status {
	case "unauthenticated":
		if opts.ClientID == "" || opts.ClientSecret == "" {
			return nil, errors.New("the bw CLI is not logged in: set client_id and client_secret, or run `bw login` first")
		}
		// Check before logging in, so a missing password doesn't leave a login behind.
		if opts.MasterPassword == "" {
			return nil, errors.New("logging in with an API key also needs master_password: Bitwarden uses it to decrypt the vault")
		}
		if opts.ServerURL != "" {
			if _, err := c.run(ctx, nil, nil, "config", "server", opts.ServerURL); err != nil {
				return nil, fmt.Errorf("setting server url: %w", err)
			}
		}
		env := []string{"BW_CLIENTID=" + opts.ClientID, "BW_CLIENTSECRET=" + opts.ClientSecret}
		if _, err := c.run(ctx, nil, env, "login", "--apikey"); err != nil {
			return nil, fmt.Errorf("logging in with api key: %w", err)
		}
		fallthrough
	case "locked":
		if opts.MasterPassword == "" {
			return nil, errors.New("the vault is locked: set master_password, or provide an unlocked session via session / BW_SESSION")
		}
		env := []string{"BW_PASSWORD=" + opts.MasterPassword}
		out, err := c.run(ctx, nil, env, "unlock", "--passwordenv", "BW_PASSWORD", "--raw")
		if err != nil {
			return nil, fmt.Errorf("unlocking vault (is the master password correct?): %w", err)
		}
		c.session = strings.TrimSpace(string(out))
	case "unlocked":
	default:
		return nil, fmt.Errorf("unexpected bw status %q", st.Status)
	}

	if opts.Sync {
		if _, err := c.run(ctx, nil, nil, "sync"); err != nil {
			return nil, fmt.Errorf("syncing vault: %w", err)
		}
	}
	return c, nil
}

func (c *Client) status(ctx context.Context) (*status, error) {
	out, err := c.run(ctx, nil, nil, "status")
	if err != nil {
		return nil, fmt.Errorf("checking bw status: %w", err)
	}
	var st status
	if err := json.Unmarshal(out, &st); err != nil {
		return nil, fmt.Errorf("parsing bw status output: %w", err)
	}
	return &st, nil
}

// run executes the CLI and returns stdout. Secrets are passed via env or stdin,
// never as arguments, so they don't show up in the process list.
func (c *Client) run(ctx context.Context, stdin []byte, env []string, args ...string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	cmd := exec.CommandContext(ctx, c.bin, append(args, "--nointeraction")...)
	cmd.Env = append(os.Environ(), env...)
	if c.session != "" {
		cmd.Env = append(cmd.Env, "BW_SESSION="+c.session)
	}
	if c.appData != "" {
		cmd.Env = append(cmd.Env, "BITWARDENCLI_APPDATA_DIR="+c.appData)
	}
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	if err := cmd.Run(); err != nil {
		msg := cleanError(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if strings.Contains(strings.ToLower(msg), "not found") {
			return nil, ErrNotFound
		}
		if msg == "" {
			return nil, fmt.Errorf("bw %s: %w", args[0], err)
		}
		return nil, fmt.Errorf("bw %s: %s", args[0], msg)
	}
	return stdout.Bytes(), nil
}

// cleanError drops the SDK's internal log lines (`ERROR bitwarden_core::...`)
// that the CLI prints to stderr ahead of the actual message.
func cleanError(stderr string) string {
	var lines []string
	for _, l := range strings.Split(stderr, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "ERROR bitwarden_") {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}

func encode(obj any) ([]byte, error) {
	b, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}
	return []byte(base64.StdEncoding.EncodeToString(b)), nil
}

func (c *Client) get(ctx context.Context, kind, id string, out any) error {
	b, err := c.run(ctx, nil, nil, "get", kind, id)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func (c *Client) create(ctx context.Context, kind string, obj, out any) error {
	in, err := encode(obj)
	if err != nil {
		return err
	}
	b, err := c.run(ctx, in, nil, "create", kind)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func (c *Client) edit(ctx context.Context, kind, id string, obj, out any) error {
	in, err := encode(obj)
	if err != nil {
		return err
	}
	b, err := c.run(ctx, in, nil, "edit", kind, id)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func (c *Client) GetFolder(ctx context.Context, id string) (*Folder, error) {
	var f Folder
	if err := c.get(ctx, "folder", id, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

func (c *Client) CreateFolder(ctx context.Context, name string) (*Folder, error) {
	var f Folder
	if err := c.create(ctx, "folder", Folder{Name: name}, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

func (c *Client) EditFolder(ctx context.Context, id, name string) (*Folder, error) {
	var f Folder
	if err := c.edit(ctx, "folder", id, Folder{Name: name}, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

func (c *Client) DeleteFolder(ctx context.Context, id string) error {
	_, err := c.run(ctx, nil, nil, "delete", "folder", id)
	return err
}

// GetItem returns the item as raw JSON so callers can preserve fields they
// don't manage (password history, passkeys, attachments, ...) when editing.
func (c *Client) GetItem(ctx context.Context, id string) (map[string]any, error) {
	var raw map[string]any
	if err := c.get(ctx, "item", id, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func (c *Client) CreateItem(ctx context.Context, raw map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := c.create(ctx, "item", raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) EditItem(ctx context.Context, id string, raw map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := c.edit(ctx, "item", id, raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) DeleteItem(ctx context.Context, id string, permanent bool) error {
	args := []string{"delete", "item", id}
	if permanent {
		args = append(args, "--permanent")
	}
	_, err := c.run(ctx, nil, nil, args...)
	return err
}

func (c *Client) ListOrganizations(ctx context.Context) ([]Organization, error) {
	b, err := c.run(ctx, nil, nil, "list", "organizations")
	if err != nil {
		return nil, err
	}
	var orgs []Organization
	return orgs, json.Unmarshal(b, &orgs)
}

func (c *Client) ListCollections(ctx context.Context, organizationID string) ([]Collection, error) {
	b, err := c.run(ctx, nil, nil, "list", "collections", "--organizationid", organizationID)
	if err != nil {
		return nil, err
	}
	var cols []Collection
	return cols, json.Unmarshal(b, &cols)
}

// MoveItem moves a personal item into an organization, keeping its ID and
// history. Bitwarden can't move items back out of an organization.
func (c *Client) MoveItem(ctx context.Context, id, organizationID string, collectionIDs []string) (map[string]any, error) {
	in, err := encode(collectionIDs)
	if err != nil {
		return nil, err
	}
	b, err := c.run(ctx, in, nil, "move", id, organizationID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	return out, json.Unmarshal(b, &out)
}

// EditItemCollections sets an organization item's collections. A plain item
// edit ignores collection changes. The list must not be empty: an item in no
// collection becomes invisible to the CLI.
func (c *Client) EditItemCollections(ctx context.Context, id, organizationID string, collectionIDs []string) (map[string]any, error) {
	if len(collectionIDs) == 0 {
		return nil, errors.New("an organization item must belong to at least one collection")
	}
	in, err := encode(collectionIDs)
	if err != nil {
		return nil, err
	}
	b, err := c.run(ctx, in, nil, "edit", "item-collections", id, "--organizationid", organizationID)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	return out, json.Unmarshal(b, &out)
}
