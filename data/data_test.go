package data

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/privateerproj/privateer-sdk/config"
)

func writeFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "inventory.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadInventory(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{name: "valid", body: `{"buckets":[{"name":"a","object-lock":true},{"name":"b"}]}`},
		{name: "not json", body: `buckets: []`, wantErr: "invalid character"},
		{name: "no buckets", body: `{"buckets":[]}`, wantErr: "lists no buckets"},
		{name: "unnamed bucket", body: `{"buckets":[{"name":"a"},{"versioning":"enabled"}]}`, wantErr: "bucket 1 has no name"},
		{name: "duplicate bucket", body: `{"buckets":[{"name":"a"},{"name":"a"}]}`, wantErr: `bucket "a" is listed twice`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inv, err := ReadInventory(writeFile(t, tc.body))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := inv.Buckets[0]; got.ObjectLock == nil || !*got.ObjectLock {
				t.Errorf("bucket a object-lock = %v, want true", got.ObjectLock)
			}
			if got := inv.Buckets[1]; got.ObjectLock != nil {
				t.Errorf("bucket b object-lock = %v, want nil when the file leaves it out", *got.ObjectLock)
			}
		})
	}
}

func TestReadInventoryMissingFile(t *testing.T) {
	_, err := ReadInventory(filepath.Join(t.TempDir(), "absent.json"))
	if err == nil || !os.IsNotExist(unwrapAll(err)) {
		t.Fatalf("err = %v, want a not exist error", err)
	}
}

func unwrapAll(err error) error {
	for {
		next, ok := err.(interface{ Unwrap() error })
		if !ok {
			return err
		}
		err = next.Unwrap()
	}
}

func TestLoader(t *testing.T) {
	inventory := writeFile(t, `{"buckets":[{"name":"a"}]}`)
	tests := []struct {
		name    string
		vars    map[string]any
		wantErr string
		wantMin int
		wantKey []string
	}{
		{
			name:    "list from YAML",
			vars:    map[string]any{"inventory": inventory, "trusted-kms-keys": []any{"key-a", "key-b"}},
			wantMin: DefaultMinSoftDeleteDays,
			wantKey: []string{"key-a", "key-b"},
		},
		{
			name:    "list from code",
			vars:    map[string]any{"inventory": inventory, "trusted-kms-keys": []string{"key-a"}, "min-soft-delete-days": 14},
			wantMin: 14,
			wantKey: []string{"key-a"},
		},
		{name: "missing file", vars: map[string]any{"inventory": inventory + ".gone", "trusted-kms-keys": []any{"key-a"}}, wantErr: "inventory:"},
		{name: "no trusted keys", vars: map[string]any{"inventory": inventory}, wantErr: "set at least one KMS key"},
		{name: "empty trusted keys", vars: map[string]any{"inventory": inventory, "trusted-kms-keys": []any{}}, wantErr: "set at least one KMS key"},
		{name: "trusted keys not a list", vars: map[string]any{"inventory": inventory, "trusted-kms-keys": "key-a"}, wantErr: "must be a list of strings, got string"},
		{name: "trusted key not a string", vars: map[string]any{"inventory": inventory, "trusted-kms-keys": []any{"key-a", 7}}, wantErr: "entry 1 must be a non-empty string"},
		{name: "trusted key empty", vars: map[string]any{"inventory": inventory, "trusted-kms-keys": []any{""}}, wantErr: "entry 0 must be a non-empty string"},
		{name: "minimum below one", vars: map[string]any{"inventory": inventory, "trusted-kms-keys": []any{"key-a"}, "min-soft-delete-days": 0}, wantErr: "must be 1 or more, got 0"},
		{name: "minimum not a number", vars: map[string]any{"inventory": inventory, "trusted-kms-keys": []any{"key-a"}, "min-soft-delete-days": "seven"}, wantErr: "must be 1 or more, got 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Loader(&config.Config{Vars: tc.vars})
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
				}
				if got != nil {
					t.Errorf("payload = %v, want nil with an error", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			p := got.(Payload)
			if p.MinSoftDeleteDays != tc.wantMin {
				t.Errorf("MinSoftDeleteDays = %d, want %d", p.MinSoftDeleteDays, tc.wantMin)
			}
			if strings.Join(p.TrustedKeys, ",") != strings.Join(tc.wantKey, ",") {
				t.Errorf("TrustedKeys = %v, want %v", p.TrustedKeys, tc.wantKey)
			}
			if p.Inventory == nil || p.Inventory.Buckets[0].Name != "a" {
				t.Errorf("Inventory = %+v, want bucket a", p.Inventory)
			}
		})
	}
}
