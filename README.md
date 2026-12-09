# Privateer Plugin for plugin-example

A worked example of a Privateer plugin. It evaluates an object storage
service against the
[CCC.ObjStor](data/catalogs) control catalog, and every one of its 19
requirements runs a real step.

It reads the service from a local JSON inventory, so you can build it, run it
and change it without a cloud account. A real plugin keeps the same shape and
fills the inventory from the service's API instead.

## Try it

You need Go and [pvtr](https://github.com/privateerproj/pvtr).

```sh
make build
./plugin-example debug --config examples/local/privateer.yml --service local-storage
```

Each requirement logs one line. The example inventory has a bucket with
problems, so you see passes, failures and two requirements that need review:

```text
[INFO]  CCC.ObjStor.CN01.AR01: all 3 buckets accept only trusted KMS keys on read
[ERROR] CCC.ObjStor.CN03.AR01: bucket build-artifacts: recoverable for 3 days after deletion, want 7
[WARN]  CCC.ObjStor.CN04.AR02: bucket access-logs: object lock was not reported
```

The full results are in `evaluation_results/local-storage/local-storage.yaml`.

To run it through pvtr, install the binary you just built and run the same
config:

```sh
pvtr install --local ./plugin-example
pvtr list --installed
pvtr run -c examples/local/privateer.yml
```

`pvtr install --local` names the plugin `local/plugin-example`, which is why
the example config uses that name. `pvtr run` exits 1 here because controls
did not pass, and a control that needs review counts too. It exits 0 once the
`build-artifacts` bucket is fixed, `access-logs` reports `object-lock`, and
`access-logs` writes its own logs to a restricted bucket in the inventory.

## How it fits together

A run has two parts: the loader collects data once, then steps judge it.

| File | What it does |
| --- | --- |
| `main.go` | Registers the loader, the required vars and the suite. |
| `data/inventory.go` | The inventory format and `ReadInventory`. |
| `data/data_collection.go` | The loader. It builds the `Payload` every step receives. |
| `evaluation_plans/evaluation_plans.go` | Maps each requirement id to its steps. |
| `evaluation_plans/reusable_steps/` | The steps, and their tests. |

### The loader

`data.Loader` does all the I/O before any step runs. It reads three vars from
the service's `vars` in the config:

| Var | Required | Meaning |
| --- | --- | --- |
| `inventory` | yes | Path to the inventory JSON file. |
| `trusted-kms-keys` | yes | The KMS keys the organization trusts. |
| `min-soft-delete-days` | no | How long a deleted bucket must stay recoverable. Defaults to 7. |

`main.go` lists the first two in `RequiredVars`, so the SDK stops before the
loader runs when either is missing. When a var is set but wrong, the loader
returns an error and the run stops. It never hands steps a partial payload,
because a loader problem would otherwise show up as failed controls.

`trusted-kms-keys` is a YAML list. The SDK passes a YAML list to the plugin
as `[]any`, which `config.GetStringSlice` does not accept in SDK v1.34.1, so
the loader reads it with `GetVar` and checks each entry.

### The inventory

Every bucket setting a step reads is a field in `data.Bucket`. Settings a
service may not report are pointers. A missing setting is `nil`, which is
different from `false`:

```json
{ "name": "access-logs", "object-lock": true }
{ "name": "access-logs", "object-lock": false }
{ "name": "access-logs" }
```

The first passes the object lock check, the second fails it, and the third
needs review.

### The steps

A step takes the plugin's `data.Payload` and returns a result, a message and
a confidence level:

```go
func ObjectLockIsEnabled(p data.Payload) (gemara.Result, string, gemara.ConfidenceLevel)
```

Most requirements check every bucket, so `everyBucket` in
`reusable_steps/buckets.go` does the loop. A step only says what is wrong with
one bucket, and `everyBucket` turns that into the result:

* `Failed` with High confidence when any bucket was seen to break the rule.
  The message names the first such bucket.
* `NeedsReview` with Undetermined confidence when no bucket broke the rule but
  some setting was not reported.
* `Passed` with High confidence only when every bucket was seen to meet it.

So a step never passes on data it did not see.

### The evaluation plan

`Suite_CCC_ObjStor` maps every requirement id in the catalog to its steps,
with the requirement text above each entry. One step can serve several
requirements: the bucket policy covers its objects, so `ReadKeysAreTrusted`
serves both CN01.AR01 and CN01.AR02.

When an entry lists more than one step, they run in order and stop at the
first one that does not pass. CN05.AR03 checks versioning before it checks
how long previous versions are kept, because without versioning there are no
previous versions.

| Requirement | Steps |
| --- | --- |
| CN01.AR01, CN01.AR02 | `ReadKeysAreTrusted` |
| CN01.AR03, CN01.AR04 | `WriteKeysAreTrusted` |
| CN02.AR01, CN02.AR02 | `UniformAccessIsEnabled` |
| CN03.AR01 | `DeletedBucketsAreRecoverable` |
| CN03.AR02 | `RetentionPolicyIsLocked` |
| CN04.AR01 | `ObjectsGetDefaultRetention` |
| CN04.AR02 | `ObjectLockIsEnabled` |
| CN05.AR01, CN05.AR02 | `VersioningIsEnabled` |
| CN05.AR03, CN05.AR04 | `VersioningIsEnabled`, `PreviousVersionsAreKept` |
| CN06.AR01 | `AccessLogsGoToAnotherBucket` |
| CN06.AR02 | `LogBucketsAreRestricted` |
| CN07.AR01 | `ServiceSupportsMFADelete` |
| CN07.AR02 | `MFADeleteIsEnabled` |
| CN07.AR03 | `AuditLogRecordsDeletions` |

Which requirements run depends on the `applicability` in the config. The
example uses `tlp-amber`, which covers all 19. With `tlp-clear`, CN01.AR01,
CN01.AR02 and CN06.AR01 do not apply and report Not Applicable.

## Testing

```sh
go test ./...
```

Steps take a plain struct, so their tests are tables of payloads and expected
results, with no config or SDK setup. `buckets_test.go` builds a bucket that
meets every check and changes one field per case. `data_test.go` covers the
inventory format and every loader error.

## Adding a check

1. Add the setting to `data.Bucket`, as a pointer if the service may not
   report it.
2. Write a step that uses `everyBucket` and returns a problem, an unknown, or
   neither.
3. Add the step to the requirement's entry in `Suite_CCC_ObjStor`.
4. Add a table test with a passing, a failing and an unreported case.

## Release

`make build` sets the commit and build time. `./plugin-example version`
prints the version, and also the commit and build time when the config sets
`verbose: true`. Releases are built by
GoReleaser from `.goreleaser.yaml`.
