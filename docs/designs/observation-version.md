# Observation and version records

Design for #36 and #35, milestone v0.3. The owner authorized the formats and
spec-first implementation. Sections 16 and 17 of [SPEC.md](../../SPEC.md)
define the contract. The operations in this PR are candidates for release.
Version 4 of the constitution lists these formats. The owner retains the
approval of each release.

## Ownership and version key

The application admits facts, writes responses, acts, and owns its evidence,
privacy policy, storage and retention. Vazhi counts permitted observations
with no clock, state store, person identifier, model call or training service.
Identical observations count twice. The application owns delivery and any
required deduplication.

Every version key has `rule`, `graph` and `table` (D-4, D-6). A change in the
rule or in either file's bytes changes the key. The application can use the
key to find a pair for `compare` or `replay`.

## Export and observations

O-9 defines `export/1`. It keeps the version key, policy, ranked list,
suggestion, unavailable steps and, with caller permission, answer outcome.
It has no state, focus, person ID, time or receipt ID. `check-export` checks
the declared steps, actor, scores and suggestion. An export does not contain
the inputs needed for `replay`. Scores and a list can still disclose facts.
The caller decides if it may disclose the record.

O-1 to O-5 define the closed observation kinds `response`, `step`, `end`,
`question` and `refusal`. A response has possible steps, list, suggestion and
offered steps. A step records its position or `unlisted`, offer status,
admitted result and optional cost. An end records the outcome result and
immediate need results. A question records the answer outcome or none. A
refusal has an operation, reason and subject status, with a declared ID only
when disclosure is permitted. A missing result or position does not assert
an unsuccessful or unlisted action. The application can omit a record when
its evidence is absent or its policy does not permit it.

The admitted outcome is the producer seam. A caller with proven outcomes
uses the outcome that its own evidence policy admits. A synthetic fixture
can supply the same closed result codes until that producer is available.
Neither a suggestion nor a receipt constitutes proof of an action result.
No consumer must run a different project to calculate these counts.

## Full counts and restricted view

The `aggregate/1` output (O-6) has the version key and a sorted array of
positive count rows. A row has `key`, a closed tuple of strings, and `count`,
an exact nonnegative integer string greater than zero. An absent valid key
has zero events. Examples of keys are `["version","empty-lists"]`,
`["step","ask-address","cost-known"]` and
`["outcome","card-issued","all-needs-met"]`. The step totals equal the sums
of the four action cells. Cost sums are exact integer millionths. Absent
cost does not increment `cost-known`.

`add-aggregates` validates both full aggregates and their version keys before
addition (O-7). It rejects a view. The request and result byte limits apply.
`aggregate-view` takes the full aggregate, one breakdown, a release minimum
and the caller's distinct-person or device-profile count for each cell.
The output contains only the selected breakdown, version key and the event
counts or `small`. A cell is small if either count is below the minimum.

The application must prevent overlapping populations, complements, repeated
views or totals that reveal a suppressed cell. For example, if 100 persons
supply a count of 63 and a second release on an overlapping population of 99
supplies 62, the difference discloses a count of one. A view alone cannot
prevent this disclosure. The caller controls the release history, population
and distinct-count evidence (O-8). It also controls the retention and release
of new tables. No record or count activates a version.

## Version source

`version/1` requires the exact graph and table digests, rule, reason and
opaque evidence digests. It permits a base reference and the optional
metadata in W-1. `check-version` checks the pair, record and exact digest.
Unknown members are refused. A record can also name notes files with a role,
a scenario file and a change map from its base (W-6). `check-version` checks
each of these files that the call gives, and its result reports each one that
the call does not give (W-8).

The reference folder source in [versions.py](../../bridge/python/versions.py)
implements the three reads of W-5. The caller gives a selector mapping,
folder and checker. Each read verifies the requested record and object
bytes. A missing record, graph or table gives `version-file-missing` from the
source. Each other absent file is in `absent` (W-9), so a bundle for a device
can have only the files that the device reads. A
changed object gives `version-file-mismatch`. These are source errors.
The core has no file access. A base read resolves the checked earlier record.
Evidence bytes are opaque to the core and the source. The caller chooses
which version is accepted and retains old pairs for replay. A change of pair
after `rank` requires a new receipt before `suggest` (U-14).

## Independent evidence

[`aggregate-example.json`](fixtures/aggregate-example.json) has 13 synthetic
library-desk events. Its historical `expected_projection` is a fixture-only
summary with descriptive underscore names, separate from the O-6 wire
format. It contains two responses, one empty list, four address actions,
two successes, three known costs of 0.2, 0 and 0.1 (300000 millionths), two
ends, two questions, and one occurrence of each of three refusal tuples.
The fixture provides permitted evidence without an application producer.

[`version-base.json`](fixtures/version-base.json) names the library desk
pair. [`version-candidate.json`](fixtures/version-candidate.json) names the
same graph and [`table-candidate.json`](fixtures/table-candidate.json), whose
address-step success probability is 0.7 in place of 0.6. The candidate's base
digest references the exact base record bytes. The evidence digest references
the synthetic observation fixture, without claiming a measured success rate.

The conformance vectors in `conformance/vectors/16-version` and
`conformance/vectors/17-observation` check the actual operations and their
refusals through the core, command, Python and WASM forms. Their expected
record digests come from SHA-256 of the supplied exact bytes. The expected
counts are independent sums of the listed events and the exact costs as
fractions, before the implementation ran. The tests in
[`tests/test_observation_design_fixture.py`](../../tests/test_observation_design_fixture.py)
verify both the historical projection and the conformance vector digests and
counts without a core call. The source integration test in
[`bridge/python/test_versions.py`](../../bridge/python/test_versions.py) checks
the three reads, digest faults, and three turns through the actual bridge.
