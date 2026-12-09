package reusable_steps

import (
	"strings"
	"testing"

	"github.com/gemaraproj/go-gemara"

	"github.com/privateerproj/plugin-example/data"
)

type step func(data.Payload) (gemara.Result, string, gemara.ConfidenceLevel)

type stepCase struct {
	name    string
	payload data.Payload
	want    gemara.Result
	// msg must appear in the step's message.
	msg string
}

func runCases(t *testing.T, s step, cases []stepCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, msg, confidence := s(tc.payload)
			if got != tc.want {
				t.Fatalf("result = %v (%q), want %v", got, msg, tc.want)
			}
			if !strings.Contains(msg, tc.msg) {
				t.Errorf("message = %q, want it to contain %q", msg, tc.msg)
			}
			want := gemara.High
			if got == gemara.NeedsReview {
				want = gemara.Undetermined
			}
			if confidence != want {
				t.Errorf("confidence = %v, want %v", confidence, want)
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }

// good returns a bucket that meets every check.
func good(name string) data.Bucket {
	return data.Bucket{
		Name:                  name,
		Classification:        "internal",
		ReadKeys:              []string{"key-a"},
		WriteKeys:             []string{"key-a"},
		SoftDeleteDays:        ptr(30),
		RetentionLocked:       ptr(true),
		DefaultRetentionDays:  ptr(365),
		ObjectLock:            ptr(true),
		Versioning:            "enabled",
		NoncurrentVersionDays: ptr(90),
		AccessLogBucket:       "logs",
		MFADelete:             ptr(true),
		UniformAccess:         ptr(true),
	}
}

// with builds a payload from buckets, after changing the last one with edit.
func with(edit func(*data.Bucket), buckets ...data.Bucket) data.Payload {
	if edit != nil {
		edit(&buckets[len(buckets)-1])
	}
	return data.Payload{
		Inventory:         &data.Inventory{Buckets: buckets},
		TrustedKeys:       []string{"key-a", "key-b"},
		MinSoftDeleteDays: 7,
	}
}

func TestEveryBucketWithoutInventory(t *testing.T) {
	steps := map[string]step{
		"ReadKeysAreTrusted":           ReadKeysAreTrusted,
		"DeletedBucketsAreRecoverable": DeletedBucketsAreRecoverable,
		"VersioningIsEnabled":          VersioningIsEnabled,
		"LogBucketsAreRestricted":      LogBucketsAreRestricted,
		"ServiceSupportsMFADelete":     ServiceSupportsMFADelete,
		"AuditLogRecordsDeletions":     AuditLogRecordsDeletions,
	}
	for name, s := range steps {
		t.Run(name, func(t *testing.T) {
			runCases(t, s, []stepCase{{name: "nil inventory", payload: data.Payload{}, want: gemara.NeedsReview}})
		})
	}
}

func TestEveryBucketReportsFailureBeforeUnknown(t *testing.T) {
	// The first bucket is unknown and the second fails: the failure wins,
	// because one observed failure is enough to fail the requirement.
	unknown := good("a")
	unknown.ObjectLock = nil
	runCases(t, ObjectLockIsEnabled, []stepCase{{
		name:    "unknown then failed",
		payload: with(func(b *data.Bucket) { b.ObjectLock = ptr(false) }, unknown, good("b")),
		want:    gemara.Failed,
		msg:     "bucket b:",
	}})
}

func TestReadKeysAreTrusted(t *testing.T) {
	runCases(t, ReadKeysAreTrusted, []stepCase{
		{name: "trusted", payload: with(nil, good("a"), good("b")), want: gemara.Passed, msg: "all 2 buckets"},
		{name: "untrusted key", payload: with(func(b *data.Bucket) { b.ReadKeys = []string{"key-a", "key-z"} }, good("a")), want: gemara.Failed, msg: `"key-z"`},
		{name: "any key", payload: with(func(b *data.Bucket) { b.ReadKeys = nil }, good("a")), want: gemara.Failed, msg: "accepts any KMS key"},
		{name: "write keys ignored", payload: with(func(b *data.Bucket) { b.WriteKeys = []string{"key-z"} }, good("a")), want: gemara.Passed},
	})
}

func TestWriteKeysAreTrusted(t *testing.T) {
	runCases(t, WriteKeysAreTrusted, []stepCase{
		{name: "trusted", payload: with(nil, good("a")), want: gemara.Passed},
		{name: "untrusted key", payload: with(func(b *data.Bucket) { b.WriteKeys = []string{"key-z"} }, good("a")), want: gemara.Failed, msg: "bucket a:"},
		{name: "any key", payload: with(func(b *data.Bucket) { b.WriteKeys = []string{} }, good("a")), want: gemara.Failed, msg: "any KMS key"},
	})
}

func TestDeletedBucketsAreRecoverable(t *testing.T) {
	runCases(t, DeletedBucketsAreRecoverable, []stepCase{
		{name: "long enough", payload: with(nil, good("a")), want: gemara.Passed, msg: "7 days or more"},
		{name: "exactly the minimum", payload: with(func(b *data.Bucket) { b.SoftDeleteDays = ptr(7) }, good("a")), want: gemara.Passed},
		{name: "too short", payload: with(func(b *data.Bucket) { b.SoftDeleteDays = ptr(6) }, good("a")), want: gemara.Failed, msg: "recoverable for 6 days after deletion, want 7"},
		{name: "off", payload: with(func(b *data.Bucket) { b.SoftDeleteDays = ptr(0) }, good("a")), want: gemara.Failed},
		{name: "not reported", payload: with(func(b *data.Bucket) { b.SoftDeleteDays = nil }, good("a")), want: gemara.NeedsReview, msg: "soft delete was not reported"},
	})
}

func TestRetentionPolicyIsLocked(t *testing.T) {
	runCases(t, RetentionPolicyIsLocked, []stepCase{
		{name: "locked", payload: with(nil, good("a")), want: gemara.Passed},
		{name: "unlocked", payload: with(func(b *data.Bucket) { b.RetentionLocked = ptr(false) }, good("a")), want: gemara.Failed, msg: "not locked"},
		{name: "not reported", payload: with(func(b *data.Bucket) { b.RetentionLocked = nil }, good("a")), want: gemara.NeedsReview},
	})
}

func TestObjectsGetDefaultRetention(t *testing.T) {
	runCases(t, ObjectsGetDefaultRetention, []stepCase{
		{name: "set", payload: with(nil, good("a")), want: gemara.Passed},
		{name: "zero", payload: with(func(b *data.Bucket) { b.DefaultRetentionDays = ptr(0) }, good("a")), want: gemara.Failed, msg: "no default retention"},
		{name: "not reported", payload: with(func(b *data.Bucket) { b.DefaultRetentionDays = nil }, good("a")), want: gemara.NeedsReview},
	})
}

func TestObjectLockIsEnabled(t *testing.T) {
	runCases(t, ObjectLockIsEnabled, []stepCase{
		{name: "on", payload: with(nil, good("a")), want: gemara.Passed},
		{name: "off", payload: with(func(b *data.Bucket) { b.ObjectLock = ptr(false) }, good("a")), want: gemara.Failed},
		{name: "not reported", payload: with(func(b *data.Bucket) { b.ObjectLock = nil }, good("a")), want: gemara.NeedsReview, msg: "bucket a: object lock was not reported"},
	})
}

func TestVersioningIsEnabled(t *testing.T) {
	runCases(t, VersioningIsEnabled, []stepCase{
		{name: "enabled", payload: with(nil, good("a")), want: gemara.Passed},
		{name: "suspended", payload: with(func(b *data.Bucket) { b.Versioning = "suspended" }, good("a")), want: gemara.Failed, msg: "versioning is suspended"},
		{name: "disabled", payload: with(func(b *data.Bucket) { b.Versioning = "disabled" }, good("a")), want: gemara.Failed},
		{name: "not reported", payload: with(func(b *data.Bucket) { b.Versioning = "" }, good("a")), want: gemara.NeedsReview},
	})
}

func TestPreviousVersionsAreKept(t *testing.T) {
	runCases(t, PreviousVersionsAreKept, []stepCase{
		{name: "kept", payload: with(nil, good("a")), want: gemara.Passed},
		{name: "expired at once", payload: with(func(b *data.Bucket) { b.NoncurrentVersionDays = ptr(0) }, good("a")), want: gemara.Failed, msg: "deleted at once"},
		{name: "not reported", payload: with(func(b *data.Bucket) { b.NoncurrentVersionDays = nil }, good("a")), want: gemara.NeedsReview},
	})
}

func TestAccessLogsGoToAnotherBucket(t *testing.T) {
	runCases(t, AccessLogsGoToAnotherBucket, []stepCase{
		{name: "separate", payload: with(nil, good("a")), want: gemara.Passed},
		{name: "off", payload: with(func(b *data.Bucket) { b.AccessLogBucket = "" }, good("a")), want: gemara.Failed, msg: "access logging is off"},
		{name: "same bucket", payload: with(func(b *data.Bucket) { b.AccessLogBucket = "a" }, good("a")), want: gemara.Failed, msg: "same bucket"},
	})
}

func TestLogBucketsAreRestricted(t *testing.T) {
	logs := func(class string) data.Bucket {
		b := good("logs")
		b.AccessLogBucket = ""
		b.Classification = class
		return b
	}
	runCases(t, LogBucketsAreRestricted, []stepCase{
		{name: "restricted", payload: with(nil, good("a"), logs("restricted")), want: gemara.Passed},
		{name: "not restricted", payload: with(nil, good("a"), logs("internal")), want: gemara.Failed, msg: `bucket logs stores access logs but is classified "internal"`},
		{name: "target not in inventory", payload: with(nil, good("a")), want: gemara.NeedsReview, msg: "access logs go to bucket logs"},
		{name: "no log targets", payload: with(func(b *data.Bucket) { b.AccessLogBucket = "" }, good("a")), want: gemara.NotApplicable},
		{name: "self logging is not a target", payload: with(func(b *data.Bucket) { b.AccessLogBucket = "a" }, good("a")), want: gemara.NotApplicable},
	})
}

func TestMFADeleteIsEnabled(t *testing.T) {
	runCases(t, MFADeleteIsEnabled, []stepCase{
		{name: "on", payload: with(nil, good("a")), want: gemara.Passed},
		{name: "off", payload: with(func(b *data.Bucket) { b.MFADelete = ptr(false) }, good("a")), want: gemara.Failed, msg: "without MFA"},
		{name: "not reported", payload: with(func(b *data.Bucket) { b.MFADelete = nil }, good("a")), want: gemara.NeedsReview},
	})
}

func TestUniformAccessIsEnabled(t *testing.T) {
	runCases(t, UniformAccessIsEnabled, []stepCase{
		{name: "on", payload: with(nil, good("a")), want: gemara.Passed},
		{name: "off", payload: with(func(b *data.Bucket) { b.UniformAccess = ptr(false) }, good("a")), want: gemara.Failed, msg: "object ACLs"},
		{name: "not reported", payload: with(func(b *data.Bucket) { b.UniformAccess = nil }, good("a")), want: gemara.NeedsReview},
	})
}

func TestServiceSupportsMFADelete(t *testing.T) {
	service := func(supported *bool) data.Payload {
		p := with(nil, good("a"))
		p.Inventory.MFADeleteSupported = supported
		return p
	}
	runCases(t, ServiceSupportsMFADelete, []stepCase{
		{name: "supported", payload: service(ptr(true)), want: gemara.Passed},
		{name: "not supported", payload: service(ptr(false)), want: gemara.Failed},
		{name: "not reported", payload: service(nil), want: gemara.NeedsReview},
	})
}

func TestAuditLogRecordsDeletions(t *testing.T) {
	audit := func(log *data.AuditLog) data.Payload {
		p := with(nil, good("a"))
		p.Inventory.AuditLog = log
		return p
	}
	runCases(t, AuditLogRecordsDeletions, []stepCase{
		{name: "records both", payload: audit(&data.AuditLog{RecordsDeletions: ptr(true), RecordsMFAStatus: ptr(true)}), want: gemara.Passed},
		{name: "no deletions", payload: audit(&data.AuditLog{RecordsDeletions: ptr(false), RecordsMFAStatus: ptr(true)}), want: gemara.Failed, msg: "does not record deletion"},
		{name: "no MFA status", payload: audit(&data.AuditLog{RecordsDeletions: ptr(true), RecordsMFAStatus: ptr(false)}), want: gemara.Failed, msg: "not whether MFA"},
		{name: "partly reported", payload: audit(&data.AuditLog{RecordsDeletions: ptr(true)}), want: gemara.NeedsReview},
		{name: "no audit log", payload: audit(nil), want: gemara.NeedsReview},
	})
}
