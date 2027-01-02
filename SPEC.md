# Vazhi specification

Status: draft. The [constitution](CONSTITUTION.md) has authority over this specification. This specification has authority over each implementation.

This document defines the rule versions `1` and `2` (D-4). It has the clauses for the outcome graph, the probability table, the state, the ranking rule, the turn, the decision receipt, the replay, the scenario file, the comparison of two versions, the version record, the observation records, the notes file and the change map.

## 1. Conventions

The keywords MUST, MUST NOT, SHOULD, SHOULD NOT and MAY have the meaning that RFC 2119 gives.

Each clause has an ID: a prefix, a hyphen and a number, for example `G-3`. A clause ID never changes its meaning. If a clause goes out of this specification, no other clause gets its ID.

| Prefix | Topic |
|---|---|
| `N` | Numbers and IDs |
| `F` | File rules |
| `G` | Outcome graph |
| `T` | Probability table |
| `C` | Operations, checks and limits |
| `S` | State |
| `P` | Probability of an outcome |
| `R` | Ranking |
| `U` | Turn |
| `D` | Decision receipt and digest |
| `Y` | Replay |
| `K` | Scenario file |
| `V` | Comparison of two versions |
| `X` | Results and reason codes |
| `W` | Version records |
| `O` | Observation records and aggregates |
| `E` | Explanation of a list |
| `L` | Notes file |
| `M` | Change map |

A paragraph that starts with "Example" or "Note" is not normative. The domain of each example is a library desk. Each expected value in an example comes from a calculation by hand with exact fractions.

In this specification, "vazhi" is an implementation of the core. "The owner" is the owner of the application. The owner writes the outcome graph and the probability table.

## 2. Results and reason codes

**X-1.** Each result of an operation MUST be one JSON object. Its member `status` MUST be `ok` or `refused`. The status set is closed.

**X-2.** A result of `check`, `act`, `rank`, `explain`, `suggest` or `replay` with the status `ok` MUST have the member `warnings`, an array. V-11 gives the members of an `ok` result of `compare`. The result of `check-version` has the members of W-4. O-6, O-8 and O-9 give the results of the observation operations. L-8 gives the result of `check-notes`. M-6 and M-8 give the results of `migrate`. Each entry MUST be an object with exactly two members: `code`, a warning code of X-10, and `outcome`, an outcome ID. An entry with the code `shared-need-above` MUST also have the member `below`, an outcome ID (C-16), and no other member. The entries MUST be in the byte order (N-6) of their codes. Entries with the same code MUST be in the byte order of their outcome IDs.

**X-3.** A result with the status `refused` is a refusal. A refusal MUST have exactly one reason code of X-9, in the member `reason`. A refusal MUST have the member `input`, which names the input that has the fault: `graph`, `table`, `request` or `receipt`. For `compare`, the input is `graph_a`, `table_a`, `graph_b`, `table_b` or `scenarios` (V-2). For `check-notes`, the input can also be `notes` (L-6). For `migrate`, the input is `graph_a`, `graph_b`, `map` or `request` (M-4). For `check-version`, the input can also be `notes_files`, `scenarios`, `base`, `base_graph` or `map` (W-7). A refusal of `check-version` with the input `notes_files` MUST also have the member `role`, if the role is a full match of the ID grammar (N-4). No other refusal has this member.

**X-4.** A refusal MUST have the member `subject` if X-9 marks its reason code with "subject". A refusal with a different reason code MUST NOT have this member. The subject MUST be an object with exactly two members: `kind`, which is `outcome`, `step`, `scenario` or `label`, and `id`.

**X-5.** The ID in a subject MUST be a full match of the ID grammar (N-4). Vazhi MUST NOT copy text that failed the ID grammar into a result. An ID that passed the grammar can be a subject, also when no file declares it.

**X-6.** A result MAY have the member `detail`, a string for a person. This text is not normative. A comparison of two results MUST ignore it.

**X-7.** A result MUST NOT have a member that this specification does not define for it.

**X-8.** An internal fault of an implementation is not a refusal. An implementation MUST NOT give a reason code of this specification to an internal fault.

**X-9.** A refusal MUST use a reason code of this table. The check order of each operation selects the code when the inputs have two or more faults (C-6).

| Reason code | A refusal has this code when | Subject | Clauses |
|---|---|---|---|
| `file-too-large` | A file, a request, a receipt or a full aggregate result has more than 1,048,576 bytes. | | C-9, C-10, C-13, Y-2, K-4, L-6, M-4 |
| `invalid-json` | A file, a request or a receipt is not strict JSON. The code also applies to a nesting depth larger than 8, and to an object with one member name two times. A surrogate escape that is not in a pair is not strict JSON. | | F-1, F-2, F-4, C-9, C-13, Y-2, K-4, L-6, M-4 |
| `unknown-format` | The top value of a file or of a receipt is not an object, or its member `vazhi` is not the marker of that input. | | F-5, C-9, Y-2, K-1, K-4, L-1, L-6, M-1, M-4 |
| `invalid-shape` | A file has an unknown member, a missing member, a value of a wrong type, or a group that is not valid. | | F-3, G-1, G-2, G-4, G-6, T-1, T-2, T-3, C-9, K-2, K-3, K-4, L-1, L-2, L-3, L-4, L-6, M-1, M-2, M-3, M-4 |
| `invalid-id` | A string in the position of an ID is not a full match of the ID grammar. | | N-4, C-9, S-3, U-3, U-6, U-7, U-10, U-15, Y-2, K-4, L-4, L-6, L-7, M-4, M-5 |
| `invalid-number` | A string in the position of a decimal is not a valid decimal, or its value is not in its range. | | N-2, N-3, C-9, L-2, L-6 |
| `duplicate-id` | Two outcomes or two steps of one file have the same ID. The code also applies when one group or one `requires` array has an ID two times. It applies in the same way to a set of a state, an `unavailable` array and a `focus` array. It also applies when two scenarios of a scenario file have the same ID, when a notes file names one value, one unknown worth or one labelled ID two times, when a `check-notes` request has a label name two times, and when a change map has an ID two times in the `from` arrays of one kind of ID or in one `to` array. | subject | G-1, G-4, G-6, T-1, C-9, S-3, U-7, U-15, Y-2, K-4, L-6, L-7, M-4 |
| `too-many-items` | A file has more than 1024 outcomes or more than 1024 steps, or the graph has more than 4096 need entries. The code also applies to a scenario file with more than 100 scenarios, and to a `check-notes` request with more than 32 label names. | | C-9, C-10, K-4, L-7 |
| `work-limit-exceeded` | The work of a `compare` call is larger than 10,000,000. | | V-2, V-13 |
| `unknown-outcome` | A group, a `meets` member, a `requires` array, a state, an `answer` member, a `focus` array, a notes file or a change map has an outcome ID that the graph does not declare. | subject: the unknown ID | G-5, G-6, C-9, S-3, U-6, U-15, Y-2, L-6, M-4, M-5 |
| `cycle` | An outcome is a need of itself, directly or through other outcomes. | subject | G-5, C-9 |
| `unfolded-size-exceeded` | The unfolded size of an outcome is larger than 1000. | subject | G-11, C-9, C-10 |
| `question-worth-no-path` | A derived outcome has a question worth and no path to a direct outcome. | subject | G-12, C-9 |
| `focus-worth-no-path` | A derived outcome has a focus worth and no path to a direct outcome. | subject | G-14, C-9 |
| `unknown-table-id` | The table has an ID that the graph does not declare. | subject | T-4, C-9 |
| `missing-probability` | The graph declares an outcome or a step that has no entry in the table. | subject | T-4, T-5, C-9 |
| `invalid-request` | A request is not an object, or it has an unknown member, a missing member or a value of a wrong type. | | C-13, S-3, L-7, M-5 |
| `state-conflict` | One outcome ID is in `met` and in `ruled_out` of a state. The code also applies to the result state of `migrate`. | subject | S-3, Y-2, M-5 |
| `unknown-step` | An `act` request, an `unavailable` array, a suggestion, a notes file, a change map or a `migrate` request has a step ID that the graph does not declare. | subject: the unknown ID | U-3, U-7, U-10, Y-2, L-6, M-4, M-5 |
| `step-not-possible` | The step of an `act` request is not possible in the state. | subject | U-3 |
| `not-an-answer-outcome` | The `answer` member of a request, of a receipt or of a scenario names an outcome with no question worth. | subject | U-6, Y-2, V-8 |
| `not-a-focus-outcome` | The `focus` member of a request, of a receipt or of a scenario names an outcome with no focus worth. | subject | U-15, Y-2, V-8 |
| `unknown-policy` | The `policy` member of a request, of a receipt or of a scenario is a string other than `best` and `listed`. | | U-8, Y-2, V-8 |
| `invalid-receipt` | A receipt has an unknown member, a missing member, a value of a wrong type, or a digest or a score in a wrong form. | | D-2, D-3, D-9, Y-2 |
| `unknown-rule` | The `rule` member of a receipt is not the rule version of its marker. | | D-4, D-10, Y-2 |
| `graph-mismatch` | The `graph` member of a receipt is not equal to the digest of the graph bytes. The code also applies to the two digests of a change map. | | D-6, Y-2, M-4 |
| `table-mismatch` | The `table` member of a receipt is not equal to the digest of the table bytes. | | D-6, Y-2 |
| `list-mismatch` | The list that vazhi calculates from the inputs of a receipt is not equal to the `list` of the receipt. | | Y-2, Y-4 |
| `receipt-complete` | The receipt of a `suggest` request has the member `suggested`. | | U-12 |
| `not-in-list` | A suggestion names a step that is not in the list. | subject | U-10, U-12, Y-2 |
| `invalid-observation` | An observation batch or record has a fault of O-1 to O-5. | | O-1, O-2, O-3, O-4, O-5 |
| `aggregate-version-mismatch` | A batch record or aggregate has a different version key. | | O-1, O-7 |
| `invalid-aggregate` | A full aggregate has an invalid member, count or key. | | O-6, O-7 |
| `invalid-aggregate-view` | A view request has an invalid breakdown, minimum or distinct count. | | O-8 |
| `invalid-export` | An export has a fault of O-9. | | O-9 |
| `invalid-version` | A version record does not have the form of W-1 or W-2. | | W-1, W-2, W-3 |
| `unnamed-file` | A call of `check-version` has a file that the record does not name. | | W-8 |
| `missing-file` | A call of `check-version` has a file, but not a second file that the check of the first one needs. | | W-8 |
| `file-mismatch` | The digest of a file of a `check-version` call is not the digest that a version record gives. | | W-8 |
| `not-best` | The policy is `best`, and a suggestion names a step of the list that is not its first entry. | subject | U-10, U-12, Y-2 |
| `step-expected` | A suggestion has no step ID, and the list is not empty. | | U-10, U-12, Y-2 |
| `invalid-date` | A date of a notes file or of a `check-notes` request is not a valid date. | | L-5, L-6, L-7 |
| `absent-value` | A value note names a worth, a question worth or a focus worth that the outcome does not have. | subject | L-2, L-6 |
| `worth-present` | A notes file marks the worth of an outcome as unknown, and the outcome has a worth. | subject | L-3, L-6 |
| `outside-range` | A value of the graph file or of the table file is not in the range of its note. | subject | L-2, L-6 |
| `still-declared` | A change map renames, divides, joins or removes an ID that graph B still declares. | subject | M-4 |
| `missing-entry` | Graph B does not declare an outcome or a step of graph A, and the change map has no entry for it. | subject | M-4 |
| `removed-step` | The change map removes the step of a `migrate` request. | subject | M-5 |

**X-10.** A warning MUST use a warning code of this table.

| Warning code | An `ok` result has this warning for | Clause |
|---|---|---|
| `no-direct-path` | A derived outcome with no question worth and no path to a direct outcome. | C-12 |
| `no-start` | An outcome that a step meets, when none of its steps can start from a state with no met outcome. Only the operations `check` and `check-notes` give this warning. | C-12, C-14 |
| `required-not-need` | An outcome that a step requires and that is not a need of the outcome of that step, directly or through other outcomes. Only the operations `check` and `check-notes` give this warning. | C-12, C-15 |
| `shared-need` | An outcome with two need entries that have one outcome or more in common. | G-13, C-12 |
| `shared-need-above` | An outcome with no warning `shared-need` that has an outcome with this warning below it. Only the operations `check` and `check-notes` give this warning. | C-12, C-16 |
| `zero-base` | An outcome with a base probability of 0 that a step meets. | C-12 |

Example: two results.

```json
{"status": "ok", "warnings": [{"code": "no-direct-path", "outcome": "newsletter-joined"}]}
```

```json
{"status": "refused", "reason": "cycle", "input": "graph", "subject": {"kind": "outcome", "id": "card-issued"}}
```

## 3. Numbers and IDs

**N-1.** The value of a JSON string is its sequence of bytes in UTF-8 after the JSON unescape. Vazhi MUST compare a member name, an ID and each other string by its value, byte for byte. Each grammar of this specification applies to the full value.

**N-2.** A decimal MUST be a string whose value is a full match of `-?(0|[1-9][0-9]*)(\.[0-9]{1,6})?`. The part before the decimal point MUST have 9 digits maximum. A decimal with a minus sign and a value of zero is not valid.

**N-3.** Each worth, question worth, focus worth, cost and probability MUST be a decimal in its range:

| Decimal | Range |
|---|---|
| Worth | Negative, zero or positive |
| Question worth | Larger than 0 |
| Focus worth | Larger than 0 |
| Cost | 0 or larger |
| Base probability, success probability | From 0 to 1, with the two limits |

Example: `10`, `0.1`, `-3` and `0.000001` are valid decimals. `01`, `.5`, `1.`, `+1`, `1e3`, `-0`, `-0.00`, `0.1234567` and `1234567890` are not valid.

**N-4.** An ID MUST be a string whose value is a full match of `[a-z0-9]+(-[a-z0-9]+)*`. An ID MUST have 64 bytes maximum.

**N-5.** Outcome IDs and step IDs are two separate name spaces. An outcome and a step MAY have the same ID.

**N-6.** Byte order is the only order of IDs and of codes. To compare two values, vazhi MUST compare their bytes as unsigned numbers, from the first byte. The first byte that is different gives the order. If one value is the start of the other value, the shorter value comes first.

Example: `card-issued` and `a1` are valid IDs. `Card`, `card--issued`, `-card`, `card_issued` and the empty string are not valid. In byte order, `ask-address` comes before `ask-identity`, and `ask` comes before `ask-address`.

## 4. File rules

**F-1.** Each file MUST be JSON as RFC 8259 defines it, with these limits. The file MUST have exactly one JSON value. Only the 4 white space bytes of the RFC are permitted around a token. The bytes MUST be strict UTF-8. The file MUST NOT start with a byte order mark. A high surrogate is a `\u` escape from `D800` to `DBFF`, and a low surrogate is a `\u` escape from `DC00` to `DFFF`. A high surrogate is valid only with a low surrogate immediately after it. The pair gives one code point, as section 7 of RFC 8259 says. Each other surrogate MUST fail the JSON check: a high surrogate with no low surrogate immediately after it, and a low surrogate with no high surrogate immediately before it.

**F-2.** An object MUST NOT have two members with the same name. N-1 gives the comparison of two names.

**F-3.** Each value in a file MUST be a string, an array or an object. A JSON number, `true`, `false` and `null` are not permitted. Such a value fails the shape check of the file. If it is the top value, it fails the marker check, because that check comes first.

**F-4.** The nesting depth counts each array and each object. A top value that is an array or an object has the depth 1. An array or an object directly in a value of the depth n has the depth n + 1. A string adds no depth. A file MUST have a nesting depth of 8 maximum.

**F-5.** The top value of a file MUST be an object. Its member `vazhi` is the marker of the input. The marker MUST be the string `graph/1` or the string `graph/2` in a graph file, and the string `table/1` in a table file. The format `graph/2` is the format `graph/1` with one more member, `focus_worth` (G-2). Each other clause applies to the two formats in the same way.

**F-6.** The order of the entries in an array of a file has no meaning for the checks and the calculation. Two files that are different only in this order MUST give the same reason code and the same subject for a fault. They MUST also give the same warnings, probabilities, scores and list. This rule does not apply to a digest. The order changes the bytes of a file, and thus its digest (D-6) and the digests in a receipt. A replay of a receipt against the file in a different order is refused with `graph-mismatch` or `table-mismatch` (Y-2).

Note: a JSON number goes through a binary float in many parsers, and a `null` or a boolean has a different effect in each language. Thus each number is a string, and F-3 permits no other scalar type.

Note: a surrogate that is not in a pair is not a Unicode scalar value. The JSON readers of different languages give different strings for it. A pair is correct JSON, and a strict reader accepts it.

Example: three strings as the `id` of an outcome. `"\ud83d\ude00"` is valid JSON, and the pair gives the code point U+1F600. The ID grammar check then refuses the file with `invalid-id`. `"\ud83d"` is refused with `invalid-json`, and `"\ude00\ud83d"` is refused with `invalid-json`.

Example: a graph file with the bytes `null` is refused with `unknown-format`, not with `invalid-shape`. A valid graph file has the nesting depth 6: the top object, the `outcomes` array, an outcome, its `needs` array, a group and the array of the group.

## 5. Outcome graph

**G-1.** A graph file MUST have exactly these members in its top object: `vazhi`, `outcomes` and `steps`. `outcomes` MUST be an array of outcome objects, and `steps` MUST be an array of step objects. Each array MAY be empty. Two outcomes MUST NOT have the same ID, and two steps MUST NOT have the same ID.

**G-2.** An outcome object MUST have the member `id`, an ID. It MAY have the members `worth` and `question_worth`, which are decimals, and `needs`. In a file with the marker `graph/2`, it MAY also have the member `focus_worth`, a decimal. It MUST NOT have another member. Thus the member `focus_worth` in a file with the marker `graph/1` is an unknown member.

**G-3.** An outcome with the member `worth` is a direct outcome, also when the worth is `0`. An outcome with no member `worth` is a derived outcome. Vazhi MUST NOT give a worth to a derived outcome. A derived outcome gets its effect only from the direct outcomes that need it.

**G-4.** The member `needs` MUST be an array of groups. The array MAY be empty. A group MUST be an object with exactly one member, `all_of` or `any_of`. The value of that member MUST be an array of 1 or more outcome IDs. Each ID in that array is a need entry. An ID MUST occur one time maximum in a group. An ID MAY be in two or more groups of one outcome. An outcome with no member `needs` or with an empty `needs` array has no group.

**G-5.** Outcome A is a need of outcome B when a group of B has the ID of A. This is the only relation between outcomes. In an all-of group, each need is necessary. In an any-of group, one need is sufficient. The graph MUST declare each ID in a group. An outcome MUST NOT be a need of itself, directly or through other outcomes.

**G-6.** A step object MUST have the members `id`, an ID, `meets`, an outcome ID, and `cost`, a decimal. It MAY have the members `requires` and `actor`. It MUST NOT have another member. `requires` MUST be an array of outcome IDs, and an ID MUST occur one time maximum in it. The array MAY be empty. A step with no member `requires` or with an empty `requires` array has no required outcome. `actor` MUST be a string that is a full match of the ID grammar. The graph MUST declare the ID in `meets` and each ID in `requires`.

**G-7.** A step MUST meet exactly one outcome, which the member `meets` names. Two or more steps MAY meet the same outcome. An outcome MAY have no step.

**G-8.** The member `actor` names who does the step. It MUST NOT change a check, a probability, a score or an order.

**G-9.** A need is a soft relation: it changes a probability only. Vazhi MUST NOT stop a step because a need of its outcome is not met. The member `requires` is the hard gate of a step. To make a step wait until a need of its outcome is met, the owner MUST declare that need in `requires` of the step.

**G-10.** Outcome A has a path to a direct outcome when A is a need of an outcome B, and one of these is true: B is a direct outcome, or B has such a path. Vazhi MUST use this definition for G-12, for G-14 and for the warning `no-direct-path`.

**G-11.** The unfolded size of an outcome is 1 plus the sum of the unfolded sizes of the outcomes of its need entries. The sum has one term for each need entry in each group, so a need in two groups counts two times. The unfolded size of each outcome MUST be 1000 maximum.

**G-12.** A derived outcome with the member `question_worth` MUST have a path to a direct outcome.

**G-13.** The outcomes of a need entry are the need and each outcome in the unfolded need tree of the need. These are the need and each outcome that is a need of it, directly or through other outcomes. Vazhi MUST use this definition for the warning `shared-need`. The definition reads only the graph, not a state.

**G-14.** An outcome with the member `focus_worth` is a focus outcome. A direct outcome and a derived outcome can be a focus outcome. A derived outcome with the member `focus_worth` MUST have a path to a direct outcome. An outcome MAY have the two members `question_worth` and `focus_worth`.

Note: an outcome can have a value only while it is the goal of a user. The owner declares such an outcome as a direct outcome with the worth `0` and a focus worth (G-3).

Example: fixture A, a graph file.

```json
{
  "vazhi": "graph/1",
  "outcomes": [
    {"id": "card-issued", "worth": "10",
     "needs": [{"all_of": ["identity-shown", "address-shown"]}]},
    {"id": "identity-shown"},
    {"id": "address-shown"}
  ],
  "steps": [
    {"id": "ask-identity", "meets": "identity-shown", "cost": "0.1"},
    {"id": "ask-address", "meets": "address-shown", "cost": "0.2", "actor": "member"}
  ]
}
```

`card-issued` is a direct outcome with the worth 10. `identity-shown` and `address-shown` are derived outcomes, and each one has a path to `card-issued`. The unfolded size of `identity-shown` is 1, and that of `address-shown` is 1. The unfolded size of `card-issued` is 1 + 1 + 1 = 3.

Example: a soft need and the hard `requires`. This step is not a part of fixture A.

```json
{"id": "issue-card", "meets": "card-issued", "cost": "0.5",
 "requires": ["identity-shown", "address-shown"], "actor": "librarian"}
```

The group of `card-issued` is a soft relation. Without the member `requires`, the librarian can do `issue-card` before the member shows an identity and an address. With the member `requires`, the step waits until `identity-shown` and `address-shown` are met.

Note: the limit of G-11 has this reason. The exact probability of an outcome is a product over its unfolded need tree. With shared needs, that tree can grow exponentially with the depth, and so can the digits of the exact value. Example: a graph has 40 layers of two outcomes. Each outcome of a layer needs the two outcomes of the next layer. The unfolded size of an outcome of the last layer is 1. Each layer above it gives 1 + 2 × the size below it. Thus an outcome of the first layer has the unfolded size 2^40 - 1, from 80 outcomes.

## 6. Probability table

**T-1.** A table file MUST have exactly these members in its top object: `vazhi`, `outcomes` and `steps`. `outcomes` MUST be an array of outcome entries, and `steps` MUST be an array of step entries. Each array MAY be empty. Two outcome entries MUST NOT have the same ID, and two step entries MUST NOT have the same ID.

**T-2.** An outcome entry MUST be an object with exactly two members: `id`, an outcome ID, and `probability`, a decimal. `probability` is the base probability of the outcome.

**T-3.** A step entry MUST be an object with exactly two members: `id`, a step ID, and `success`, a decimal. `success` is the success probability of the step.

**T-4.** The table does not name a graph version. Vazhi MUST check the two files as a pair. The table MUST have exactly one entry for each outcome and for each step of the graph. The table MUST NOT have an ID that the graph does not declare.

**T-5.** Vazhi MUST NOT use a default in place of a probability that the table does not give.

**T-6.** The owner MUST set the base probability of an outcome with this meaning. For an outcome with needs, it is the estimate that the outcome becomes met in the end, when each of its needs is met. For an outcome with no need, it is the estimate that the outcome becomes met in the end. It is not the probability that the outcome becomes met with no step.

**T-7.** The owner MUST set the success probability of a step with this meaning: the estimate that the step meets its outcome when the actor does it now.

**T-8.** Vazhi MUST NOT compare the base probability of an outcome with the success probability of its steps. The owner keeps the two values consistent.

Example: the table file for fixture A.

```json
{
  "vazhi": "table/1",
  "outcomes": [
    {"id": "card-issued", "probability": "0.9"},
    {"id": "identity-shown", "probability": "0.8"},
    {"id": "address-shown", "probability": "0.5"}
  ],
  "steps": [
    {"id": "ask-identity", "success": "0.9"},
    {"id": "ask-address", "success": "0.6"}
  ]
}
```

Note: the two files use arrays of objects with an `id`. Thus each object has a closed set of member names, and a second entry for one ID is always `duplicate-id`.

## 7. Operations, checks and limits

**C-1.** The core is a library with the operations of the table below. Each operation MUST be a pure function of its inputs. An operation MUST NOT read a clock, a random source, the environment or a file. It gets bytes and returns one result.

| Operation | Inputs | Result |
|---|---|---|
| `check` | The graph bytes and the table bytes | `ok` with warnings, or a refusal |
| `act` | The graph bytes, the table bytes and a request with the state and a step ID | `ok`, or a refusal |
| `rank` | The graph bytes, the table bytes and a request with the state | `ok` with the ranked list, the state summary and a pending receipt, or a refusal |
| `explain` | The inputs of `rank` (E-1) | `ok` with the result of `rank`, the status of each step and the status of each outcome, or a refusal |
| `suggest` | The graph bytes, the table bytes and a request with a pending receipt and the suggestion | `ok` with the completed receipt, or a refusal |
| `replay` | The graph bytes, the table bytes and a receipt, pending or completed | `ok`, or a refusal |
| `aggregate` | The pair and a batch of observations as a request (O-1) | `ok` with full counts, or a refusal |
| `add-aggregates` | The pair and two full aggregates as a request (O-7) | `ok` with full counts, or a refusal |
| `aggregate-view` | The pair and a full aggregate with release counts as a request (O-8) | `ok` with a restricted view, or a refusal |
| `check-export` | The pair and an export record as a request (O-9) | `ok` with warnings, or a refusal |
| `check-version` | The graph bytes, the table bytes, the version record bytes as a request and optionally the other files of the version (W-3, W-7) | `ok`, or a refusal |
| `check-notes` | The graph bytes, the table bytes, the bytes of a notes file and optionally a request (L-6, L-7) | `ok` with a report, or a refusal |
| `migrate` | The bytes of two graph files, the bytes of a change map and a request (M-4, M-5) | `ok` with a state, the candidates and the removed facts, or `ok` with a step ID, or a refusal |
| `compare` | The graph bytes and the table bytes of two versions, and optionally the bytes of a scenario file (V-1) | `ok` with the changes, or a refusal |

**C-2.** An operation MUST take the exact bytes of the graph file and of the table file, not a parsed object. The version of a file is the digest of its bytes (D-6). Each operation MUST do the file checks of C-6 before its other checks. `migrate` takes two graph files and no table file (M-4).

**C-3.** Vazhi MUST keep no data between two calls of an operation. The application keeps the state and each receipt.

**C-4.** The JSON forms of this specification are the contract of the core. An API of the core in a programming language MUST have the same operations and the same fields. A conformance vector is an operation, its inputs and the expected result in the JSON form.

**C-5.** The operation `check` MUST do the file checks of C-6. If a check fails, the result is a refusal. If each check passes, the result MUST be `ok` with the warnings of C-12.

**C-6.** Vazhi MUST do the checks in one total order. First it does the checks 1 to 13 of C-9 on the graph file. Then it does the checks 1 to 8, 14 and 15 of C-9 on the table file. Then it does the checks of the request or of the receipt of the operation (C-13, Y-2). The first check that fails gives the one reason code of the refusal. For `compare`, V-2 gives the order of the checks of its inputs. For `check-notes`, L-6 and L-7 give the order. For `check-version`, W-3 and W-8 give the order. For `migrate`, M-4 and M-5 give the order.

**C-7.** Vazhi MUST do each check on the full input before it starts the next check. Thus a parser that reads a stream and a parser that makes a tree give the same result.

**C-8.** One check can fail for two or more IDs. Then the subject MUST be the smallest ID in byte order that fails the check. This rule applies over each place that the check reads. For a check that reads outcome IDs and step IDs, an outcome comes before a step: if an outcome ID fails, the subject is the smallest such outcome ID.

**C-9.** The file checks MUST have this order and these reason codes.

| Order | Check | File | Reason code |
|---|---|---|---|
| 1 | The file has 1,048,576 bytes (1 MiB) maximum. | Graph, table | `file-too-large` |
| 2 | The file is strict JSON (F-1), no object has one member name two times (F-2), and the nesting depth is 8 maximum (F-4). | Graph, table | `invalid-json` |
| 3 | The top value is an object, and its member `vazhi` is the marker of this input (F-5). A top value of a different type, a missing marker, a marker that is not a string and a different marker value fail this check. | Graph, table | `unknown-format` |
| 4 | The shape is correct (G-1, G-2, G-4, G-6, T-1, T-2, T-3). These faults fail this check: an unknown member, a missing member and a value of a wrong type. A group with 0 members, a group with 2 or more members and a group with an empty array also fail it. An empty `needs` array and an empty `requires` array do not fail it. | Graph, table | `invalid-shape` |
| 5 | Each string in the position of an ID is a full match of the ID grammar (N-4). The positions are `id`, each need entry, `meets`, each entry of `requires`, and `actor`. | Graph, table | `invalid-id` |
| 6 | Each string in the position of a decimal is a valid decimal in its range (N-2, N-3). The positions are `worth`, `question_worth`, `focus_worth`, `cost`, `probability` and `success`. | Graph, table | `invalid-number` |
| 7 | No two outcomes and no two steps of the file have the same ID. No group and no `requires` array has an ID two times. | Graph, table | `duplicate-id` |
| 8 | The file has 1024 outcomes maximum and 1024 steps maximum. The graph has 4096 need entries maximum (C-10). This check does not read the unfolded size. | Graph, table | `too-many-items` |
| 9 | The graph declares each outcome ID in a group, in `meets` and in `requires`. | Graph | `unknown-outcome` |
| 10 | The need relation has no cycle (G-5). | Graph | `cycle` |
| 11 | The unfolded size of each outcome is 1000 maximum (G-11). | Graph | `unfolded-size-exceeded` |
| 12 | Each derived outcome with a question worth has a path to a direct outcome (G-12). | Graph | `question-worth-no-path` |
| 13 | Each derived outcome with a focus worth has a path to a direct outcome (G-14). | Graph | `focus-worth-no-path` |
| 14 | The graph declares each ID of the table (T-4). | Table | `unknown-table-id` |
| 15 | The table has an entry for each outcome and each step of the graph (T-4). | Table | `missing-probability` |

The subject of each check with a subject (X-9) is as follows:

- Check 7: the ID that occurs two times. Its kind is `step` for two steps with one ID. In each other case, its kind is `outcome`.
- Check 9: the unknown ID, with the kind `outcome`.
- Check 10: the smallest outcome ID that is a need of itself, directly or through other outcomes.
- Check 11: the outcome with an unfolded size larger than 1000.
- Check 12: the derived outcome with the question worth.
- Check 13: the derived outcome with the focus worth.
- Check 14: the ID that the graph does not declare, with the kind of its table array.
- Check 15: the ID that has no table entry, with its kind in the graph.

**C-10.** A file MUST be in these limits:

| Limit | Maximum |
|---|---|
| Size of a file | 1,048,576 bytes |
| Nesting depth | 8 |
| Outcomes in a file | 1024 |
| Steps in a file | 1024 |
| Need entries in a graph, as the sum over each group of each outcome | 4096 |
| Unfolded size of an outcome | 1000 |

**C-11.** The count of an unfolded size MUST stop at 1001. Thus the count cannot overflow.

**C-12.** An `ok` result MUST have one warning for each outcome that agrees with a row of this table, and no other warning. The rows `no-start`, `required-not-need` and `shared-need-above` apply only to the operations `check` and `check-notes` (C-14, C-15, C-16, L-8).

| Warning code | Outcome |
|---|---|
| `no-direct-path` | A derived outcome with no question worth and no path to a direct outcome (G-10). |
| `no-start` | An outcome that one or more steps meet and that is not in the reachable set of the graph (C-14). |
| `required-not-need` | An outcome in the `requires` array of one or more steps for which the condition of C-15 is true. |
| `shared-need` | An outcome for which two of its need entries have one outcome or more in common (G-13). The two entries can be in one group or in two groups. One need in two groups of the outcome is two entries. The warning is only on the outcome at which the two entries come together. An outcome above it gets the warning only when two of its own need entries have an outcome in common. |
| `shared-need-above` | An outcome that does not get the warning `shared-need`, when one outcome or more in its unfolded need tree gets that warning (C-16). |
| `zero-base` | An outcome with a base probability of 0 that one or more steps meet. The base probability and the steps do not agree (T-6, T-7). |

**C-13.** A request is JSON. The rules F-1 to F-4 apply to a request as they apply to a file. After the file checks, vazhi MUST do these checks on a request, in this order, before the other checks of the operation. A refusal for a fault in a request MUST have the input `request`.

| Order | Check | Reason code |
|---|---|---|
| 1 | The request has 1,048,576 bytes maximum. | `file-too-large` |
| 2 | The request is strict JSON (F-1), no object has one member name two times (F-2), and the nesting depth is 8 maximum (F-4). | `invalid-json` |
| 3 | The shape of the request is correct for its operation. These faults fail this check: a top value that is not an object, an unknown member, a missing member and a value of a wrong type. | `invalid-request` |

**C-14.** The reachable set of a graph has each outcome that the steps of the graph alone can meet, from a state with no met outcome. Vazhi MUST calculate it in this way:

1. Start with the empty set.
2. Add the outcome of each step for which each outcome in `requires` is in the set. A step with no required outcome agrees with this condition.
3. Do step 2 again until the set does not change.

The calculation MUST read only the members `meets` and `requires` of the steps. It MUST NOT read a need group, a state or a value of the table. Thus a step with the success probability 0 also adds its outcome. Only an `ok` result of `check` or of `check-notes` (L-8) MUST have the warning `no-start`, and V-7 uses the warnings of `check`. An `ok` result of a different operation MUST NOT have it. The warning changes no list and no receipt, so the rule version (D-4) does not change.

Note: `no-start` is a warning and not a refusal. An application can admit an outcome with no step (S-4). Then a step that requires the outcome can start, and the graph can be correct.

**C-15.** An outcome Q MUST get the warning `required-not-need` when a step has Q in `requires`, Q is not the outcome that the step meets, and Q is not in the unfolded need tree of that outcome. The unfolded need tree of an outcome has each outcome that is a need of it, directly or through other outcomes (G-13). Q gets one warning, also when the condition is true for two or more steps. The calculation MUST read only the graph, not a state or a value of the table. Only an `ok` result of `check` or of `check-notes` (L-8) MUST have this warning, and V-7 uses the warnings of `check`. The warning changes no list and no receipt, so the rule version (D-4) does not change.

Note: Q can have a gain from its own worth, or from a different outcome that needs it. The warning says only that Q gets no gain through the step that requires it (limit 7 of R-14). A step that requires the outcome that it meets gives no `required-not-need`, because an outcome cannot be a need of itself (G-5). The warning `no-start` shows that outcome when no other step for it can start (C-14).

**C-16.** An outcome A MUST get the warning `shared-need-above` when A does not get the warning `shared-need`, and one outcome or more in the unfolded need tree of A gets the warning `shared-need`. The member `below` of the entry MUST be the nearest of these outcomes. The distance from A to an outcome below it is the number of need relations on the shortest path from A to that outcome: a need of A has the distance 1. The nearest outcome has the smallest distance. If two or more outcomes have the smallest distance, `below` MUST be the smallest ID of these in byte order. A gets one warning. The calculation MUST read only the graph, not a state or a value of the table. Only an `ok` result of `check` or of `check-notes` (L-8) MUST have this warning, and V-7 uses the warnings of `check`. The warning changes no list and no receipt, so the rule version (D-4) does not change.

Note: the probability of an outcome with this warning comes from a value that is not the true probability (limit 1 of R-14).

Example: a request that is the JSON value `null` is refused with `invalid-request`. A request has no marker, so the shape check is the first check that reads the value.

Example: `check` on fixture A and its table. Each check passes. `identity-shown` and `address-shown` have a path to `card-issued`, and no base probability is 0.

```json
{"status": "ok", "warnings": []}
```

Example: fixture A with one more outcome, `{"id": "newsletter-joined"}`, and its table entry. The outcome is derived, it has no question worth, and no outcome needs it.

```json
{"status": "ok", "warnings": [{"code": "no-direct-path", "outcome": "newsletter-joined"}]}
```

Example: the warning `shared-need`. `loan-approved` needs all of `card-issued` and `fees-paid`. `card-issued` needs all of `identity-shown`, and `fees-paid` needs all of `identity-shown`. `book-borrowed` needs all of `loan-approved`.

- `loan-approved` gets the warning: its two need entries have `identity-shown` in common.
- `card-issued` and `fees-paid` get no warning: each one has one need entry.
- `book-borrowed` does not get the warning `shared-need`: it has one need entry. Its need `loan-approved` has that warning. Thus `check` gives `book-borrowed` the warning `shared-need-above`, with `loan-approved` as `below`.

The probability rule (P-1, P-2) multiplies the values of the need entries of an outcome as independent values. That is not correct where two entries share an outcome. With a base probability of 0.5 for `identity-shown` and 1 for each other outcome, the rule gives 0.5 × 0.5 = 0.25 for `loan-approved`. The true value is 0.5, because the two needs depend on the same outcome.

The warnings of `check` for this graph, when each outcome has a path to a direct outcome:

```json
{"status": "ok", "warnings": [{"code": "shared-need", "outcome": "loan-approved"}, {"code": "shared-need-above", "outcome": "book-borrowed", "below": "loan-approved"}]}
```

Example: `renewal-done` needs all of `loan-approved` and `identity-shown`. It gets the warning `shared-need`, because the entry `loan-approved` and the entry `identity-shown` have `identity-shown` in common.

Example: the warning `no-start`. The step `get-card` meets `card` and requires `tour`. The step `book-tour` meets `tour` and requires `card`. The two outcomes are direct outcomes. The reachable set starts empty, and no step can add its outcome. Thus the set stays empty, and each of the two outcomes gets the warning. Each of the two is also required and not a need of the other, so each also gets `required-not-need` (C-15).

```json
{"status": "ok", "warnings": [{"code": "no-start", "outcome": "card"}, {"code": "no-start", "outcome": "tour"}, {"code": "required-not-need", "outcome": "card"}, {"code": "required-not-need", "outcome": "tour"}]}
```

If `get-card` requires nothing, it adds `card`. Then `book-tour` adds `tour`, and no outcome gets the warning `no-start`.

Example: the warning `required-not-need`. The step `issue-card` meets `card-issued` and requires `form-signed`. `form-signed` has the worth 1 and is not a need of `card-issued`. `form-signed` gets the warning. With `form-signed` as a need of `card-issued`, or as a need of a need of `card-issued`, it does not get the warning.

Example: fixture A, where `identity-shown` has the member `"needs": [{"all_of": ["card-issued"]}]`. `card-issued` is a need of `identity-shown`, and `identity-shown` is a need of `card-issued`. Each of the two is a need of itself through the other. `card-issued` comes first in byte order.

```json
{"status": "refused", "reason": "cycle", "input": "graph", "subject": {"kind": "outcome", "id": "card-issued"}}
```

Example: the graph file has a cycle, and the table file is not JSON. The graph checks come first, so the reason is `cycle` and the input is `graph`.

Example: a graph file declares the outcome `card-issued` two times and the step `ask-address` two times. Check 7 fails for two IDs. An outcome comes before a step, so the subject is the outcome `card-issued`, although `ask-address` comes first in byte order.

Example: the table for fixture A has no entry for `ask-identity`, and it has an entry for the step `ask-passport`. Check 14 comes before check 15.

```json
{"status": "refused", "reason": "unknown-table-id", "input": "table", "subject": {"kind": "step", "id": "ask-passport"}}
```

## 8. State

**S-1.** A state MUST be an object with exactly two members, `met` and `ruled_out`. Each member MUST be an array of outcome IDs. Each array MAY be empty.

**S-2.** The application owns the state and admits each fact. An ID in `met` says that the application admitted that the outcome is met. An ID in `ruled_out` says that the application admitted that the outcome cannot be met for this user. The application MAY remove an ID from `ruled_out` in a later state.

**S-3.** Vazhi MUST check a state in this order. Each check reads the two sets together.

| Order | Check | Reason code | Subject |
|---|---|---|---|
| 1 | The shape of S-1 is correct. | The shape code of the input that has the state (C-13, Y-2) | |
| 2 | Each entry is a full match of the ID grammar (N-4). | `invalid-id` | |
| 3 | No set has an ID two times. | `duplicate-id` | subject |
| 4 | The graph declares each ID as an outcome. | `unknown-outcome` | subject |
| 5 | No ID is in the two sets. | `state-conflict` | subject |

The subject has the kind `outcome`. It is the smallest ID in byte order that fails the check (C-8).

**S-4.** Vazhi MUST NOT check that a fact is true. Vazhi MUST NOT infer a fact from a need group. A met outcome MAY have a need that is ruled out.

Example: a state with one met outcome.

```json
{"met": ["identity-shown"], "ruled_out": []}
```

Example: `identity-shown` is two times in `met`, and `address-shown` is two times in `ruled_out`. Check 3 reads the two sets together, and `address-shown` comes first in byte order.

```json
{"status": "refused", "reason": "duplicate-id", "input": "request", "subject": {"kind": "outcome", "id": "address-shown"}}
```

## 9. Probability of an outcome

**P-1.** For a graph, a table and a state, vazhi MUST calculate the probability P(o) of each outcome o by this rule:

- If o is met, P(o) = 1.
- If o is ruled out, P(o) = 0.
- In each other case, P(o) = base(o) × the product of the values of the groups of o. base(o) is the base probability of o. For an outcome with no group, P(o) = base(o).

**P-2.** The value of a group MUST come from the probability of each of its need entries n:

- An all-of group has the value of the product of P(n).
- An any-of group has the value of 1 minus the product of (1 - P(n)).

**P-3.** Vazhi MUST calculate each probability, expected worth, gain and score as an exact value. Vazhi MUST NOT round a value during the calculation.

**P-4.** A base probability is an estimate. Vazhi MUST NOT use it as a gate. If base(o) is 0, P(o) is 0 while o is not met, and a step for a need of o gets no gain through o. A step that meets o itself can still have a gain, because the gain compares the state with o met (R-4). Only `ruled_out` removes the steps of an outcome.

Note: the exact probability of an outcome has 6 fraction digits maximum for each unit of its unfolded size (G-11), thus 6000 maximum. An expected worth has 6006 fraction digits maximum, and a score has 6012 maximum.

Example: fixture A with no met outcome. P(`identity-shown`) = 0.8 and P(`address-shown`) = 0.5. P(`card-issued`) = 0.9 × 0.8 × 0.5 = 0.36.

Example: P-4. One outcome has the worth 10, the base probability 0 and no need. One step meets it, with the success probability 1 and the cost 1. The expected worth is 10 × 0 = 0. With the outcome met, it is 10 × 1 = 10. The gain is 10 - 0 = 10, and the score is 1 × 10 - 1 = 9. The step is in the list.

## 10. Ranking

**R-1.** The turn worth of an outcome is the sum of three terms, and vazhi MUST use it in each expected worth:

- the declared worth, or 0 for a derived outcome;
- the question worth of the outcome, only when the outcome is the answer outcome of the request (U-6);
- the focus worth of the outcome, only when the member `focus` of the request names the outcome (U-15).

**R-2.** The expected worth EW of a state MUST be the sum of the turn worth × P(o) for each outcome o of the graph. A met outcome is in the sum.

**R-3.** A step is possible when two conditions are true: its outcome is not met and not ruled out, and each outcome in its `requires` is met. Vazhi MUST use this definition in each operation.

**R-4.** The gain of an outcome o that is not met and not ruled out MUST be: EW of the state with o added to `met`, minus EW of the state. The gain is a value of the outcome. Each step that meets o has the same gain. A gain can be negative.

**R-5.** The score of a step s MUST be: success(s) × the gain of the outcome of s, minus cost(s). success(s) is the success probability of s, and cost(s) is its cost.

**R-6.** The list MUST have a step when all of these conditions are true, and only then:

1. The step is possible (R-3).
2. The request does not name the step as unavailable.
3. The gain of its outcome is larger than 0.
4. The success probability of the step is larger than 0.

**R-7.** The list MUST be in the order of the exact scores, from the largest to the smallest. Steps with the same exact score MUST be in the byte order of their IDs.

**R-8.** Vazhi MUST NOT remove a step from the list because of its score. A step in the list can have a score of 0 or less: the cost changes the order only. Conditions 3 and 4 of R-6 together say that success × gain is larger than 0.

**R-9.** Each score and each probability in a result MUST be a string with exactly 6 fraction digits. The string MUST be a full match of `-?(0|[1-9][0-9]*)\.[0-9]{6}`. Vazhi MUST round the exact value half to even. A rounded value of zero MUST be `0.000000`, with no minus sign. The order of R-7 MUST use the exact values, not the strings.

**R-10.** The operation `rank` takes the graph bytes, the table bytes and the bytes of a request. The request MUST be an object, and its member `state` is necessary. Vazhi MUST do the checks in this order: the file checks (C-6), the request checks (C-13), then the state checks (S-3). U-9 gives the checks of the other request members, which come after these.

**R-11.** If each check passes, the result of `rank` MUST be `ok` with these members and no other: `status`, `warnings` (C-12), `list`, `summary` and `receipt` (D-1).

**R-12.** `list` MUST be an array with one entry for each step of the list, in the order of R-7. An entry MUST be an object with the members `step`, the step ID, `meets`, the ID of its outcome, and `score` (R-9). An entry MUST have the member `actor` only when the step declares an actor.

**R-13.** `summary` MUST be an object with exactly three members. `met` and `ruled_out` are the two sets of the state, each in byte order. `direct` is an array with one entry for each direct outcome of the graph, in the byte order of the IDs. An entry MUST be an object with exactly two members: `outcome`, the ID, and `probability`, the value of P(o) (R-9).

**R-14.** The result has the limits of this list. An implementation MUST NOT change a result to correct one of them.

1. The group rules assume that the needs of an outcome are independent. With a shared need, the result is not the true probability. The warning `shared-need` shows the outcomes where this occurs (C-12). The warning `shared-need-above` of `check` shows the outcomes above them (C-16).
2. The rule looks one step ahead. It does not plan a sequence of steps.
3. Thus a list can be empty when a sequence of steps has a positive value. The warning `zero-base` shows the outcomes of the example below.
4. No step can decrease a probability. The rule cannot express a step that prevents an outcome with a negative worth.
5. A question worth applies to one turn. The caller gives the answer outcome again in each turn in which the question is open.
6. A failed step changes no fact, so the next list is the same. The application uses `ruled_out` or the unavailable steps to change it.
7. A `requires` entry gives no gain. The gain of an outcome comes only from the need relation (G-5). Thus a required outcome that is not a need of the outcome of its step gets no gain through that step, and a list can be empty when a sequence of steps has a positive value. The warning `required-not-need` of `check` shows the required outcome, but not the step (C-15). The warning `no-direct-path` shows the required outcome only when it has no path to a direct outcome (G-10).
8. A focus worth applies only to a request that names the outcome in `focus`. Vazhi stores no goal. The caller names the outcome again in each request while the goal is open, also in a request with no message of a user.

Note: U-6 defines the answer outcome of a request, U-7 defines its unavailable steps, and U-15 defines its focus outcomes. A request with only the member `state` has no answer outcome, no unavailable step and no focus outcome.

Note: no step for an outcome with the warning `no-direct-path` is ever in a list, because its gain is 0.

### Example: fixture A

The request has no met outcome:

```json
{"state": {"met": [], "ruled_out": []}}
```

The calculation:

- P(`card-issued`) = 0.9 × 0.8 × 0.5 = 0.36. EW = 10 × 0.36 = 3.6.
- With `identity-shown` met, P(`card-issued`) = 0.9 × 1 × 0.5 = 0.45 and EW = 4.5. The gain of `identity-shown` is 4.5 - 3.6 = 0.9. The score of `ask-identity` is 0.9 × 0.9 - 0.1 = 0.71.
- With `address-shown` met, P(`card-issued`) = 0.9 × 0.8 × 1 = 0.72 and EW = 7.2. The gain of `address-shown` is 7.2 - 3.6 = 3.6. The score of `ask-address` is 0.6 × 3.6 - 0.2 = 1.96.

The result:

```json
{
  "status": "ok",
  "warnings": [],
  "list": [
    {"step": "ask-address", "meets": "address-shown", "actor": "member", "score": "1.960000"},
    {"step": "ask-identity", "meets": "identity-shown", "score": "0.710000"}
  ],
  "summary": {
    "met": [],
    "ruled_out": [],
    "direct": [{"outcome": "card-issued", "probability": "0.360000"}]
  },
  "receipt": {"...": "the pending receipt of this calculation (D-2)"}
}
```

Two more cases for fixture A:

- `identity-shown` is met. P(`card-issued`) = 0.45 and EW = 4.5. With `address-shown` also met, P(`card-issued`) = 0.9 × 1 × 1 = 0.9 and EW = 9. The gain is 9 - 4.5 = 4.5. The score of `ask-address` is 0.6 × 4.5 - 0.2 = 2.5. `ask-identity` is not possible. The list is `ask-address` with the score `2.500000`.
- `identity-shown` is ruled out. P(`card-issued`) = 0.9 × 0 × 0.5 = 0 and EW = 0. With `address-shown` met, P(`card-issued`) = 0.9 × 0 × 1 = 0. The gain of `address-shown` is 0, and `ask-identity` is not possible. The list is empty.

### Example: fixture C, an any-of group and ruled-out outcomes

Fixture C is fixture A with these changes. `identity-shown` has the base probability 1 and one any-of group. The steps `ask-passport` and `ask-licence` replace `ask-identity`.

| Outcome | Worth | Base probability | Needs |
|---|---|---|---|
| `card-issued` | 10 | 0.9 | all of `identity-shown`, `address-shown` |
| `identity-shown` | none | 1 | any of `passport-shown`, `licence-shown` |
| `address-shown` | none | 0.5 | none |
| `passport-shown` | none | 0.6 | none |
| `licence-shown` | none | 0.5 | none |

| Step | Meets | Success probability | Cost |
|---|---|---|---|
| `ask-address` | `address-shown` | 0.6 | 0.2 |
| `ask-passport` | `passport-shown` | 0.9 | 0.1 |
| `ask-licence` | `licence-shown` | 0.9 | 0.1 |

With no fact:

- P(`identity-shown`) = 1 × (1 - (1 - 0.6) × (1 - 0.5)) = 1 - 0.2 = 0.8. P(`card-issued`) = 0.9 × 0.8 × 0.5 = 0.36. EW = 3.6.
- With `passport-shown` met, P(`identity-shown`) = 1 - 0 × 0.5 = 1, P(`card-issued`) = 0.45 and EW = 4.5. The gain is 0.9. The score of `ask-passport` is 0.9 × 0.9 - 0.1 = 0.71.
- With `licence-shown` met, P(`identity-shown`) = 1 - 0.4 × 0 = 1. The gain is also 0.9, and the score of `ask-licence` is 0.71.
- With `address-shown` met, P(`card-issued`) = 0.9 × 0.8 × 1 = 0.72 and EW = 7.2. The gain is 3.6. The score of `ask-address` is 0.6 × 3.6 - 0.2 = 1.96.
- The list is `ask-address` (`1.960000`), `ask-licence` (`0.710000`), `ask-passport` (`0.710000`). The last two have the same exact score, so they are in the byte order of their IDs.

The member has no passport. With `passport-shown` ruled out:

- P(`identity-shown`) = 1 - (1 - 0) × (1 - 0.5) = 0.5. P(`card-issued`) = 0.9 × 0.5 × 0.5 = 0.225. EW = 2.25.
- With `licence-shown` met, P(`identity-shown`) = 1, P(`card-issued`) = 0.45 and EW = 4.5. The gain is 2.25. The score of `ask-licence` is 0.9 × 2.25 - 0.1 = 1.925.
- With `address-shown` met, P(`card-issued`) = 0.9 × 0.5 × 1 = 0.45 and EW = 4.5. The gain is 2.25. The score of `ask-address` is 0.6 × 2.25 - 0.2 = 1.15.
- `ask-passport` is not possible. The list is `ask-licence` (`1.925000`), `ask-address` (`1.150000`).

With `passport-shown` and `licence-shown` ruled out, P(`identity-shown`) = 1 - 1 × 1 = 0 and P(`card-issued`) = 0. With `address-shown` met, P(`card-issued`) = 0.9 × 0 × 1 = 0, so the gain of `address-shown` is 0. The list is empty: vazhi does not ask for an address that cannot help.

### Example: fixture E, the gain conditions

| Outcome | Worth | Base probability | Needs |
|---|---|---|---|
| `card-issued` | 10 | 1 | all of `address-shown` |
| `address-shown` | none | 0.99 | none |
| `fee-waived` | -3 | 0.2 | all of `hardship-stated` |
| `hardship-stated` | none | 0.1 | none |
| `newsletter-joined` | none | 0.3 | none |

| Step | Meets | Success probability | Cost |
|---|---|---|---|
| `ask-address` | `address-shown` | 0.6 | 0.2 |
| `ask-hardship` | `hardship-stated` | 0.9 | 0.1 |
| `ask-newsletter` | `newsletter-joined` | 0.9 | 0.1 |

With no fact:

- P(`card-issued`) = 1 × 0.99 = 0.99. P(`fee-waived`) = 0.2 × 0.1 = 0.02. EW = 10 × 0.99 + (-3) × 0.02 = 9.9 - 0.06 = 9.84.
- With `address-shown` met, EW = 10 × 1 - 0.06 = 9.94. The gain is 0.1. The score of `ask-address` is 0.6 × 0.1 - 0.2 = -0.14.
- With `hardship-stated` met, P(`fee-waived`) = 0.2 and EW = 9.9 + (-3) × 0.2 = 9.3. The gain is 9.3 - 9.84 = -0.54. `ask-hardship` increases the probability of an outcome with a negative worth, and it is not in the list.
- With `newsletter-joined` met, EW does not change. The gain is 0, and `ask-newsletter` is not in the list.
- The list has one entry: `ask-address` with the score `-0.140000`. The step has a positive gain and a larger cost. It is necessary, so the list has it.

The probabilities of the summary are `0.990000` for `card-issued` and `0.020000` for `fee-waived`. The result has the warning `no-direct-path` for `newsletter-joined`.

### Example: more conditions and limits

- Condition 4 of R-6. One outcome has the worth 10 and the base probability 0.5. One step meets it, with the success probability 0 and the cost 1. The gain is 10 - 5 = 5, and the score is 0 × 5 - 1 = -1. The step cannot help, and the list is empty.
- Limit 3 of R-14. An outcome with the worth 10 and the base probability 1 needs all of two outcomes. Each of the two has the base probability 0, no need, and one step with the success probability 1 and the cost 1. EW = 10 × (1 × 0 × 0) = 0. With one need met, EW = 10 × (1 × 1 × 0) = 0. Each gain is 0, and the list is empty. The two steps together give the worth 10 for the cost 2, a net value of 8.
- Limit 7 of R-14. `card-issued` has the worth 10, the base probability 0.9 and one all-of group with `identity-shown` and `address-shown`. The step `issue-card` meets `card-issued` and requires `form-signed`. The outcome `form-signed` has the base probability 0.5, no worth and no need relation. The step `sign-form` meets it, with the success probability 1 and the cost 0. The state has `identity-shown` and `address-shown` as met. `issue-card` is not possible, because `form-signed` is not met. EW = 10 × (0.9 × 1 × 1) = 9. With `form-signed` met, EW is also 9. The gain is 0, so `sign-form` is not in the list, and the list is empty. The result has the warning `no-direct-path` for `form-signed`. The operation `check` also gives `form-signed` the warning `required-not-need`. The two steps together give the worth 10. With `form-signed` also in the all-of group of `card-issued`, EW = 10 × (0.9 × 1 × 1 × 0.5) = 4.5. With `form-signed` met, EW = 9. The gain is 4.5, and `sign-form` is in the list with the score 1 × 4.5 - 0 = 4.5.
- R-9. The exact value 0.0000005 gives `0.000000`, and the exact value 0.0000015 gives `0.000002`. The exact value -0.0000004 gives `0.000000`. Two scores that differ by 4.5e-31 are not equal for the order, and their strings are equal.

## 11. Turn

**U-1.** A turn is one message of a user and the response of the application. In each turn, the application MUST use this order:

1. For each incoming action, the application checks the actor and the access. Then it calls `act` with the current state and the step ID of the action. Vazhi checks that the step is possible. If `act` refuses, the application does not apply the action.
2. The application applies the action and admits the new facts into the state. Then it does items 1 and 2 for the next action.
3. The application calls `rank` with the new state. Vazhi calculates the list.
4. The application calls a model. The model answers the question of the user and suggests a step ID from the list, or no step.
5. The application calls `suggest` with the receipt of that `rank` and the suggestion. Vazhi checks the suggestion (U-10).

**U-2.** Each part of a turn has one owner. Vazhi MUST NOT do a part that the application owns: it MUST NOT check an actor or an access, admit a fact, call a model, do a step or read the text of a response.

| Part of a turn | Owner |
|---|---|
| The check of the actor and of the access of an action | Application |
| The check that the step of an action is possible | Vazhi |
| The action, and the admission of each fact into the state | Application |
| The calculation of the list | Vazhi |
| The model call, the answer to the question of the user and the wording of the response | Application |
| The check of the suggested step | Vazhi |
| The store of the state | Application |

**U-3.** The operation `act` takes the graph bytes, the table bytes and the bytes of a request. The request MUST be an object with exactly two members: `state` (S-1) and `step`, a string. Vazhi MUST do the checks in this order:

| Order | Check | Reason code | Subject |
|---|---|---|---|
| 1 | The file checks (C-6). | The codes of C-9 | |
| 2 | The request checks (C-13). | The codes of C-13 | |
| 3 | The state checks (S-3). | The codes of S-3 | |
| 4 | `step` is a full match of the ID grammar (N-4). | `invalid-id` | |
| 5 | The graph declares `step` as a step. | `unknown-step` | subject |
| 6 | The step is possible in the state (R-3). | `step-not-possible` | subject |

The subject of the checks 5 and 6 has the kind `step`. If each check passes, the result MUST be `ok` with the warnings of C-12.

**U-4.** `act` MUST NOT use a gain, a score or the unavailable steps of a `rank` request. A possible step that is not in a list passes `act`, because a user can do a step that vazhi does not suggest.

**U-5.** A `rank` request MUST have the member `state`. It MAY have the members `answer`, `focus`, `unavailable` and `policy`. It MUST NOT have another member.

**U-6.** An answer outcome is an outcome with a question worth. The member `answer` MUST be a string: the ID of the one answer outcome for the question of the user. For this request, vazhi adds the question worth to the turn worth of that outcome (R-1). With no member `answer`, the request has no answer outcome, and the question changes no score. A met or ruled-out answer outcome is valid and changes no score. Vazhi MUST check `answer` in this order:

| Order | Check | Reason code | Subject |
|---|---|---|---|
| 1 | The value is a full match of the ID grammar (N-4). | `invalid-id` | |
| 2 | The graph declares the ID as an outcome. | `unknown-outcome` | subject |
| 3 | The outcome has a question worth. | `not-an-answer-outcome` | subject |

The subject has the kind `outcome`.

**U-7.** The member `unavailable` MUST be an array of step IDs. It names the steps that the application does not offer in this turn. Examples are a step of a different actor and a step that the user refused. The list MUST NOT have a step that `unavailable` names (R-6). Vazhi MUST NOT check the reason. With no member `unavailable`, the request has no unavailable step. Vazhi MUST check `unavailable` in this order:

| Order | Check | Reason code | Subject |
|---|---|---|---|
| 1 | Each entry is a full match of the ID grammar (N-4). | `invalid-id` | |
| 2 | No ID is two times in the array. | `duplicate-id` | subject |
| 3 | The graph declares each ID as a step. | `unknown-step` | subject |

The subject has the kind `step`. It is the smallest ID in byte order that fails the check (C-8).

**U-8.** The member `policy` MUST be the string `best` or the string `listed`. It is the suggestion policy, and the application sets it. With no member `policy`, the policy is `best`. A different string is refused with `unknown-policy`, with no subject. A value that is not a string fails the request shape (C-13).

**U-9.** For `rank`, vazhi MUST do the checks in this order: the file checks (C-6), the request checks (C-13), the state checks (S-3), then the checks of `answer` (U-6), of `focus` (U-15), of `unavailable` (U-7) and of `policy` (U-8).

**U-10.** A suggestion is one step ID or no step ID. Vazhi MUST check a suggestion against a list and a policy by this rule.

With a step ID, the checks have this order. Each check after the first has a subject of the kind `step`.

| Order | Check | Reason code |
|---|---|---|
| 1 | The ID is a full match of the ID grammar (N-4). | `invalid-id` |
| 2 | The graph declares the ID as a step. | `unknown-step` |
| 3 | The ID is in the list. | `not-in-list` |
| 4 | Only with the policy `best`: the ID is the first entry of the list. With the policy `listed`, this check does not apply. | `not-best` |

With no step ID:

- If the list is not empty, the suggestion is refused with `step-expected`, with no subject.
- If the list is empty, the suggestion is valid.

**U-11.** With the policy `best`, vazhi MUST accept only the first step of the list. With the policy `listed`, vazhi MUST accept each step of the list. If the list is empty, the one valid suggestion has no step ID. A model can still answer a question that is not a step.

**U-12.** The operation `suggest` takes the graph bytes, the table bytes and the bytes of a request. The request MUST be an object with exactly two members: `receipt`, an object, and `suggested`, an array with 0 or 1 string. Vazhi MUST do the checks in this order:

| Order | Check | Reason code | Input |
|---|---|---|---|
| 1 | The file checks (C-6). | The codes of C-9 | `graph`, `table` |
| 2 | The request checks (C-13). | The codes of C-13 | `request` |
| 3 | The marker and the shape of the receipt (Y-2, checks 2 and 3). | `unknown-format`, `invalid-receipt` | `receipt` |
| 4 | The receipt is pending (D-3). A receipt with the member `suggested` fails this check. | `receipt-complete` | `receipt` |
| 5 | The checks 4 to 8 of the replay (Y-2). | The codes of those checks | `receipt` |
| 6 | The suggestion in `suggested` of the request passes the suggestion rule (U-10), with the list and the policy of the receipt. | The codes of U-10 | `request` |

**U-13.** If each check of U-12 passes, the result MUST be `ok` with these members and no other: `status`, `warnings` (C-12) and `receipt`. `receipt` is the receipt of the request with the member `suggested` added. The value of that member is the `suggested` array of the request.

**U-14.** `suggest` is a replay of the receipt and the check of the suggestion. Thus vazhi does not trust a list that the caller changed, and it finds a file that changed after `rank`. Vazhi cannot know that a receipt is the receipt of the current turn. The application MUST give the receipt of the current `rank` to `suggest`.

**U-15.** The member `focus` MUST be an array of outcome IDs. It names the goals of the user that are open. The array MAY be empty. For this request, vazhi adds the focus worth to the turn worth of each outcome that `focus` names (R-1). With no member `focus`, the request has no focus worth in a turn worth. A met or ruled-out outcome in `focus` is valid and changes no score. An outcome MAY be in `focus` and also be the answer outcome. Vazhi MUST check `focus` in this order:

| Order | Check | Reason code | Subject |
|---|---|---|---|
| 1 | Each entry is a full match of the ID grammar (N-4). | `invalid-id` | |
| 2 | No ID is two times in the array. | `duplicate-id` | subject |
| 3 | The graph declares each ID as an outcome. | `unknown-outcome` | subject |
| 4 | Each outcome has a focus worth (G-14). | `not-a-focus-outcome` | subject |

The subject has the kind `outcome`. It is the smallest ID in byte order that fails the check (C-8). Vazhi MUST NOT check why an outcome is in `focus`. The application admits the goal, for example after the user confirms it, and it removes the outcome from `focus` when the goal is not open.

**U-16.** `focus` MUST NOT change a check of a step, a condition of the list or the suggestion rule (R-3, R-6, U-10). It changes the list only through the turn worth.

### Example: `act`

Fixture A with no met outcome. The request is:

```json
{"state": {"met": [], "ruled_out": []}, "step": "ask-address"}
```

`address-shown` is not met and not ruled out, and `ask-address` requires no outcome. The step is possible:

```json
{"status": "ok", "warnings": []}
```

Fixture A with `identity-shown` met, and the step `ask-identity`. The outcome of the step is met, so the step is not possible:

```json
{"status": "refused", "reason": "step-not-possible", "input": "request", "subject": {"kind": "step", "id": "ask-identity"}}
```

In fixture E, `ask-newsletter` is never in a list, because its gain is 0. With no fact, it is possible, and it passes `act`.

### Example: fixture B, a question

Fixture B is fixture A with two more outcomes. It has the steps of fixture A.

| Outcome | Worth | Question worth | Base probability | Needs |
|---|---|---|---|---|
| `card-issued` | 10 | none | 0.9 | all of `identity-shown`, `address-shown` |
| `identity-shown` | none | none | 0.8 | none |
| `address-shown` | none | none | 0.5 | none |
| `loan-answer` | none | 2 | 1 | all of `card-issued` |
| `book-borrowed` | 5 | none | 0.7 | all of `loan-answer` |

The user asks "Can I borrow a book today?". The caller gives the answer outcome `loan-answer`:

```json
{"state": {"met": [], "ruled_out": []}, "answer": "loan-answer"}
```

The calculation with no answer outcome:

- P(`card-issued`) = 0.36. P(`loan-answer`) = 1 × 0.36 = 0.36. P(`book-borrowed`) = 0.7 × 0.36 = 0.252. EW = 10 × 0.36 + 5 × 0.252 = 3.6 + 1.26 = 4.86.
- With `address-shown` met, P(`card-issued`) = 0.72, P(`loan-answer`) = 0.72 and P(`book-borrowed`) = 0.504. EW = 7.2 + 2.52 = 9.72. The gain is 4.86. The score of `ask-address` is 0.6 × 4.86 - 0.2 = 2.716.
- With `identity-shown` met, P(`card-issued`) = 0.45, P(`loan-answer`) = 0.45 and P(`book-borrowed`) = 0.315. EW = 4.5 + 1.575 = 6.075. The gain is 1.215. The score of `ask-identity` is 0.9 × 1.215 - 0.1 = 0.9935.

The calculation with the answer outcome `loan-answer`. Its turn worth is 0 + 2 = 2:

- EW = 4.86 + 2 × 0.36 = 5.58.
- With `address-shown` met, EW = 9.72 + 2 × 0.72 = 11.16. The gain is 5.58. The score of `ask-address` is 0.6 × 5.58 - 0.2 = 3.148.
- With `identity-shown` met, EW = 6.075 + 2 × 0.45 = 6.975. The gain is 1.395. The score of `ask-identity` is 0.9 × 1.395 - 0.1 = 1.1555.

| Step | Score with no answer outcome | Score with the answer outcome `loan-answer` |
|---|---|---|
| `ask-address` | `2.716000` | `3.148000` |
| `ask-identity` | `0.993500` | `1.155500` |

The needs of `card-issued` that are not met get a larger score in this turn. The model returns the step ID `ask-address`. It is the first entry of the list, so it is valid with the policy `best`.

### Example: fixture G, a goal of the user

Fixture G is a graph with the marker `graph/2`. It has two direct outcomes with no need, and two steps.

| Outcome | Worth | Focus worth | Base probability |
|---|---|---|---|
| `card-issued` | 10 | none | 0.5 |
| `room-booked` | 4 | 8 | 0.5 |

| Step | Meets | Cost | Success probability |
|---|---|---|---|
| `issue-card` | `card-issued` | 0.5 | 0.9 |
| `book-room` | `room-booked` | 0.5 | 0.9 |

A member says "I want to book a study room this week". The application admits the goal. While the goal is open, the request is:

```json
{"state": {"met": [], "ruled_out": []}, "focus": ["room-booked"]}
```

The calculation with no member `focus`:

- EW = 10 × 0.5 + 4 × 0.5 = 7.
- With `card-issued` met, EW = 10 + 2 = 12. The gain is 5. The score of `issue-card` is 0.9 × 5 - 0.5 = 4.
- With `room-booked` met, EW = 5 + 4 = 9. The gain is 2. The score of `book-room` is 0.9 × 2 - 0.5 = 1.3.

The calculation with the focus outcome `room-booked`. Its turn worth is 4 + 8 = 12:

- EW = 10 × 0.5 + 12 × 0.5 = 11.
- With `card-issued` met, EW = 10 + 6 = 16. The gain is 5. The score of `issue-card` stays 4.
- With `room-booked` met, EW = 5 + 12 = 17. The gain is 6. The score of `book-room` is 0.9 × 6 - 0.5 = 4.9.

| Step | Score with no focus outcome | Score with the focus outcome `room-booked` |
|---|---|---|
| `issue-card` | `4.000000` | `4.000000` |
| `book-room` | `1.300000` | `4.900000` |

The step `book-room` is first while the goal is open. A request with `"focus": ["card-issued"]` is refused with `not-a-focus-outcome`, because `card-issued` has no focus worth.

### Example: unavailable steps and the request checks

- Fixture A with no met outcome and the request member `"unavailable": ["ask-address"]`. The scores do not change. The list has one entry: `ask-identity` with the score `0.710000`.
- A graph has the step `waive-fee`, and only a librarian can do it. It is first in the list while a member is at the desk. With the policy `best`, no valid suggestion exists for the member. Thus the application names `waive-fee` in `unavailable`, and the list does not have it.
- A request with the member `policy` two times is refused with `invalid-json`, because the request checks come first.
- A request with `"policy": "first"` is refused with `unknown-policy`.

### Example: the suggestion rule

- Fixture A with `identity-shown` met. The list is `ask-address`, and the policy is `best`. The suggestion `ask-identity` is refused with `not-in-list`, not with `not-best`, because check 3 comes first.
- Fixture A with no met outcome. The list is `ask-address`, then `ask-identity`. With the policy `listed`, the suggestion `ask-identity` is valid. With the policy `best`, it is refused with `not-best`, and the subject is the step `ask-identity`.
- Fixture A with no met outcome. A suggestion with no step ID is refused with `step-expected`.
- Fixture A with `identity-shown` ruled out. The list is empty, and a suggestion with no step ID is valid.

## 12. Decision receipt and digest

**D-1.** Each calculation of a list gives one receipt. An `ok` result of `rank` or of `explain` (E-2) MUST have the member `receipt`, with the pending receipt of that calculation.

**D-2.** A receipt MUST be an object with the members of this table. It MUST NOT have another member.

| Member | Value | Present |
|---|---|---|
| `vazhi` | The marker, the string `receipt/1` or the string `receipt/2` (D-10) | Always |
| `rule` | The rule version (D-4), a string | Always |
| `graph` | The digest of the graph file (D-6) | Always |
| `table` | The digest of the table file (D-6) | Always |
| `state` | The state (S-1) | Always |
| `answer` | The ID of the answer outcome (U-6) | Only when the request had the member `answer` |
| `focus` | The focus outcomes of the request (U-15), an array that can be empty | Always with the marker `receipt/2`, and never with the marker `receipt/1` |
| `unavailable` | The unavailable steps (U-7), an array that can be empty | Always |
| `policy` | The suggestion policy (U-8), `best` or `listed` | Always |
| `list` | The list (R-12) | Always |
| `suggested` | The suggestion, an array with 0 or 1 step ID | Only in a completed receipt |

**D-3.** A receipt with no member `suggested` is a pending receipt. A receipt with the member `suggested` is a completed receipt. In a completed receipt, `suggested` MUST be an array with one step ID, or an empty array for "no step".

**D-4.** `rule` is the version of each clause that changes a result: the checks, the limits, the calculation, the order and the output decimals. This specification defines the rule versions `1` and `2`. Rule version `2` adds the format `graph/2`, the focus outcomes and the third term of R-1. The rule version `1` gives the same list as the rule version `2` with no focus outcome. Vazhi MUST do the file checks of this specification for the two rule versions. Thus a receipt of the rule version `1` is also valid for a graph file with the marker `graph/2`. `rank` never writes such a receipt. `rank` MUST write `"rule": "2"`. The receipt does not name a version of this specification.

**D-5.** `rank` MUST write the receipt from its inputs. `graph` and `table` are the digests of the two files. `state` has the two sets of the request, each in byte order. `answer` is the member of the request. `focus` has the IDs of the request in byte order, or it is an empty array. `unavailable` has the IDs of the request in byte order, or it is an empty array. `policy` is the policy of U-8, also when the request has no member `policy`. `list` is equal to the `list` of the result.

**D-6.** The version of a file is its digest: the string `sha256:` and the SHA-256 value of the exact bytes of the file, as 64 lowercase hex digits. Vazhi MUST NOT change the bytes to a canonical form before it calculates the digest. A change of white space gives a new version.

**D-7.** The receipt has each input that changes the list, and the list. Thus a receipt MUST NOT have a time or a receipt ID, because they do not change the list. The application wraps the receipt when it needs them.

**D-8.** A receipt has a copy of the state. Vazhi keeps no receipt (C-3). The application MUST own the store, the access control and the deletion of each receipt.

**D-9.** In a receipt, each digest MUST be the string `sha256:` and 64 lowercase hex digits. Each `score` MUST be a full match of `-?(0|[1-9][0-9]*)\.[0-9]{6}`, and MUST NOT be `-0.000000`. Each entry of `list` MUST be an object with the members `step`, `meets` and `score`, and optionally `actor`, each one a string.

**D-10.** A receipt with the marker `receipt/2` has the rule version `2`, and a receipt with the marker `receipt/1` has the rule version `1`. `rank` MUST write the marker `receipt/2`. `suggest` and `replay` MUST accept the two markers. `suggest` MUST NOT change the marker, the rule version or the members of a receipt, other than the member `suggested` (U-13). A receipt with the marker `receipt/1` has no focus outcome.

Example: the completed receipt of one turn. The files are fixture A and its table, and `identity-shown` is met. The request had no answer outcome, no focus outcome, no unavailable step and no policy. The list comes from the calculation in section 10: `ask-address` with the score `2.500000`. Each digest in this example is a placeholder, not a calculated value.

```json
{
  "vazhi": "receipt/2",
  "rule": "2",
  "graph": "sha256:<64 lowercase hex digits>",
  "table": "sha256:<64 lowercase hex digits>",
  "state": {"met": ["identity-shown"], "ruled_out": []},
  "focus": [],
  "unavailable": [],
  "policy": "best",
  "list": [{"step": "ask-address", "meets": "address-shown", "actor": "member", "score": "2.500000"}],
  "suggested": ["ask-address"]
}
```

The pending receipt of the same turn is this object with no member `suggested`.

## 13. Replay

**Y-1.** The operation `replay` takes the graph bytes, the table bytes and the bytes of a receipt. The receipt can be pending or completed. Vazhi MUST do the file checks (C-6) first, then the checks of Y-2.

**Y-2.** Vazhi MUST do these checks on a receipt, in this order. The rules F-1 to F-4 apply to a receipt as they apply to a file. A refusal for a fault in a receipt MUST have the input `receipt`, also when the receipt is a member of a `suggest` request.

| Order | Check | Reason code |
|---|---|---|
| 1 | The receipt has 1,048,576 bytes maximum. Then: the receipt is strict JSON (F-1), no object has one member name two times (F-2), and the nesting depth is 8 maximum (F-4). | `file-too-large`, then `invalid-json` |
| 2 | The top value is an object, and its member `vazhi` is the string `receipt/1` or the string `receipt/2`. | `unknown-format` |
| 3 | The shape of the receipt is correct for its marker (D-2, D-3, D-9, S-1). These faults fail this check: an unknown member, a missing member, a value of a wrong type, and a digest or a score in a wrong form. | `invalid-receipt` |
| 4 | `rule` is the rule version of the marker (D-10). | `unknown-rule` |
| 5 | `graph` is equal to the digest of the graph bytes (D-6). | `graph-mismatch` |
| 6 | `table` is equal to the digest of the table bytes (D-6). | `table-mismatch` |
| 7 | The state passes the checks 2 to 5 of S-3. Then `answer` passes the checks of U-6, `focus` passes the checks of U-15, `unavailable` passes the checks of U-7, and `policy` passes the check of U-8. | The codes of S-3, U-6, U-15, U-7 and U-8 |
| 8 | The list that vazhi calculates from the two files, the state, `answer`, `focus` and `unavailable` is equal to `list` (Y-4). | `list-mismatch` |
| 9 | Only for a completed receipt: the suggestion in `suggested` passes the suggestion rule (U-10), with `list` and `policy` of the receipt. | The codes of U-10 |

**Y-3.** A pending receipt passes after check 8. A completed receipt passes after check 9. If the receipt passes, the result MUST be `ok` with the warnings of C-12.

**Y-4.** Two lists are equal when they are equal as JSON values. They MUST have the same entries in the same order, and each entry MUST have the same `step`, `meets`, `actor` and `score`. Vazhi MUST NOT do a separate check of the IDs in `list`: a list with a different ID fails check 8.

**Y-5.** In `replay`, the receipt is a separate input, and vazhi MUST do check 1 on its bytes. In `suggest`, the receipt is a member of the request. There, check 1 does not apply, because the request already passed the same checks (C-13).

Note: `replay` has no check of the order of the IDs in `met`, `ruled_out`, `focus` and `unavailable` of a receipt.

### Example: replay

Each case uses the receipt of the example in section 12, with fixture A and its table.

- The two files have the bytes of the digests. Each check passes, and `suggested` is the first entry of the list: `{"status": "ok", "warnings": []}`.
- The table file has one more space byte after `rank`. Its digest is different, and the replay is refused with `table-mismatch`.
- The score in the receipt is `02.500000`. The form is wrong, and the replay is refused with `invalid-receipt`.
- The score in the receipt is `2.400000`. The form is correct. The calculated score is `2.500000`, and the replay is refused with `list-mismatch`.
- `suggested` is `["ask-identity"]`. The list does not have this step:

```json
{"status": "refused", "reason": "not-in-list", "input": "receipt", "subject": {"kind": "step", "id": "ask-identity"}}
```

### Example: `suggest`

- The request has the pending receipt of section 12 and `"suggested": ["ask-address"]`. Each check passes. The result has the completed receipt of section 12 in its member `receipt`.
- The request has the completed receipt of section 12. It is refused with `receipt-complete`, and the input is `receipt`.
- The request is `{"receipt": {"suggested": []}, "suggested": []}`. It is refused with `unknown-format`, and the input is `receipt`. The marker check of the receipt comes before check 4 of U-12.

### The cases in which a replay does not pass

A replay does not pass in these cases. Each case has one reason code.

| Case | Reason code |
|---|---|
| A file check of the graph or of the table fails. | The codes of C-9 |
| The receipt is too large, or it is not strict JSON. | `file-too-large`, `invalid-json` |
| The receipt has no marker `receipt/1` or `receipt/2`. | `unknown-format` |
| The shape of the receipt, a digest form or a score form is wrong. | `invalid-receipt` |
| The rule version is not the rule version of the marker. | `unknown-rule` |
| The graph bytes do not have the digest of the receipt. | `graph-mismatch` |
| The table bytes do not have the digest of the receipt. | `table-mismatch` |
| The state is not valid for the graph. | `invalid-id`, `duplicate-id`, `unknown-outcome`, `state-conflict` |
| `answer` is not valid for the graph. | `invalid-id`, `unknown-outcome`, `not-an-answer-outcome` |
| `focus` is not valid for the graph. | `invalid-id`, `duplicate-id`, `unknown-outcome`, `not-a-focus-outcome` |
| `unavailable` is not valid for the graph. | `invalid-id`, `duplicate-id`, `unknown-step` |
| `policy` is not `best` or `listed`. | `unknown-policy` |
| The calculated list is not equal to the list of the receipt. | `list-mismatch` |
| The suggestion of a completed receipt is not valid for the list and the policy. | `invalid-id`, `unknown-step`, `not-in-list`, `not-best`, `step-expected` |

## 14. Scenario file

A scenario file holds named synthetic states, each with optional expectations. The owner keeps it with the graph and the table. The operation `compare` (V-1) reads it.

**K-1.** A scenario file is a file of section 4. The rules F-1 to F-6 apply to it. Its marker MUST be the string `scenarios/1`. Its top object MUST have exactly the members `vazhi` and `scenarios`. `scenarios` MUST be an array of scenario objects. The array MAY be empty.

**K-2.** A scenario object MUST have the members `id`, an ID, and `state` (S-1). It MAY have the members `answer`, a string, `focus`, an array of strings, `unavailable`, an array of strings, `policy`, a string, and `expect`. It MUST NOT have another member. The members `state`, `answer`, `focus`, `unavailable` and `policy` have the meaning and the form of the members of a `rank` request (U-5 to U-8, U-15).

**K-3.** The member `expect` MUST be an object. It MAY have the members of this table, and no other member. Each member is one expectation. An expectation does not come from an implementation: the owner writes it.

| Member | Value | The expectation passes for a list when |
|---|---|---|
| `first` | An array with 0 or 1 string | The array is empty and the list is empty, or the array has one step ID and the first entry of the list has that step. |
| `includes` | An array of strings | Each step ID of the array is the step of an entry of the list. |
| `excludes` | An array of strings | No step ID of the array is the step of an entry of the list. |

**K-4.** Vazhi MUST do these checks on a scenario file, in this order. A refusal for a fault in a scenario file MUST have the input `scenarios`.

| Order | Check | Reason code |
|---|---|---|
| 1 | The file has 1,048,576 bytes maximum. | `file-too-large` |
| 2 | The file is strict JSON (F-1), no object has one member name two times (F-2), and the nesting depth is 8 maximum (F-4). | `invalid-json` |
| 3 | The top value is an object, and its member `vazhi` is the string `scenarios/1`. | `unknown-format` |
| 4 | The shape is correct (K-1, K-2, K-3, S-1). These faults fail this check: an unknown member, a missing member, a value of a wrong type, and a `first` array with 2 or more entries. | `invalid-shape` |
| 5 | The `id` of each scenario and each entry of `first`, `includes` and `excludes` is a full match of the ID grammar (N-4). | `invalid-id` |
| 6 | No two scenarios have the same ID. | `duplicate-id` |
| 7 | The file has 100 scenarios maximum. | `too-many-items` |

The subject of check 6 has the kind `scenario`. It is the smallest ID in byte order that occurs two times (C-8).

**K-5.** The checks of K-4 do not read a graph. Thus a scenario can name an outcome or a step that one version does not declare. V-8 gives the checks of a scenario against a version. Vazhi MUST NOT check an expectation against a graph: a step that a version does not declare is not in its list.

**K-6.** The states of a scenario file are synthetic. The application MUST make sure that no state of a real user goes into a scenario file.

Example: a scenario file with one scenario. The state has no fact, and the owner expects the first step `ask-address`.

```json
{
  "vazhi": "scenarios/1",
  "scenarios": [
    {"id": "no-fact", "state": {"met": [], "ruled_out": []}, "expect": {"first": ["ask-address"]}}
  ]
}
```

Example: a scenario with `"expect": {"first": ["ask-address", "ask-identity"]}` is refused with `invalid-shape`, because `first` has two entries. A scenario file with two scenarios with the ID `no-fact` is refused with `duplicate-id`, with the subject `{"kind": "scenario", "id": "no-fact"}`.

## 15. Comparison of two versions

A version is a pair of a graph file and its table file. The operation `compare` tells the owner which values changed, if a change is structural, and which lists changed. It does not decide on a version. The application or its workflow decides.

**V-1.** The operation `compare` takes the bytes of five inputs: `graph_a` and `table_a`, the files of version A, `graph_b` and `table_b`, the files of version B, and optionally `scenarios`, a scenario file (K-1). Version A is the earlier version, and version B is the new version.

**V-2.** Vazhi MUST do the checks of `compare` in this order. First it does the file checks of C-6 on `graph_a` and `table_a`, then on `graph_b` and `table_b`. Then it does the checks of K-4 on `scenarios`, if the call has this input. Then it does the check of the work limit (V-13). A refusal for a fault in a file of a version MUST have the name of that input, for example `table_b`, as its input (X-3).

**V-3.** An outcome or a step is common when the two graphs declare its ID. A comparison MUST compare only the content of the files, not their bytes. The order of the entries in an array (F-6), the white space, the form of a decimal and the marker of a graph file MUST NOT give a change. Two decimals are equal when their values are equal (N-2). Two files with a different entry order give no change, although their digests are different (D-6).

**V-4.** The structure changes are the entries of this table. Vazhi MUST give one entry for each change and no other entry.

| Code | The entry is for | Member of the ID |
|---|---|---|
| `outcome-added` | An outcome that only graph B declares | `outcome` |
| `outcome-removed` | An outcome that only graph A declares | `outcome` |
| `needs-changed` | A common outcome whose groups are different | `outcome` |
| `step-added` | A step that only graph B declares | `step` |
| `step-removed` | A step that only graph A declares | `step` |
| `meets-changed` | A common step whose `meets` is different | `step` |
| `requires-changed` | A common step whose set of required outcomes is different | `step` |
| `actor-changed` | A common step whose actor is different. A step with an actor in one version and no actor in the other version also has this change. | `step` |

An entry MUST be an object with exactly two members: `code`, and the member of the ID that the table gives, with the ID.

**V-5.** The groups of a common outcome are equal in the two versions when each group of one version has an equal group in the other version, with the same count. Two groups are equal when they have the same kind, `all_of` or `any_of`, and the same set of IDs. No member `needs` and an empty `needs` array are equal. No member `requires` and an empty `requires` array are equal.

**V-6.** The value changes are the entries of this table. Vazhi MUST give one entry for each common outcome or common step whose value is different in the two versions, and no other entry.

| Code | Value | Member of the ID |
|---|---|---|
| `worth` | The worth (G-2) | `outcome` |
| `question-worth` | The question worth (G-2) | `outcome` |
| `focus-worth` | The focus worth (G-2) | `outcome` |
| `probability` | The base probability (T-2) | `outcome` |
| `cost` | The cost (G-6) | `step` |
| `success` | The success probability (T-3) | `step` |

An entry MUST be an object with the members `code`, the member of the ID, `a` and `b`, and no other member. `a` is the decimal of version A, and `b` is the decimal of version B, each as the file writes it. A value is different when one version has it and the other version does not have it, for example an outcome that is direct in one version and derived in the other version (G-3). Then the entry MUST NOT have the member of the version with no value.

**V-7.** The warning changes are the warnings of C-12 that the `check` of only one version gives. An entry MUST be an object with the member `version`, which is `a` or `b`, the version that has the warning, then the members of the warning entry, as in X-2. Two warnings are equal when each member is equal. Thus a different `below` gives one entry for each version.

**V-8.** For each scenario and each version, vazhi MUST check the scenario against the graph of the version as a `rank` request: the checks 2 to 5 of S-3, then the checks of U-6, U-15, U-7 and U-8, in this order. If each check passes, vazhi MUST calculate the list of the scenario for that version, as R-6 and R-7 say. The result of one version for one scenario is an object:

- If each check passes, it has exactly the members `status`, which is `ok`, `list` (R-12), and `expect` only when the scenario has the member `expect`. `expect` MUST be an object with one member for each member of the `expect` of the scenario, with the same name. Its value is `passed` or `failed` (K-3).
- If a check fails, it has exactly the members `status`, which is `refused`, `reason`, the reason code of the check, and `subject` when X-9 marks that code with "subject". It has no `input` and no `list`. A refusal of one version does not change the result of the other version, and it does not change the status of `compare`.

**V-9.** The list changes of a scenario are the codes of this table. They compare list A, the list of version A, with list B, the list of version B. A common entry is an entry whose step is in the two lists.

| Code | The scenario has this change when |
|---|---|
| `entered` | List B has an entry whose step is not in list A. |
| `first-changed` | The first entries of the two lists have different steps, or one list is empty and the other list is not empty. |
| `left` | List A has an entry whose step is not in list B. |
| `reordered` | The common entries are not in the same order in the two lists. |
| `rescored` | The common entries are in the same order in the two lists, and one common entry has a different `score` (R-9) in the two lists. |

**V-10.** A scenario result MUST be an object with the members `id`, the ID of the scenario, `a`, the result of version A (V-8), and `b`, the result of version B. It MUST have the member `changes` only when the two results have the status `ok`. `changes` MUST be an array with each code of V-9 that applies, in byte order. An empty array is no change.

**V-11.** If each check of V-2 passes, the result of `compare` MUST be `ok` with these members and no other:

| Member | Value |
|---|---|
| `status` | `ok` |
| `class` | `none` when `structure` and `values` are empty arrays, `values` when only `structure` is an empty array, and `structure` in each other case |
| `a` | An object with exactly the members `graph` and `table`: the digests of the files of version A (D-6) |
| `b` | The same object for version B |
| `structure` | The structure changes (V-4) |
| `values` | The value changes (V-6) |
| `warning_changes` | The warning changes (V-7) |
| `scenarios` | One scenario result for each scenario (V-10), or an empty array when the call has no scenario file |

**V-12.** The entries of `structure` and of `values` MUST be in the byte order of their codes. Entries with the same code MUST be in the byte order of their IDs. The entries of `warning_changes` MUST be in the order of `version`, then of `code`, then of `outcome`, each in byte order. The entries of `scenarios` MUST be in the byte order of their IDs.

**V-13.** The work of a `compare` call is S × (A² + B²). S is the number of scenarios in the scenario file, A is the number of outcomes in `graph_a`, and B is the number of outcomes in `graph_b`. Without the input `scenarios`, S is 0. The work MUST be 10,000,000 maximum. If it is larger, the result MUST be a refusal with the reason code `work-limit-exceeded` and the input `scenarios`, and with no subject. Vazhi MUST do this check before it checks a scenario against a version (V-8) and before it calculates a list. Each scenario counts in S, also a scenario that V-8 refuses.

Example: the two graphs have 1000 outcomes each. The work of 5 scenarios is 5 × (1000² + 1000²) = 10,000,000, so the call is valid. The work of 6 scenarios is 12,000,000, so vazhi refuses the call. The caller then gives the scenarios in two calls.

Note: the limit is a count and not a time. Thus the same inputs give the same result on each platform. Two graphs at the limit of C-10 have the work 2 × 1024² = 2,097,152 for each scenario. Thus 4 scenarios are valid for each pair of valid versions. With 100 scenarios, two graphs of 223 outcomes each are valid.

Note: a warning change, a structure change and a value change come only from the files. Thus a change of a list of a scenario with no structure change and no value change cannot occur, and `class` reads only `structure` and `values`.

Note: `compare` gives no receipt. It is not a decision of a turn. The digests in `a` and `b` name the versions of the result.

### Example: compare

Version A is fixture A and its table. Version B has the same graph file, and its table has the base probability `0.9` for `address-shown`, in place of `0.5`. The scenario file is the example of section 14.

Version A gives the list of the example in section 10: `ask-address` (`1.960000`), then `ask-identity` (`0.710000`). The calculation for version B:

- P(`card-issued`) = 0.9 × 0.8 × 0.9 = 0.648. EW = 10 × 0.648 = 6.48.
- With `identity-shown` met, P(`card-issued`) = 0.9 × 1 × 0.9 = 0.81 and EW = 8.1. The gain is 8.1 - 6.48 = 1.62. The score of `ask-identity` is 0.9 × 1.62 - 0.1 = 1.358.
- With `address-shown` met, P(`card-issued`) = 0.9 × 0.8 × 1 = 0.72 and EW = 7.2. The gain is 7.2 - 6.48 = 0.72. The score of `ask-address` is 0.6 × 0.72 - 0.2 = 0.232.
- Version B gives `ask-identity` (`1.358000`), then `ask-address` (`0.232000`).

The result, with the digests cut:

```json
{
  "status": "ok",
  "class": "values",
  "a": {"graph": "sha256:...", "table": "sha256:..."},
  "b": {"graph": "sha256:...", "table": "sha256:..."},
  "structure": [],
  "values": [{"code": "probability", "outcome": "address-shown", "a": "0.5", "b": "0.9"}],
  "warning_changes": [],
  "scenarios": [
    {
      "id": "no-fact",
      "a": {"status": "ok", "list": [
        {"step": "ask-address", "meets": "address-shown", "actor": "member", "score": "1.960000"},
        {"step": "ask-identity", "meets": "identity-shown", "score": "0.710000"}],
        "expect": {"first": "passed"}},
      "b": {"status": "ok", "list": [
        {"step": "ask-identity", "meets": "identity-shown", "score": "1.358000"},
        {"step": "ask-address", "meets": "address-shown", "actor": "member", "score": "0.232000"}],
        "expect": {"first": "failed"}},
      "changes": ["first-changed", "reordered"]
    }
  ]
}
```

The first step changed, and the two common entries have a new order. The expectation passes for version A and fails for version B.

Example: version A is fixture A and its table, and version B is the same two files with the entries of each array in a different order. The digests are different. `class` is `none`, and `structure`, `values` and `warning_changes` are empty arrays.

Example: version B does not declare `identity-shown`. A scenario with `identity-shown` in `met` gives the result `{"status": "refused", "reason": "unknown-outcome", "subject": {"kind": "outcome", "id": "identity-shown"}}` for version B. The scenario result has no member `changes`.


## 16. Version record

**W-1.** A version record MUST be a file of F-1 to F-4 with marker `version/1`. Its members MUST be `vazhi`, `rule`, `graph`, `table`, `reason`, `evidence`, and optionally `base`, `author`, `date`, `summary`, `notes`, `scenarios`, `map`. It MUST NOT have other members. `rule` MUST be a string. `graph`, `table` and `base` MUST be digests of D-9. If present, `author`, `date` and `summary` MUST be strings. The first version has no `base`. The value of `base` is the digest of an earlier version record. The record ID is the digest of the exact record bytes (D-6).

**W-2.** `reason` MUST be one code from `research`, `observation`, `report`, `operation`, `correction`. `evidence` MUST be an array of objects, each with exactly `kind` and `digest`. `kind` MUST be one of `survey`, `observation`, `comparison`, `report`, `test`. `digest` MUST be a digest of D-9. Vazhi does not read evidence bytes. A record does not approve a version. The application owns its selection, acceptance, and retention.

**W-3.** `check-version` MUST do the checks of C-6 first. It then MUST check the record in this order, with input `request` for a refusal: maximum size (C-10, `file-too-large`), strict JSON (F-1, F-2, F-4, `invalid-json`), marker (`unknown-format`), shape and scalar forms of W-1, W-2 and W-6 (`invalid-version`), supported rule (`unknown-rule`), graph digest equality (`graph-mismatch`), table digest equality (`table-mismatch`). Supported rules are `1` and `2` (D-4). After these checks, it MUST do the checks of W-8. The check compares the given files with the record. It does not search for a file, and it does not read evidence. A source outside the core resolves the base when requested.

**W-4.** The `ok` result of `check-version` MUST have exactly `status`, `warnings` of C-12, `version`, the digest of the exact bytes of the checked record, and `absent` (W-8). No member changes the ranked list or the receipt.

**W-5.** The reference source outside the core provides three reads. `select` takes an opaque caller selector and returns the checked record ID and exact bytes. `files` takes a record digest and returns its exact record, graph and table bytes, and the files of W-9. `base` takes a record digest, and returns the checked base record when the member is present, or `no-base` when absent. The source MUST check the exact digest of every record and object it reads. Its folder layout is `records/<hex>.json` and `objects/<hex>`, with `<hex>` the 64 lowercase hex digits of D-9. A missing file gives `version-file-missing`; a digest fault gives `version-file-mismatch`; an invalid digest, record or selector gives `invalid-version`. These are source errors and are not core reason codes. The source MUST NOT make a network read or infer approval. The application MUST provide the selector mapping. The application MUST decide which version it accepts.

**W-6.** A version record can name more files of the version. `notes` MUST be an array of 16 entries maximum. Each entry MUST be an object with exactly `role`, a full match of the ID grammar (N-4), and `digest`, the digest (D-9) of a notes file (L-1). Two entries MUST NOT have the same role. The application gives each role its meaning. `scenarios` MUST be the digest of a scenario file (K-1). `map` MUST be the digest of a change map (M-1) from the graph of the base version to the graph of this version. A record with `map` MUST have `base`.

**W-7.** A call of `check-version` can have these more inputs. Each one is optional.

| Input | Content |
|---|---|
| `notes_files` | One notes file or more, each with its role |
| `scenarios` | The bytes of the scenario file |
| `base` | The bytes of the base version record |
| `base_graph` | The bytes of the graph file of the base version |
| `map` | The bytes of the change map |

**W-8.** After the checks of W-3, `check-version` MUST do the checks of this table on the given files. The order is the order of the table. The notes files are in the byte order of their roles. For each file, the checks go from left to right, and the first check that fails gives the refusal.

| Input | Named, if not `unnamed-file` | Needs, if not `missing-file` | Digest, if not `file-mismatch` | Checks of the file |
|---|---|---|---|---|
| `notes_files` | `notes` has the role. | | The digest of the entry | The checks of L-6 on a notes file, with the pair |
| `scenarios` | The record has `scenarios`. | | `scenarios` | The checks of K-4 |
| `base` | The record has `base`. | | `base` | The checks of W-3 on a record, without the rule and the digests of the pair |
| `base_graph` | | The input `base` | The member `graph` of the base record | The checks 1 to 13 of C-9 |
| `map` | The record has `map`. | The inputs `base` and `base_graph` | `map` | The checks of M-4 on a change map, with the base graph as graph A and the graph of the pair as graph B |

A refusal MUST have the name of the input in this table, also when a different operation gives the file a different name. A file that the record names and that the call does not have is not a fault. The member `absent` of the result MUST have one entry for each such file and no other entry. An entry MUST be an object with `input`, the name of the input, and `digest`, the digest of the record. An entry for a notes file MUST also have `role`. The order of the entries MUST be the order of the table. If the call has each file that the record names, `absent` MUST be an empty array.

Note: an `ok` result with entries in `absent` says nothing about those files. An application that accepts a version can require an empty `absent`. An application at run time can have only the files that it uses.

Note: K-4 does not read a graph. A scenario can name an ID that the pair does not declare, because one scenario file can apply to two versions (K-5). `compare` shows such a scenario (V-8).

Note: the base rule version is not checked, because the check does no calculation with the base.

**W-9.** The source of W-5 MUST also read each file of W-6 that its folder has. The notes files, the scenario file, the change map and the base graph are in `objects`, and the base record is in `records`. `files` MUST return these files, and the member `absent` of W-8 for the files that the folder does not have. If the folder has the change map, but not the base record or the base graph, the source MUST give `version-file-missing`. The source MUST check all files that it returns with `check-version`. A folder with only the record, the pair and the files that a run time reads is thus a correct bundle.

Note: the version can change between `rank` and `suggest`. Then `suggest` refuses the receipt of the earlier pair with `graph-mismatch` or `table-mismatch` (U-12), and the application calls `rank` again. A receipt of the earlier version passes `replay` with the files that the source gives for that version.

Example: version 2 of the library desk names a labels file with the role `labels` and a change map from version 1. A device has a folder with the record, the pair and the labels file. `files` gives them, and `absent` has the base record and the change map:

```json
[
  {"input": "base", "digest": "sha256:..."},
  {"input": "map", "digest": "sha256:..."}
]
```

## 17. Observation records and aggregates

**O-1.** `aggregate` MUST take a request with exactly `vazhi` (`observations/1`), `rule`, `graph`, `table` and `records` (an array). The version key is `rule`, `graph`, `table`, as in W-1. Each record MUST have `vazhi` (`observation/1`), the same version key, `kind` and the members of its kind below. The record MUST NOT have other members, including state, focus, person or device ID, receipt ID, evidence bytes, time or free text. The application decides which evidence it can disclose and when a record is permitted. Identical records count twice. No record implies that a model suggestion was done or that an outcome was admitted.

**O-2.** A `response` MUST have `possible`, `list`, `suggested`, `offered` and no other kind-specific members. Each is an array of declared step IDs without duplicates. `possible` and `offered` are in byte order. `list` and `offered` are subsets of `possible`. The array `suggested` is empty or one member of `list`. A response has a count only after the application gives the response. The application MUST count a response event only once per response, independently of the number of `rank` calls. The application MUST give the possible and available steps of R-3 and U-7. Each response increments `responses`; an empty list increments `empty-lists`. Each step member increments its respective count (`possible`, `listed`, `suggested`, `offered`), and each list step increments its position count (one-based integer string).

**O-3.** A `step` MUST have a declared step ID `step`, `position` (`unlisted` or a nonzero integer string no larger than 1024), `offered` (`yes` or `no`), and `result` (`met` or `not-met`). Optional `cost` is a nonnegative decimal of N-2. The application MUST supply action and outcome evidence after the action occurred and it admitted or refused the fact. The application MUST omit an event whose result or position is not known. Each event increments `done`, and `successful` only for `met`. A present cost increments `cost-known` and adds its exact number of millionths to `cost-millionths`. These four counts go to both the step total and one action cell (`listed-offered`, `listed-not-offered`, `unlisted-offered`, `unlisted-not-offered`).

**O-4.** An `end` MUST have a declared outcome ID `outcome`, `result` (`met` or `not-met`) and `needs`, an array of exactly one entry per distinct immediate need ID in byte order, each with exactly `outcome` and `result` (`met` or `not-met`). It increments `ended`, `met` when the result is met, `all-needs-met` when each all-of group has each need met and each any-of group has a met need, and `need-met` for each met need. An outcome without groups has all needs met. A `question` MUST have `answer`, an array of zero or one declared outcome with question worth. The zero case increments the question count `none`.

**O-5.** A `refusal` MUST have `operation` (a name in C-1), `reason` (one code of X-9), `subject_status` (`none`, `withheld`, `declared`). A code with a subject of X-9 has `withheld` or `declared`; other codes have `none`. Only `declared` has `subject` in the form X-4 with a declared step or outcome ID. The subject kind MUST agree with the reason. For `unknown-step`, `step-not-possible`, `not-in-list`, `not-best` and `removed-step`, the kind is `step`. For `unknown-outcome`, `cycle`, `unfolded-size-exceeded`, `question-worth-no-path`, `focus-worth-no-path`, `state-conflict`, `not-an-answer-outcome`, `not-a-focus-outcome`, `absent-value` and `worth-present`, it is `outcome`. For `duplicate-id`, `unknown-table-id`, `missing-probability`, `outside-range`, `still-declared` and `missing-entry`, it is `step` or `outcome`. The application MUST withhold an unknown or disallowed subject. Each refusal increments the count for its tuple of operation, reason, status and, for a declared subject, kind and ID. Before these checks, each observation operation MUST check the pair (C-6), then the request size and JSON (C-13), then its top marker or closed shape, then the version rule and digests, then each record or count in input order. An unknown top marker gives `unknown-format`, a bad shape `invalid-observation`, `invalid-aggregate` or `invalid-aggregate-view` for the input of that operation, an unsupported rule `unknown-rule`, a pair digest mismatch `graph-mismatch` or `table-mismatch`, a member version key mismatch `aggregate-version-mismatch`. The first fault gives a refusal with input `request` and no partial result.

**O-6.** A full aggregate MUST have exactly `vazhi` (`aggregate/1`), `rule`, `graph`, `table`, `counts`. `counts` is an array of objects with exactly `key` and `count`. `key` is an array of strings from the table below, and `count` is a strictly positive integer string without leading zeros. The array is in byte order of its keys (compare each string, shorter prefix first), without duplicate keys. An absent valid key has count zero. These sparse counts preserve the zero counts of all declared steps and outcomes without adding unnecessary bytes. The implementation MUST calculate counts as exact integers. The result has `status`, `warnings` of C-12 and `aggregate`. If the result is larger than 1,048,576 bytes (C-10), give `file-too-large` with input `request`.

| Key | Count |
|---|---|
| `["version", metric]` | `responses` or `empty-lists` |
| `["step", step, metric]` | `possible`, `listed`, `suggested`, `offered`, `done`, `successful`, `cost-known`, `cost-millionths` |
| `["position", step, position]` | List position count (O-2) |
| `["action", step, cell, metric]` | Action cell and its four counts (O-3) |
| `["outcome", outcome, metric]` | `ended`, `met`, `all-needs-met` |
| `["need-met", outcome, need]` | Immediate met need count |
| `["question"]` or `["question", answer]` | No answer, or a declared question outcome |
| `["refusal", operation, reason, subject_status]` or `["refusal", operation, reason, "declared", kind, id]` | Refusal count (O-5) |

**O-7.** `add-aggregates` MUST take exactly `a` and `b` of the full `aggregate/1` form. Their version keys MUST agree with the checked pair and each other. Unknown, unsorted, duplicate or invalid keys or counts, or a view marker, give `invalid-aggregate`. Check the empty-list count against responses; listed, possible, suggested, offered against responses and their subset relations; the sum of positions against listed; the step action totals against the sum of their cells; successful and cost-known against done; cost-millionths against the maximum cost (N-2) times cost-known; met, all-needs-met and need-met against ended. Each lower count MUST be no larger than its upper count, each total MUST equal its sum. A failure gives `invalid-aggregate`. The operation MUST add each corresponding count, omit zero counts and produce the O-6 result. It has no order dependence. The input and output byte limits of C-10 and O-6 apply, so a call with too many distinct keys can refuse.

**O-8.** `aggregate-view` MUST take exactly `aggregate` (a full checked aggregate, O-7), `breakdown` (`step-by-offer` or `step-by-result`), `minimum_release` (positive integer string) and `distinct` (an array). For each declared step the `distinct` array MUST contain exactly two entries with `step`, `cell`, `count`, where `cell` is `offered` or `not-offered` for the first breakdown, `met` or `not-met` for the second. Each count is a nonnegative integer string no larger than the event count for that step and cell. An invalid or missing entry gives `invalid-aggregate-view`. The event count sums the relevant action cells or the successful counts and the difference between done and successful. For each cell, give its event count as a string only when both the event count and the distinct count are at least `minimum_release`; otherwise give `small`. The result MUST have exactly `status`, `warnings` of C-12 and `view`, with `vazhi` (`aggregate-view/1`), the version key, `breakdown`, and `cells` (entries with `step`, `cell`, `count`, ordered by step and cell byte order). There are no totals, rates, cost sums or distinct counts in the view. The application MUST supply distinct-person or device-profile counts without identifiers. The application MUST permit at most one disjoint breakdown for each population and fixed period. The application MUST prevent releases for overlapping populations. The application MUST NOT release complements or totals that permit subtraction. The application MUST NOT release repeated views that permit subtraction. A view is not an input to addition. The caller owns its release policy; the aggregate cannot prove the distinct counts or prevent reidentification.

Example: a minimum does not prevent a subtraction. 100 persons used the library desk, and 63 of them reserved a book. A second result for 99 of these persons gives 62. Each count is above a minimum of 10. But 63 - 62 = 1, so the two results show that the one other person reserved a book. Thus the application releases results only for populations that do not overlap.

**O-9.** `check-export` MUST take a record with exactly `vazhi` (`export/1`), version key, `policy`, `list`, `suggested`, `unavailable`, optional `answer`. It checks the pair, size, JSON, marker, closed shape, rule and digests in the order of O-5. `list` has R-12 entries with unique declared steps, matching `meets` and `actor`, nonincreasing valid D-9 scores, and no unavailable step. `unavailable` is a declared ID set in byte order; optional `answer` is a declared answer outcome. A shape or consistency fault gives `invalid-export`. The suggestion MUST pass U-10 for the supplied list and policy. Success gives `ok` with warnings of C-12. An export has no state, focus, person ID or other members. The caller decides whether answer, list and scores may be disclosed. An export cannot pass `replay` (Y-2). The check proves consistency of the record, not correctness of the ranking without its state.

## 18. Explanation of a list

The result of `rank` does not say why a step is not in the list. The operation `explain` gives the result of `rank` and, for each step and each outcome, the values that decide it. An application can call `explain` in place of `rank`. A person can use it to correct a graph.

**E-1.** The operation `explain` takes the same inputs as `rank` (R-10, U-5). Vazhi MUST do the checks of `rank` in the order of U-9. If a check fails, the result MUST be the refusal that `rank` gives for the same inputs.

**E-2.** If each check passes, the result of `explain` MUST be `ok` with these members and no other: `status`, `warnings`, `list`, `summary`, `receipt`, `steps` and `outcomes`. The first five members MUST be equal to the members of the result of `rank` for the same inputs (R-11). Thus the calculation has a receipt (D-1), and `suggest` and `replay` accept that receipt.

**E-3.** `steps` MUST be an array with one entry for each step of the graph, in the byte order of the step IDs. An entry MUST be an object with these members and no other:

| Member | Value | Present |
|---|---|---|
| `step` | The step ID | Always |
| `meets` | The ID of its outcome | Always |
| `actor` | The actor of the step | Only when the step declares an actor |
| `status` | One status of E-4 | Always |
| `requires_not_met` | The required outcomes of the step that are not met, an array of outcome IDs in byte order | Only with the status `requires-not-met` |
| `gain` | The gain of its outcome (R-4), in the form of R-9 | Only for a possible step (R-3) |
| `score` | The score of the step (R-5), in the form of R-9 | Only for a possible step (R-3) |

**E-4.** The status of a step MUST be the first status of this table whose condition is true. The status set is closed.

| Order | Status | Condition |
|---|---|---|
| 1 | `outcome-met` | The outcome of the step is met. |
| 2 | `outcome-ruled-out` | The outcome of the step is ruled out. |
| 3 | `requires-not-met` | One or more outcomes in `requires` of the step are not met. |
| 4 | `unavailable` | The request names the step as unavailable (U-7). |
| 5 | `no-gain` | The gain of its outcome is 0 or less. |
| 6 | `no-success` | The success probability of the step is 0. |
| 7 | `listed` | Each other step. |

Note: a step is possible (R-3) when its status is not one of the first three. The conditions 3 to 6 are the opposites of the conditions of R-6. Thus the steps with the status `listed` are the steps of `list`.

**E-5.** Each condition of E-4 and each order MUST use the exact values, not the strings of R-9. Thus a step with the status `listed` can have the `gain` `0.000000`, when its exact gain is larger than 0 and rounds to 0.

**E-6.** `outcomes` MUST be an array with one entry for each outcome of the graph, in the byte order of the outcome IDs. An entry MUST be an object with these members and no other:

| Member | Value | Present |
|---|---|---|
| `outcome` | The outcome ID | Always |
| `state` | `met` or `ruled-out` when the state has the outcome in that set, and `open` in each other case | Always |
| `probability` | P(o) (P-1), in the form of R-9 | Always |
| `gain` | The gain of the outcome (R-4), in the form of R-9 | Only with the state `open` |
| `needs_met` | `true` or `false` (E-7) | Always |

**E-7.** `needs_met` MUST be `true` when each all-of group of the outcome has only met outcomes, and each any-of group has one met outcome or more. In each other case, it MUST be `false`. For an outcome with no group, it is `true`. The value reads only the set `met` of the state and the groups of the outcome. It does not read the state of the outcome itself or the needs of a need. It is a report and not a fact: vazhi does not admit the outcome (S-4), and the value changes no probability, no score and no list.

Note: `explain` adds no clause that changes a list. Thus the rule version does not change (D-4).

### Example: explain

The graph is fixture A with the step `issue-card`. This step meets `card-issued`, requires `identity-shown` and `address-shown`, and has the actor `librarian`, the cost 0.5 and the success probability 0.8. `identity-shown` is met.

- P(`card-issued`) = 0.9 × 1 × 0.5 = 0.45, and EW = 4.5.
- With `address-shown` met, EW = 9. The gain is 4.5. The score of `ask-address` is 0.6 × 4.5 - 0.2 = 2.5.
- With `card-issued` met, EW = 10. The gain is 5.5.
- `ask-identity` has the status `outcome-met`. `issue-card` waits for `address-shown`.
- The all-of group of `card-issued` has one outcome that is not met, so its `needs_met` is `false`. The two other outcomes have no group.

The members `steps` and `outcomes` of the result:

```json
{
  "steps": [
    {"step": "ask-address", "meets": "address-shown", "actor": "member", "status": "listed", "gain": "4.500000", "score": "2.500000"},
    {"step": "ask-identity", "meets": "identity-shown", "status": "outcome-met"},
    {"step": "issue-card", "meets": "card-issued", "actor": "librarian", "status": "requires-not-met", "requires_not_met": ["address-shown"]}
  ],
  "outcomes": [
    {"outcome": "address-shown", "state": "open", "probability": "0.500000", "gain": "4.500000", "needs_met": true},
    {"outcome": "card-issued", "state": "open", "probability": "0.450000", "gain": "5.500000", "needs_met": false},
    {"outcome": "identity-shown", "state": "met", "probability": "1.000000", "needs_met": true}
  ]
}
```

Example: fixture E with no fact. `newsletter-joined` has no path to a direct outcome, so its gain is 0. `ask-newsletter` has the status `no-gain`, with the gain `0.000000` and the score 0.9 × 0 - 0.1 = `-0.100000`. `ask-hardship` also has the status `no-gain`, with the gain `-0.540000`.

Example: `card-issued` is ruled out, and the request names `issue-card` as unavailable. Three conditions are true for `issue-card`, and its status is `outcome-ruled-out`, because that condition comes first.

## 19. Notes file

A worth and a probability are estimates of the owner. A notes file says where each value comes from. It can also hold texts and names for the outcomes and the steps, which an application uses. The owner keeps it beside the graph file and the table file. The operation `check-notes` compares it with the two files.

**L-1.** A notes file is a file of section 4. The rules F-1 to F-4 and F-6 apply to it. Its marker MUST be the string `notes/1`. Its top object MUST have the member `vazhi`. It MAY have the members `values`, an array of value notes (L-2), `worth_unknown`, an array of outcome IDs (L-3), and `labels`, an array of label entries (L-4). It MUST NOT have another member. Each array MAY be empty. Thus one file can have only value notes, and a second file can have only labels.

**L-2.** A value note is an object that names one value of the graph file or of the table file. It MUST have the member `outcome` or the member `step`, an ID, and not the two. It MUST have the member `code`, a code of V-6. With `outcome`, the code MUST be `worth`, `question-worth`, `focus-worth` or `probability`. With `step`, the code MUST be `cost` or `success`. It MUST have the member `basis`, which is `measured`, `estimate` or `assumption`. It MAY have the members `source`, `author` and `why`, three strings, `date`, a date (L-5), and `range`. `range` MUST be an object with exactly the members `low` and `high`, two decimals in the range of N-3 for the named value. A value note MUST NOT have another member. It does not hold a copy of the value.

**L-3.** An outcome ID in `worth_unknown` says that the owner does not know the worth of the outcome yet. The outcome MUST NOT have a worth in the graph file. The mark changes no calculation, and vazhi uses no value in place of the worth.

**L-4.** A label entry MUST be an object with exactly two members: `outcome` or `step`, an ID, and `strings`, an object. Each member name of `strings` is a label name, and it MUST be a full match of the ID grammar (N-4). Each value of `strings` MUST be a string. The application sets the label names and gives each string its meaning. Vazhi MUST NOT copy a value of `strings`, a `source`, an `author` or a `why` into a result.

**L-5.** A date MUST be a string with the form `YYYY-MM-DD`: 4 digits, a hyphen, 2 digits, a hyphen and 2 digits. It MUST be a day of the Gregorian calendar from `0001-01-01` to `9999-12-31`. The byte order of two dates is their order in time.

**L-6.** The operation `check-notes` takes the bytes of the graph file, of the table file and of a notes file, and optionally a request. Vazhi MUST first do the file checks of C-6. Then it MUST do these checks on the notes file, in this order. A refusal for a fault in a notes file MUST have the input `notes`.

| Order | Check | Reason code |
|---|---|---|
| 1 | The file has 1,048,576 bytes maximum. | `file-too-large` |
| 2 | The file is strict JSON (F-1), no object has one member name two times (F-2), and the nesting depth is 8 maximum (F-4). | `invalid-json` |
| 3 | The top value is an object, and its member `vazhi` is the string `notes/1`. | `unknown-format` |
| 4 | The shape is correct (L-1 to L-4). These faults fail this check: an unknown member, a missing member, a value of a wrong type, an unknown `basis`, and a `code` that is not permitted for its `outcome` or `step`. | `invalid-shape` |
| 5 | Each `outcome`, each `step`, each entry of `worth_unknown` and each label name is a full match of the ID grammar (N-4). | `invalid-id` |
| 6 | Each `date` is a valid date (L-5). | `invalid-date` |
| 7 | Each `low` and each `high` is a valid decimal in the range of N-3 for its value. | `invalid-number` |
| 8 | No two value notes name the same value. `worth_unknown` has no ID two times. No two label entries have the same outcome or the same step. | `duplicate-id` |
| 9 | The graph declares each outcome ID of the file. | `unknown-outcome` |
| 10 | The graph declares each step ID of the file. | `unknown-step` |
| 11 | Each value note names a value that the outcome has in the graph file. An outcome can have no worth, no question worth or no focus worth. | `absent-value` |
| 12 | No outcome in `worth_unknown` has a worth. | `worth-present` |
| 13 | Each value with a `range` is equal to `low`, equal to `high` or between the two. | `outside-range` |

The subject of the checks 8 to 13 is the outcome or the step that fails the check (C-8). If `low` is larger than `high`, no value is in the range, so check 13 fails.

**L-7.** The request of `check-notes` is optional. If the call has it, it MUST be an object. It MAY have the members `before`, a string, and `required_labels`, an array of strings. It MUST NOT have another member. After the checks of L-6, vazhi MUST do the checks of C-13 on the request, and then these checks in this order, with the input `request`:

| Order | Check | Reason code |
|---|---|---|
| 1 | Each entry of `required_labels` is a full match of the ID grammar (N-4). | `invalid-id` |
| 2 | `before` is a valid date (L-5). | `invalid-date` |
| 3 | `required_labels` has no name two times. The subject has the kind `label`. | `duplicate-id` |
| 4 | `required_labels` has 32 names maximum. | `too-many-items` |

**L-8.** If each check passes, the result of `check-notes` MUST be `ok` with exactly the members `status`, `warnings` and `report`. `warnings` MUST be equal to the member `warnings` of the result of `check` for the same graph file and table file. `report` MUST be an object with these members and no other:

| Member | Entries | Present |
|---|---|---|
| `missing` | Each value of the graph file and of the table file that no value note names | Always |
| `assumptions` | Each value whose note has the basis `assumption` | Always |
| `worth_unknown` | Each outcome in `worth_unknown` of the notes file | Always |
| `old` | Each value whose note has a `date` that is earlier than `before`. A note with no date is not old. | Only when the request has `before` |
| `missing_labels` | Each outcome and each step of the graph that does not have each label name of the request | Only when the request has `required_labels` |

An entry of `missing`, `assumptions` or `old` MUST be an object with exactly two members: `outcome` or `step`, the ID, and `code`, the code of the value (V-6). An entry of `worth_unknown` MUST be an object with exactly the member `outcome`. An entry of `missing_labels` MUST be an object with exactly two members: `outcome` or `step`, the ID, and `labels`, an array with each label name of the request that the ID does not have, in byte order. A label with an empty string is a label. In each array of `report`, the outcomes MUST come before the steps. Entries of one kind MUST be in the byte order of their IDs, and entries with the same ID MUST be in the byte order of their codes.

**L-9.** The report is not a refusal, and `check-notes` changes no file. No other operation takes a notes file. Thus a change of a notes file changes no digest of a graph file or a table file, no ranked list and no receipt, and the rule version (D-4) does not change.

Note: a value outside its range is a refusal of `check-notes` only. The note and the value do not agree, so one of the two is wrong, and the owner must correct it. The same graph file and table file still pass `check` and `rank`.

Note: a labels file for the run time can have no value note. Its report then has each value in `missing`. The application does not use that array for such a file.

Note: the limit of 32 label names keeps the report small. With 1024 outcomes, 1024 steps and 32 names, it has at most 65,536 names.

Example: the owner of fixture A writes this notes file.

```json
{
  "vazhi": "notes/1",
  "values": [
    {"outcome": "card-issued", "code": "worth", "basis": "estimate", "source": "desk survey", "date": "2026-11-30", "range": {"low": "8", "high": "12"}},
    {"step": "ask-address", "code": "success", "basis": "assumption"}
  ],
  "labels": [
    {"step": "ask-address", "strings": {"title": "Ask for a proof of address"}}
  ]
}
```

`card-issued` has the worth 10, which is between 8 and 12. The request is `{"before": "2026-12-01", "required_labels": ["title"]}`. The report has the success probability of `ask-address` in `assumptions` and the worth of `card-issued` in `old`. It has each outcome and the step `ask-identity` in `missing_labels`. Each other value is in `missing`.

## 20. Change map

A state names outcome IDs. After a new graph version changes an ID, vazhi refuses a stored state with the old ID (S-3). A change map is the declaration of the owner that says what each changed ID becomes. The operation `migrate` applies a change map to one state or to one step ID. Graph A is the old graph, and graph B is the new graph.

**M-1.** A change map is a file of section 4. The rules F-1 to F-4 and F-6 apply to it. Its marker MUST be the string `change-map/1`. Its top object MUST have exactly the members `vazhi`, `graph_a`, `graph_b`, `outcomes` and `steps`. `graph_a` and `graph_b` MUST be the digests (D-6) of the two graph files, in the form of D-9. `outcomes` is an array of outcome entries (M-2), and `steps` is an array of step entries (M-3). Each array MAY be empty. A change map has one direction. A return to graph A needs its own map.

**M-2.** An outcome entry MUST be an object with the members `kind` and `from`, and with the member `to` for the kinds that have it in this table. It MUST NOT have another member. `from` and `to` are arrays of outcome IDs with these numbers of IDs:

| `kind` | `from` | `to` | Effect on a fact of a `from` ID |
|---|---|---|---|
| `rename` | 1 | 1 | The fact moves to the `to` ID. The owner declares that the meaning is the same. |
| `split` | 1 | 2 or more | The fact does not move. Each `to` ID is a candidate. |
| `merge` | 2 or more | 1 | The fact does not move. The `to` ID is a candidate. |
| `changed-meaning` | 1 | No member | The fact does not stay. The same ID is a candidate. |
| `remove` | 1 | No member | The fact does not move. The result reports it as removed. |

**M-3.** A step entry MUST be an object with the members `kind` and `from`, and with the member `to` for the kind `rename`. It MUST NOT have another member. `kind` MUST be `rename` or `remove`. `from` and `to` are arrays with exactly 1 step ID.

**M-4.** The operation `migrate` takes the bytes of four inputs: `graph_a`, `graph_b`, `map`, a change map, and `request`. It takes no table file. Vazhi MUST do the checks in this order. First it does the checks 1 to 13 of C-9 on `graph_a`, then on `graph_b`. Then it does these checks on the change map. Then it does the checks of M-5. A refusal for a fault in an input MUST have the name of that input.

| Order | Check | Reason code |
|---|---|---|
| 1 | The file has 1,048,576 bytes maximum. | `file-too-large` |
| 2 | The file is strict JSON (F-1), no object has one member name two times (F-2), and the nesting depth is 8 maximum (F-4). | `invalid-json` |
| 3 | The top value is an object, and its member `vazhi` is the string `change-map/1`. | `unknown-format` |
| 4 | The shape is correct (M-1 to M-3). These faults fail this check: an unknown member, a missing member, a value of a wrong type, an unknown `kind`, a wrong number of IDs and a digest that does not have the form of D-9. | `invalid-shape` |
| 5 | Each ID of an entry is a full match of the ID grammar (N-4). | `invalid-id` |
| 6 | `graph_a` is the digest of the bytes of graph A, and `graph_b` is the digest of the bytes of graph B. | `graph-mismatch` |
| 7 | No ID is in `from` two times, in one entry or in two entries of one array. No `to` array has an ID two times. | `duplicate-id` |
| 8 | Graph A declares each outcome ID in `from`. Graph B declares each outcome ID in `to`, and each ID of a `changed-meaning` entry. | `unknown-outcome` |
| 9 | Graph A declares each step ID in `from`, and graph B declares each step ID in `to`. | `unknown-step` |
| 10 | Graph B does not declare an ID in `from` of an entry of a kind other than `changed-meaning`. | `still-declared` |
| 11 | Each outcome and each step that graph A declares and graph B does not declare is in `from` of an entry. | `missing-entry` |

The subject of the checks 7 to 11 is the outcome or the step that fails the check (C-8). The two arrays `outcomes` and `steps` have separate name spaces (N-5).

**M-5.** The request of `migrate` MUST be an object with exactly one member: `state`, a state of S-1, or `step`, a string. After the checks of C-13, vazhi MUST do these checks:

- With `state`, the checks 2 to 5 of S-3 with graph A. Then no ID of the result state is in `met` and in `ruled_out`. If not, the reason code is `state-conflict`, and the subject is the ID in graph B.
- With `step`, the string is a full match of the ID grammar (`invalid-id`), then graph A declares the step (`unknown-step`), then the step has no `remove` entry (`removed-step`).

**M-6.** With `state`, the result MUST be `ok` with exactly the members `status`, `state`, `candidates` and `removed`. Each fact of the request MUST have exactly one of these results:

- An ID with no entry stays in its set. An ID with a `rename` entry goes to the same set with its `to` ID. These facts are the result `state`, a state of S-1. An ID that two facts give to one set is in the set one time. The IDs of each set MUST be in byte order.
- An ID with a `split`, `merge` or `changed-meaning` entry gives candidates. `candidates` MUST have one entry for each pair of a candidate outcome and a set that one fact or more gives, and no other entry. An entry MUST be an object with exactly the members `outcome`, the ID in graph B, `set`, which is `met` or `ruled_out`, and `from`, an array of the IDs in graph A that give the candidate, in byte order.
- An ID with a `remove` entry gives one entry of `removed`, an object with exactly the members `outcome`, the ID in graph A, and `set`.

The entries of `candidates` and of `removed` MUST be in the byte order of `outcome`. For one outcome, `met` comes before `ruled_out`.

**M-7.** Vazhi MUST NOT put a candidate into the result `state`. The application admits a candidate or does not admit it (S-4). A candidate can have the same ID as a fact of the result state, because a second outcome kept that ID or got it by a `rename` entry.

**M-8.** With `step`, the result MUST be `ok` with exactly the members `status` and `step`. `step` is the `to` ID of the `rename` entry of the step. If the step has no entry, `step` is the same ID. The result does not say that the step is possible in a state. The application asks `act` or `rank` with graph B.

**M-9.** `migrate` changes no file, no state and no receipt. The application stores a result. A decision receipt of graph A still passes `replay` with the files of graph A, and the rule version (D-4) does not change. For a state that is two or more versions old, the application calls `migrate` one time for each change map, in sequence. It decides the candidates of one call before the next call.

Note: vazhi does not compare the content of an outcome or of a step that the two graphs declare. If the needs of an outcome changed and the map has no entry for it, its fact stays. `compare` gives each such change (V-4), and the owner decides if the outcome needs a `changed-meaning` entry.

Note: a change map is for a state and a step ID. The owner changes the IDs of a notes file (section 19) by hand. `check-notes` gives `unknown-outcome` or `unknown-step` for an old ID.

Example: graph A has the outcomes `card-issued`, `identity-shown` and `newsletter-joined`, and the step `ask-identity`. Graph B divides `identity-shown` into `name-shown` and `photo-shown`. It removes `newsletter-joined`, and the step has the new ID `ask-photo`. The digests are cut here.

```json
{
  "vazhi": "change-map/1",
  "graph_a": "sha256:...",
  "graph_b": "sha256:...",
  "outcomes": [
    {"kind": "split", "from": ["identity-shown"], "to": ["name-shown", "photo-shown"]},
    {"kind": "remove", "from": ["newsletter-joined"]}
  ],
  "steps": [
    {"kind": "rename", "from": ["ask-identity"], "to": ["ask-photo"]}
  ]
}
```

The request is `{"state": {"met": ["identity-shown", "newsletter-joined"], "ruled_out": []}}`. The result state has no fact:

```json
{
  "status": "ok",
  "state": {"met": [], "ruled_out": []},
  "candidates": [
    {"outcome": "name-shown", "set": "met", "from": ["identity-shown"]},
    {"outcome": "photo-shown", "set": "met", "from": ["identity-shown"]}
  ],
  "removed": [{"outcome": "newsletter-joined", "set": "met"}]
}
```

The request `{"step": "ask-identity"}` gives `{"status": "ok", "step": "ask-photo"}`.
