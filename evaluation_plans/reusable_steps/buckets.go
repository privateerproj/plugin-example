package reusable_steps

import (
	"fmt"
	"slices"

	"github.com/gemaraproj/go-gemara"

	"github.com/privateerproj/plugin-example/data"
)

// HighestClassification is the most sensitive label a bucket can carry in
// this example's inventory.
const HighestClassification = "restricted"

// bucketCheck checks one bucket. It returns problem when the bucket was
// observed not to meet the check, and unknown when the inventory does not
// show the setting. Both empty means the bucket was observed to meet it.
type bucketCheck func(p data.Payload, b data.Bucket) (problem, unknown string)

// everyBucket applies check to every bucket. It fails on the first bucket
// that does not meet the check. Otherwise it asks for review when any bucket's
// setting was not observed, and passes only when every bucket was observed to
// meet it, so a missing setting is never reported as a pass or a failure.
func everyBucket(p data.Payload, check bucketCheck, passed string) (gemara.Result, string, gemara.ConfidenceLevel) {
	if p.Inventory == nil || len(p.Inventory.Buckets) == 0 {
		return gemara.NeedsReview, "no buckets were observed", gemara.Undetermined
	}
	var unknown string
	for _, b := range p.Inventory.Buckets {
		problem, missing := check(p, b)
		if problem != "" {
			return gemara.Failed, fmt.Sprintf("bucket %s: %s", b.Name, problem), gemara.High
		}
		if missing != "" && unknown == "" {
			unknown = fmt.Sprintf("bucket %s: %s", b.Name, missing)
		}
	}
	if unknown != "" {
		return gemara.NeedsReview, unknown, gemara.Undetermined
	}
	return gemara.Passed, fmt.Sprintf("all %d buckets %s", len(p.Inventory.Buckets), passed), gemara.High
}

// untrustedKey returns the first key in keys that is not trusted, or a note
// that the policy accepts any key.
func untrustedKey(trusted, keys []string) string {
	if len(keys) == 0 {
		return "the bucket policy accepts any KMS key"
	}
	for _, key := range keys {
		if !slices.Contains(trusted, key) {
			return fmt.Sprintf("the bucket policy accepts untrusted KMS key %q", key)
		}
	}
	return ""
}

// ReadKeysAreTrusted fails when a bucket accepts read requests that use a KMS
// key the organization does not trust. The bucket policy covers its objects,
// so the same step serves the bucket and the object requirement.
func ReadKeysAreTrusted(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(p data.Payload, b data.Bucket) (string, string) {
		return untrustedKey(p.TrustedKeys, b.ReadKeys), ""
	}, "accept only trusted KMS keys on read")
}

// WriteKeysAreTrusted fails when a bucket accepts write requests that use a
// KMS key the organization does not trust.
func WriteKeysAreTrusted(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(p data.Payload, b data.Bucket) (string, string) {
		return untrustedKey(p.TrustedKeys, b.WriteKeys), ""
	}, "accept only trusted KMS keys on write")
}

// DeletedBucketsAreRecoverable fails when a deleted bucket stays recoverable
// for less than the configured minimum.
func DeletedBucketsAreRecoverable(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(p data.Payload, b data.Bucket) (string, string) {
		if b.SoftDeleteDays == nil {
			return "", "soft delete was not reported"
		}
		if *b.SoftDeleteDays < p.MinSoftDeleteDays {
			return fmt.Sprintf("recoverable for %d days after deletion, want %d", *b.SoftDeleteDays, p.MinSoftDeleteDays), ""
		}
		return "", ""
	}, fmt.Sprintf("stay recoverable for %d days or more after deletion", p.MinSoftDeleteDays))
}

// RetentionPolicyIsLocked fails when a bucket's retention policy can be changed.
func RetentionPolicyIsLocked(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(_ data.Payload, b data.Bucket) (string, string) {
		return flag(b.RetentionLocked, "the retention policy is not locked", "retention lock was not reported")
	}, "have a locked retention policy")
}

// ObjectsGetDefaultRetention fails when new objects in a bucket get no
// retention.
func ObjectsGetDefaultRetention(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(_ data.Payload, b data.Bucket) (string, string) {
		if b.DefaultRetentionDays == nil {
			return "", "default retention was not reported"
		}
		if *b.DefaultRetentionDays < 1 {
			return "new objects get no default retention", ""
		}
		return "", ""
	}, "give new objects a default retention")
}

// ObjectLockIsEnabled fails when objects under retention can still be deleted
// or overwritten.
func ObjectLockIsEnabled(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(_ data.Payload, b data.Bucket) (string, string) {
		return flag(b.ObjectLock, "object lock is off, so retained objects can be deleted", "object lock was not reported")
	}, "lock objects under retention")
}

// VersioningIsEnabled fails when a bucket does not keep object versions. It
// runs first in every CN05 chain: without versioning, no later check applies.
func VersioningIsEnabled(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(_ data.Payload, b data.Bucket) (string, string) {
		switch b.Versioning {
		case "enabled":
			return "", ""
		case "":
			return "", "versioning was not reported"
		default:
			return fmt.Sprintf("versioning is %s", b.Versioning), ""
		}
	}, "have versioning enabled")
}

// PreviousVersionsAreKept fails when a bucket expires previous versions at
// once, so they cannot be recovered.
func PreviousVersionsAreKept(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(_ data.Payload, b data.Bucket) (string, string) {
		if b.NoncurrentVersionDays == nil {
			return "", "how long previous versions are kept was not reported"
		}
		if *b.NoncurrentVersionDays < 1 {
			return "previous versions are deleted at once", ""
		}
		return "", ""
	}, "keep previous versions")
}

// AccessLogsGoToAnotherBucket fails when a bucket has no access logs, or
// writes them to itself.
func AccessLogsGoToAnotherBucket(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(_ data.Payload, b data.Bucket) (string, string) {
		switch b.AccessLogBucket {
		case "":
			return "access logging is off", ""
		case b.Name:
			return "access logs are written to the same bucket", ""
		}
		return "", ""
	}, "write access logs to a separate bucket")
}

// LogBucketsAreRestricted fails when a bucket that stores another bucket's
// access logs is not classified at the highest level.
func LogBucketsAreRestricted(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if p.Inventory == nil {
		return gemara.NeedsReview, "no buckets were observed", gemara.Undetermined
	}
	targets := map[string]bool{}
	for _, b := range p.Inventory.Buckets {
		if b.AccessLogBucket != "" && b.AccessLogBucket != b.Name {
			targets[b.AccessLogBucket] = true
		}
	}
	if len(targets) == 0 {
		return gemara.NotApplicable, "no bucket stores access logs for another bucket", gemara.High
	}
	for _, b := range p.Inventory.Buckets {
		if targets[b.Name] && b.Classification != HighestClassification {
			return gemara.Failed, fmt.Sprintf("bucket %s stores access logs but is classified %q, want %q", b.Name, b.Classification, HighestClassification), gemara.High
		}
		delete(targets, b.Name)
	}
	for name := range targets {
		return gemara.NeedsReview, fmt.Sprintf("access logs go to bucket %s, which is not in the inventory", name), gemara.Undetermined
	}
	return gemara.Passed, fmt.Sprintf("every access log bucket is classified %q", HighestClassification), gemara.High
}

// MFADeleteIsEnabled fails when a bucket allows deletes without MFA.
func MFADeleteIsEnabled(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(_ data.Payload, b data.Bucket) (string, string) {
		return flag(b.MFADelete, "objects can be deleted without MFA", "MFA delete was not reported")
	}, "require MFA to delete objects")
}

// UniformAccessIsEnabled fails when object ACLs can give objects in a bucket
// different permissions.
func UniformAccessIsEnabled(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	return everyBucket(p, func(_ data.Payload, b data.Bucket) (string, string) {
		return flag(b.UniformAccess, "object ACLs can give objects different permissions", "uniform access was not reported")
	}, "apply the same permissions to every object")
}

// flag turns an optional setting into a bucketCheck result: nil is unknown,
// false is the problem.
func flag(value *bool, problem, unknown string) (string, string) {
	switch {
	case value == nil:
		return "", unknown
	case !*value:
		return problem, ""
	}
	return "", ""
}
