package reusable_steps

import (
	"github.com/gemaraproj/go-gemara"

	"github.com/privateerproj/plugin-example/data"
)

// ServiceSupportsMFADelete fails when the service offers no option to require
// MFA before an object is deleted.
func ServiceSupportsMFADelete(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if p.Inventory == nil || p.Inventory.MFADeleteSupported == nil {
		return gemara.NeedsReview, "the service did not report whether it supports MFA delete", gemara.Undetermined
	}
	if !*p.Inventory.MFADeleteSupported {
		return gemara.Failed, "the service has no option to require MFA before a delete", gemara.High
	}
	return gemara.Passed, "the service can require MFA before a delete", gemara.High
}

// AuditLogRecordsDeletions fails when the audit log does not record each
// deletion attempt and whether MFA was required and met.
func AuditLogRecordsDeletions(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if p.Inventory == nil || p.Inventory.AuditLog == nil {
		return gemara.NeedsReview, "the service did not describe its audit log", gemara.Undetermined
	}
	log := p.Inventory.AuditLog
	if log.RecordsDeletions == nil || log.RecordsMFAStatus == nil {
		return gemara.NeedsReview, "the audit log settings for deletions or MFA were not reported", gemara.Undetermined
	}
	if !*log.RecordsDeletions {
		return gemara.Failed, "the audit log does not record deletion attempts", gemara.High
	}
	if !*log.RecordsMFAStatus {
		return gemara.Failed, "the audit log records deletions but not whether MFA was required and met", gemara.High
	}
	return gemara.Passed, "the audit log records every deletion attempt with its MFA status", gemara.High
}
