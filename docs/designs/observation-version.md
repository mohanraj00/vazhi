# Proposed observation and version records

Design for #36 and #35, milestone v0.3. The owner decision on the Boundaries
section of the constitution is pending. This page gives a proposed contract
and examples for that decision. `SPEC.md` continues to define the released
operations and rule versions. The new operations below require a specification,
conformance vectors and implementation before they are available to callers.

## 1. Ownership and version key

The application owns the fact, the response, the action, the evidence and the
policy for records. It knows if an action occurred and if it met an outcome.
It can omit a record when its policy does not permit it. The core has no clock,
store, access decision, application action or training operation. A count is
a count of the records the caller supplied. It is not a count of users, and
there is no delivery or deduplication guarantee. Two identical records count
two times.

Each version key consists of `rule`, `graph` and `table`. These are the rule
version (D-4) and exact file digests (D-6). All three are required. The rule is
`1` or `2` for the current specification. A later rule needs its own counts.
Each digest has the form of D-9. A change of bytes changes the version key.
The application can use the key to select the pair for `compare` or `replay`.

## 2. Export record

Proposed marker `export/1`. The closed members are:

| Member | Form |
| --- | --- |
| `vazhi` | `export/1` |
| `rule`, `graph`, `table` | Version key |
| `policy` | `best` or `listed` (U-8) |
| `list` | Array in R-12 form |
| `suggested` | Array of zero or one step ID (D-3) |
| `unavailable` | Set of step IDs in byte order |
| `answer` | Optional declared answer outcome ID, with caller permission |

The application prepares an export from a completed receipt and can omit the
answer. There is no `state`, `met`, `ruled_out`, `focus`, person identifier, time,
receipt ID, evidence payload or free text. The list and scores can still give
information about the state. An export is a record of one decision. Treat it
as personal data until the application has a policy that permits its use.

`check-export` takes the two files and the export. It first checks the pair
(C-6), then the byte size, strict JSON and marker, then closed shape, rule and
digests, then declared IDs and list consistency. Each entry names a declared
step once and has its actual `meets` and `actor`. No entry is unavailable.
Scores do not increase. Equal rounded scores do not prove equal exact scores,
so there is no byte-order check for an equal rounded score. The final check is
U-10 with the supplied list. The check proves structural consistency only.
The caller has removed the facts that would let `replay` recalculate the list.
`replay` of this marker gets `unknown-format` (Y-2).

## 3. Observation records

A record has the marker `observation/1`, the three version-key members and
exactly one kind from this table. Each kind has the listed members only.
An ID follows N-4, and a code is from a closed set. Each ID must be declared
in the pair of the key, except a record with a withheld refusal subject has
no ID. No free text, time, person ID, device ID, receipt, state or proof bytes
are members of a record. There are no JSON numbers (F-3).

| `kind` | Required members | Optional members |
| --- | --- | --- |
| `response` | `possible`, `list`, `suggested`, `offered` | none |
| `step` | `step`, `position`, `offered`, `result` | `cost` |
| `end` | `outcome`, `result`, `needs` | none |
| `refusal` | `operation`, `reason`, `subject_status` | `subject` only for `declared` |
| `question` | `answer` | none |

- `response.possible` is the set of possible, available step IDs (R-3, U-7),
  including those of zero success or zero gain. `list` is an ordered array of
  unique step IDs and a subset of `possible`. `suggested` is an empty array or
  one list member. `offered` is the set of possible steps actually offered in
  the response. The application can offer a possible step outside the list. Each set is in byte order. A response event occurs after a
  response was given. Repeated ranks with no response make no response event.
- `step.position` is `unlisted` or a positive integer string starting at 1.
  `offered` is `yes` or `no`. A step is recorded after the application knows
  that the action occurred. `result` is `met` or `not-met`, after the
  application admitted or refused the fact. `cost` is optional nonnegative
  decimal in the form and range of N-2. Missing cost does not mean zero cost.
  The application records the position and offer status from the actual
  decision when it has permitted evidence. Unlisted is used only for a
  known unlisted action. When the evidence is absent the application omits
  the step event, rather than assert that the step was unlisted.
- `end.result` is `met` or `not-met`. `needs` is an array of objects with
  `outcome` and `result` (`met` or `not-met`), one for each distinct direct
  need ID in byte order, from the declared outcome's groups. This records
  facts after admission. For all-of and any-of groups a reader can determine
  if the group had its required facts. The result of the outcome is its own
  admitted result (S-4).
- `refusal.operation` is one of `check`, `act`, `rank`, `suggest`, `replay`,
  `compare`, `check-export`, `aggregate`, `add-aggregates`, `aggregate-view`,
  `check-version`. `reason` is a code from the applicable operation's closed
  reason list. `subject_status` is `declared`, `withheld` or `none`. A
  `declared` subject has the form of X-4, and its kind and ID must exist in
  the declared pair. An undeclared or disallowed ID has status `withheld` and
  no subject member. `none` records a refusal with no subject. The caller
  determines permission before the record is made.
- `question.answer` is an empty array or one declared answer outcome ID. A
  question with no declared answer has an empty array. The application
  supplies this evidence when it can disclose the answer selection.

The caller's admitted outcome is the producer seam. For a caller with proven
outcomes, `step` and `end` take the outcome that its own evidence policy permits
it to admit. The caller can supply a synthetic fixture with the same closed
result codes until a producer exists. The consumer need not run another
project to calculate an aggregate. No asserted result follows from a model
suggestion or a receipt alone. A result of `not-met` requires evidence, too.

## 4. Full aggregate

`aggregate` takes the checked graph and table and one batch `observations/1`.
The batch has the version key and `records`, an array of `observation/1`
records with the same key. An empty batch is valid and has counts of zero.
The result `aggregate/1` has the same key and the following fields. A count is
a string of nonnegative base-10 integer digits with no leading zeros (except
`0`). Internal calculation uses integers of arbitrary size. A cost sum is
the same integer form, in millionths. A count of known costs accompanies the
sum. Output order of ID entries and position entries is fixed.

| Group | Counts |
| --- | --- |
| Version | `responses`, `empty_lists` |
| Each declared step | `possible`, `listed`, `positions` (by numeric position), `suggested`, `offered`, `done`, `successful`, `cost_known`, `cost_millionths`, `actions` |
| Each declared outcome | `ended`, `met`, `all_needs_met`, `needs` (by direct need ID, count met) |
| Refusals | By operation, reason, subject status and, if declared, kind and ID |
| Questions | By answer ID, and one count for an empty answer |

Each step has four action cells (`listed`/`unlisted` crossed with `offered`/
`not-offered`). Each cell has `done`, `successful`, `cost_known` and
`cost_millionths`. The step totals are sums of these cells. A possible step
with no list entries has its `possible` count, and a declared step with no
events has zero counts. `all_needs_met` reports the count of ends for which
all direct need groups hold, including a vacuous result with no groups. The
individual need counts remain distinct from this count. An event adds one to
the applicable counts. `successful` never exceeds `done`.

`add-aggregates` accepts exactly two checked full aggregates of the same key,
and adds every corresponding count and cost sum. Missing sparse positions,
refusal tuples and question tuples have no events. Each declared step and
outcome remains present even if all its counts are zero. Independently of
record order, adding partitions of a batch gives the same full aggregate as
aggregating the whole batch. The operation rejects a result of `aggregate-view`.

The following check order applies to both operations. First check the pair.
Check input size (1,048,576 bytes), strict JSON and marker, shape and scalar
forms, supported rule, digest equality, then records in their input order.
For each record, check the key, shape for its kind, codes, IDs and internal
relationships. For a full aggregate, validate all keys, uniqueness/order of
cells, and consistency of totals with the four action cells. Refuse one
inconsistent input without a partial aggregate. Proposed new reason codes
are `invalid-observation`, `invalid-aggregate`, `aggregate-version-mismatch`,
`invalid-aggregate-view` and `invalid-export`. Reuse `file-too-large`,
`invalid-json`, `unknown-format`, `unknown-rule`, `graph-mismatch`,
`table-mismatch` for their corresponding checks. A future specification
will define the exact input names and the X-9 rows. No unknown member or
unknown reason is silently dropped.

## 5. Restricted view

A view request has one explicit `minimum_release` (positive integer string)
and one selected breakdown from a closed set. Proposed breakdowns are
`step-by-offer` (offered and not-offered actions for each step) and
`step-by-result` (met and not-met actions for each step). Each cell gives a
count or the code `small` when below the minimum. The view has marker
`aggregate-view/1`, the version key, breakdown and cell labels. No totals,
rates, cost sums or other breakdowns appear. A view is never an input to a
sum. The caller selects the population and confirms the release policy before
requesting a view.

Example. 10 actions have 9 offered and one not offered. A minimum of 3 gives
`9` and `small`. A second breakdown for the same population has 6 met and 4
not met. Giving both breakdowns would reveal the hidden count as 6 + 4 - 9.
The application permits at most one breakdown for a given population and
fixed period. It prevents overlap, including repeated views, complements and
publication of a total beside a part. The release minimum applies to persons
or device profiles when known. A count of events alone cannot establish it.
The application controls cohort size, data retention, access and release of a
proposed table, too. Neither the core nor a view gives a privacy guarantee.

## 6. Version record and source (#35)

Proposed marker `version/1`. Required members are `vazhi`, `rule`, `graph`,
`table`, `reason` and `evidence`. `base` is an optional digest of a previous
version record (absent for the first version). Optional `scenarios` is a digest
of a scenario file; optional `notes` is an array of `{role, digest}` entries
and optional `change_map` is a digest. `change_map` requires `base`. A later
specification for #31 and #34 owns their check behavior. A first delivery can
support the pair and base, and `scenarios` with the existing K/V clauses. It
refuses optional members whose check behavior it does not support.

`reason` is one of `research`, `observation`, `report`, `operation`,
`correction`. Each evidence entry has `kind` (`survey`, `observation`,
`comparison`, `report` or `test`) and `digest`. Evidence bytes are opaque to
Vazhi. The record can also have optional author, date and summary strings
as proposed in #35. The application decides if public or device records can
contain them. Such fields do not belong in observation or export records.

The version ID is the digest of the exact record bytes. A change of any byte
changes that ID. `check-version` checks size, strict JSON, marker, closed
shape, supported rule, then each declared digest in byte order by role, then
`check` of the pair, then the checks of the supported optional files. For a
missing declared file, refuse a full check with `version-file-missing`.
A digest mismatch gets `version-file-mismatch` with the file role. An
unknown rule gets `unknown-rule`. The runtime source reports absent optional
files separately for a bundle. An incomplete bundle cannot report a full
version check passed. A record cannot itself approve a release or change.

The source is outside the core. Its three reads have these inputs and results:

| Read | Input | Result |
| --- | --- | --- |
| Select | Opaque caller selector | Version record ID and exact record bytes, or closed missing-result code |
| Files | Version record digest | Record, graph and table bytes, present optional files, and missing roles |
| Base | Version record digest | Base digest and bytes, or `no-base` |

A folder source uses `records/<hex>.json` and `objects/<hex>`, where `<hex>`
is the 64 hex digits of the expected content digest. It resolves only valid
hex names, verifies the bytes of the requested record and each present object,
and returns a closed missing or digest error. It takes an explicit selector
map from the caller. The source has no network dependency, cache, clock or
application approval logic. A device bundle uses the same layout. A caller
can build a source adapter with approval and activation outside Vazhi. A
consumer can use any source that satisfies the three reads.

A runtime can select a new version without building its application. It keeps
its own old-version retention policy for receipts. If selection changes after
`rank` and before `suggest`, U-14 gives `graph-mismatch` or `table-mismatch`.
The caller obtains a new receipt from `rank`. To replay an older receipt, it
finds the retained pair with the receipt's graph digest and table digest, and
uses the rule of the receipt. It can compare the two pairs with an independent
scenario file (K-3). An export or an aggregate does not have the state for a
replay. The measurement harness of #69 uses a fixed synthetic scenario and
an independently calculated receipt to exercise this interface.

## 7. Acceptance cases for the specification

The proposed closed formats and checks above require vectors with positive
pairs. The initial delivery of observation and addition uses these cases:

- One valid event of each kind. A response with `possible` but an empty list,
  and a response with a listed step that was not offered.
- The four action cells, including an unlisted action, with met and not-met
  results, explicit zero cost and missing cost.
- An end with mixed need results and one with each group satisfied. An end
  with no needs, as a positive pair.
- A refusal with declared, withheld and absent subject. Unknown operation,
  reason and IDs are refused. A withheld subject cannot contain the ID.
- An answered question and one with no answer ID. Duplicate list members,
  a list member outside `possible` and an invalid suggestion are refused.
- Reject an added `state`, `user_id`, time or free-text member. Reject an
  unknown rule, a mixed version key and a structurally invalid count.
- Reverse the record order, add two partitions and compare every full count.
  Count duplicate records twice. Check exact cost sums beyond nine digits.
- Check a batch at the byte limit and a batch one byte above it. Verify the
  refusal code and a positive pair.
- Verify the view minimum and refusal when a view is an input to a sum.
  Use the subtraction example in section 5 as a caller-policy fixture.
- Check export list consistency, suggestion policy and refusal by `replay`.
  An independent rank/replay test still uses a receipt with the full inputs.
- Check a first version and a version with a base, changed object digest,
  unsupported rule, missing runtime file, missing optional file, and a
  runtime bundle with only the required files. Test each of the three source
  reads and a selection change during a turn.

The implementation and conformance vectors will use clause IDs after the
owner decision. This draft contains no change to the released rank rule, its
receipt formats, the application's runtime or project governance.

## 8. Named fixtures

[`aggregate-example.json`](fixtures/aggregate-example.json) has 13 synthetic
records for the library desk pair in `examples/library-desk/`. The expected
projection is from these counts: two responses, one empty list, four address
actions and two successes. There are three known costs of 0.2, 0 and 0.1,
thus a sum of 300000 millionths. The two ends of `card-issued` have one met
result and one end with all needs met. The two questions give one answer and
one empty answer. Each refusal occurs once. The four action cells each have
one action. Negative variants add `state` or `user_id`, or replace a record's
rule with a different known rule. This fixture has no producer dependency.
It is a hand-calculated expected projection for later conformance work.

[`version-base.json`](fixtures/version-base.json) names the library desk
pair. [`version-candidate.json`](fixtures/version-candidate.json) names the
same graph and [`table-candidate.json`](fixtures/table-candidate.json), with
an address-step success probability of 0.7 in place of 0.6. The candidate's
base digest is the exact base record digest. Its evidence digest names the
synthetic observation fixture. The change is a fixture, with no claim of a
measured probability. A caller can select the two version IDs before and
after the change. A byte appended to either table must cause a digest fault.
A receipt of the old version still needs its old pair for replay. These
fixtures do not demonstrate a released producer, version source or aggregate
operation.

`tests/test_observation_design_fixture.py` contains the independent fixture
checks for these counts, the changed record order, partition addition,
duplicate records, negative members, large cost sum, and exact version
keys. These are checks of the proposed fixture. The implementation tests of
`aggregate`, `check-export` and the version source still belong to their
future specification.

## Implementation scope

Specification sections 16 and 17 now define the core operations. The first
`version/1` record supports the exact pair, base reference and evidence digests.
The reference folder source verifies the selected pair and resolves the base on
request. Notes, scenarios and change-map file checks remain future work with
their version format dependencies.

The full aggregate uses sparse count rows with closed key tuples (O-6). A
valid absent key denotes zero events. The counts for all declared steps and
outcomes are available through those keys. The view takes distinct-person or
profile counts per step and cell from its caller (O-8). It suppresses a cell
if either the distinct count or the event count is below the release minimum.
The caller controls the population, disjoint release and retention policies.
