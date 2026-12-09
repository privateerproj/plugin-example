package data

import (
	"fmt"

	"github.com/privateerproj/privateer-sdk/config"
)

// DefaultMinSoftDeleteDays is used when the config sets no
// min-soft-delete-days.
const DefaultMinSoftDeleteDays = 7

// Payload is what the loader observed. Every step receives it.
type Payload struct {
	Config *config.Config
	// Inventory is the object storage service as the loader observed it.
	Inventory *Inventory
	// TrustedKeys are the KMS keys the organization trusts, from the
	// trusted-kms-keys var.
	TrustedKeys []string
	// MinSoftDeleteDays is how long a deleted bucket must stay recoverable.
	MinSoftDeleteDays int
}

// Loader reads the inventory file named by the inventory var. It does all the
// I/O, once, before any step runs, and returns an error rather than a partial
// payload so a loader problem is never reported as a failed control.
func Loader(cfg *config.Config) (payload any, err error) {
	inventory, err := ReadInventory(cfg.GetString("inventory"))
	if err != nil {
		return nil, err
	}
	trusted, err := stringList(cfg, "trusted-kms-keys")
	if err != nil {
		return nil, err
	}
	if len(trusted) == 0 {
		return nil, fmt.Errorf("trusted-kms-keys: set at least one KMS key the organization trusts")
	}
	minDays := DefaultMinSoftDeleteDays
	if _, set := cfg.Vars["min-soft-delete-days"]; set {
		minDays = cfg.GetInt("min-soft-delete-days")
		if minDays < 1 {
			return nil, fmt.Errorf("min-soft-delete-days: must be 1 or more, got %d", minDays)
		}
	}
	return Payload{
		Config:            cfg,
		Inventory:         inventory,
		TrustedKeys:       trusted,
		MinSoftDeleteDays: minDays,
	}, nil
}

// stringList reads a list var. A YAML list reaches the plugin as []any, which
// config.GetStringSlice does not accept in SDK v1.34.1, so this reads the raw
// value and checks each entry is a string.
func stringList(cfg *config.Config, key string) ([]string, error) {
	raw, _ := cfg.GetVar(key)
	switch list := raw.(type) {
	case nil:
		return nil, nil
	case []string:
		return list, nil
	case []any:
		out := make([]string, 0, len(list))
		for i, v := range list {
			s, ok := v.(string)
			if !ok || s == "" {
				return nil, fmt.Errorf("%s: entry %d must be a non-empty string", key, i)
			}
			out = append(out, s)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("%s: must be a list of strings, got %T", key, raw)
	}
}
