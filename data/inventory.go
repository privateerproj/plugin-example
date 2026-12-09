package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// Inventory is what an object storage service reports about its buckets.
//
// This example reads it from a JSON file so it runs without a cloud account.
// A real plugin would build the same structure from the service's API in the
// loader. Fields the service may not report are pointers: nil means "not
// observed", which a step must report as NeedsReview, never as Failed.
type Inventory struct {
	// Service names the object storage service the inventory came from.
	Service string `json:"service"`
	// MFADeleteSupported says whether the service offers an option that
	// requires MFA before an object can be deleted.
	MFADeleteSupported *bool `json:"mfa-delete-supported"`
	// AuditLog describes the service's audit log.
	AuditLog *AuditLog `json:"audit-log"`
	// Buckets lists every bucket the service reported.
	Buckets []Bucket `json:"buckets"`
}

// AuditLog describes what the service's audit log records.
type AuditLog struct {
	RecordsDeletions *bool `json:"records-deletions"`
	RecordsMFAStatus *bool `json:"records-mfa-status"`
}

// Bucket is one bucket and the settings that the CCC.ObjStor controls check.
type Bucket struct {
	Name string `json:"name"`
	// Classification is the bucket's data sensitivity label, such as
	// "restricted".
	Classification string `json:"classification"`
	// ReadKeys and WriteKeys are the KMS keys the bucket policy accepts on
	// read and write requests. An empty list means the policy accepts any key.
	ReadKeys  []string `json:"read-kms-keys"`
	WriteKeys []string `json:"write-kms-keys"`
	// SoftDeleteDays is how long a deleted bucket stays recoverable.
	SoftDeleteDays *int `json:"soft-delete-days"`
	// RetentionLocked says whether the bucket's retention policy is locked
	// against changes.
	RetentionLocked *bool `json:"retention-locked"`
	// DefaultRetentionDays is the retention every new object receives.
	DefaultRetentionDays *int `json:"default-retention-days"`
	// ObjectLock says whether objects under retention cannot be deleted or
	// overwritten.
	ObjectLock *bool `json:"object-lock"`
	// Versioning is "enabled", "suspended" or "disabled".
	Versioning string `json:"versioning"`
	// NoncurrentVersionDays is how long previous versions are kept.
	NoncurrentVersionDays *int `json:"noncurrent-version-days"`
	// AccessLogBucket is where the bucket's access logs are written. Empty
	// means access logging is off.
	AccessLogBucket string `json:"access-log-bucket"`
	// MFADelete says whether MFA delete protection is enabled.
	MFADelete *bool `json:"mfa-delete"`
	// UniformAccess says whether object ACLs are disabled, so the bucket's
	// permissions apply to every object in it.
	UniformAccess *bool `json:"uniform-access"`
}

// ReadInventory reads and checks an inventory file.
func ReadInventory(path string) (*Inventory, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("inventory: %w", err)
	}
	var inv Inventory
	if err := json.Unmarshal(raw, &inv); err != nil {
		return nil, fmt.Errorf("inventory %s: %w", path, err)
	}
	if err := inv.validate(); err != nil {
		return nil, fmt.Errorf("inventory %s: %w", path, err)
	}
	return &inv, nil
}

// validate rejects an inventory a step could misread: one with no buckets, or
// with a bucket that has no name or shares its name with another.
func (inv *Inventory) validate() error {
	if len(inv.Buckets) == 0 {
		return errors.New("lists no buckets")
	}
	seen := map[string]bool{}
	for i, b := range inv.Buckets {
		if b.Name == "" {
			return fmt.Errorf("bucket %d has no name", i)
		}
		if seen[b.Name] {
			return fmt.Errorf("bucket %q is listed twice", b.Name)
		}
		seen[b.Name] = true
	}
	return nil
}
