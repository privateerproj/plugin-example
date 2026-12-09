package evaluation_plans

import (
	"github.com/gemaraproj/go-gemara"

	"github.com/privateerproj/plugin-example/data"
	"github.com/privateerproj/plugin-example/evaluation_plans/reusable_steps"
)

// TypedStep is the signature every step in this plugin uses. It receives the
// plugin's own data.Payload rather than an untyped any; the SDK's typed
// registration helpers (pluginkit.AddEvaluationSuiteTyped and
// ...TypedForAllCatalogs) adapt it to gemara.AssessmentStep. Always register
// through those helpers: wrapping a step in a local closure erases its
// function name from the evaluation log.
type TypedStep func(data.Payload) (gemara.Result, string, gemara.ConfidenceLevel)

var (
	// Add more entries here if other catalogs or catalog versions are adopted by the plugin
	// Then use pluginkit.AddEvaluationSuiteTyped to make these available to the user
	// Exported so package main can reference it. snake_case preserves the
	// catalog id's casing, and most ids are lowercase, so the Suite_ prefix
	// is what guarantees the identifier is exported.
	Suite_CCC_ObjStor = map[string][]TypedStep{
		// Every assessment id in the catalog is listed. Steps in one entry run in
		// order and stop at the first one that does not pass.
		"CCC.ObjStor.CN01.AR01": {
			/* When a request is made to read a bucket, the service
			MUST prevent any request using KMS keys not listed as trusted by
			the organization.
			*/
			reusable_steps.ReadKeysAreTrusted,
		},
		"CCC.ObjStor.CN01.AR02": {
			/* When a request is made to read an object, the service
			MUST prevent any request using KMS keys not listed as trusted by
			the organization.
			*/
			reusable_steps.ReadKeysAreTrusted,
		},
		"CCC.ObjStor.CN01.AR03": {
			/* When a request is made to write to a bucket, the service MUST
			prevent any request using KMS keys not listed as trusted by the
			organization.
			*/
			reusable_steps.WriteKeysAreTrusted,
		},
		"CCC.ObjStor.CN01.AR04": {
			/* When a request is made to write to an object, the service MUST
			prevent any request using KMS keys not listed as trusted by the
			organization.
			*/
			reusable_steps.WriteKeysAreTrusted,
		},
		"CCC.ObjStor.CN03.AR01": {
			/* When an object storage bucket deletion is attempted, the bucket MUST be
			fully recoverable for a set time-frame after deletion is requested.
			*/
			reusable_steps.DeletedBucketsAreRecoverable,
		},
		"CCC.ObjStor.CN03.AR02": {
			/* When an attempt is made to modify the retention policy for an object
			storage bucket, the service MUST prevent the policy from being modified.
			*/
			reusable_steps.RetentionPolicyIsLocked,
		},
		"CCC.ObjStor.CN04.AR01": {
			/* When an object is uploaded to the object storage system, the object
			MUST automatically receive a default retention policy that prevents
			premature deletion or modification.
			*/
			reusable_steps.ObjectsGetDefaultRetention,
		},
		"CCC.ObjStor.CN04.AR02": {
			/* When an attempt is made to delete or modify an object that is subject
			to an active retention policy, the service MUST prevent the action
			from being completed.
			*/
			reusable_steps.ObjectLockIsEnabled,
		},
		"CCC.ObjStor.CN05.AR01": {
			/* When an object is uploaded to the object storage bucket, the object
			MUST be stored with a unique identifier.
			*/
			reusable_steps.VersioningIsEnabled,
		},
		"CCC.ObjStor.CN05.AR02": {
			/* When an object is modified, the service MUST assign a new unique
			identifier to the modified object to differentiate it from the
			previous version.
			*/
			reusable_steps.VersioningIsEnabled,
		},
		"CCC.ObjStor.CN05.AR03": {
			/* When an object is modified, the service MUST allow for recovery
			of previous versions of the object.
			*/
			reusable_steps.VersioningIsEnabled,
			reusable_steps.PreviousVersionsAreKept,
		},
		"CCC.ObjStor.CN05.AR04": {
			/* When an object is deleted, the service MUST retain other versions of
			the object to allow for recovery of previous versions.
			*/
			reusable_steps.VersioningIsEnabled,
			reusable_steps.PreviousVersionsAreKept,
		},
		"CCC.ObjStor.CN06.AR01": {
			/* When an object storage bucket is accessed, the service MUST store
			access logs in a separate data store.
			*/
			reusable_steps.AccessLogsGoToAnotherBucket,
		},
		"CCC.ObjStor.CN06.AR02": {
			/* When an object storage bucket stores access logs for other object
			storage buckets, the bucket MUST be classified as the highest
			possible sensitivity level.
			*/
			reusable_steps.LogBucketsAreRestricted,
		},
		"CCC.ObjStor.CN07.AR01": {
			/* The object storage service MUST support a configuration option that
			requires MFA to be successfully completed before any object deletion
			can be attempted, regardless of the request interface.
			*/
			reusable_steps.ServiceSupportsMFADelete,
		},
		"CCC.ObjStor.CN07.AR02": {
			/* When MFA deletion protection is enabled on a bucket or object
			namespace, the service MUST deny any deletion request from an identity
			that has not satisfied the MFA requirement at the time of the request.
			*/
			reusable_steps.MFADeleteIsEnabled,
		},
		"CCC.ObjStor.CN07.AR03": {
			/* When an attempt is made to delete an object, the service's audit logs MUST
			clearly record each deletion attempt, including whether MFA was required
			and whether validation was met.
			*/
			reusable_steps.AuditLogRecordsDeletions,
		},
		"CCC.ObjStor.CN02.AR01": {
			/* When a permission set is allowed for an object in a bucket, the
			service MUST allow the same permission set to access all objects
			in the same bucket.
			*/
			reusable_steps.UniformAccessIsEnabled,
		},
		"CCC.ObjStor.CN02.AR02": {
			/* When a permission set is denied for an object in a bucket, the
			service MUST deny the same permission set to access all objects
			in the same bucket.
			*/
			reusable_steps.UniformAccessIsEnabled,
		},
	}
)
