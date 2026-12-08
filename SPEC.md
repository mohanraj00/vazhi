# Vazhi specification

Status: draft. The [constitution](CONSTITUTION.md) has authority over this specification. This specification has authority over each implementation.

This document has the clauses for the outcome graph, the probability table and the operation `check`. The clauses for the ranking rule, the turn, the decision receipt and the replay are not yet in this document.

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
| `X` | Results and reason codes |

A paragraph that starts with "Example" or "Note" is not normative. The domain of each example is a library desk. Each expected value in an example comes from a calculation by hand with exact fractions.

In this specification, "vazhi" is an implementation of the core. "The owner" is the owner of the application. The owner writes the outcome graph and the probability table.

## 2. Results and reason codes

**X-1.** Each result of an operation MUST be one JSON object. Its member `status` MUST be `ok` or `refused`. The status set is closed.

**X-2.** A result with the status `ok` MUST have the member `warnings`, an array. Each entry MUST be an object with exactly two members: `code`, a warning code of X-10, and `outcome`, an outcome ID. The entries MUST be in the byte order (N-6) of their codes. Entries with the same code MUST be in the byte order of their outcome IDs.

**X-3.** A result with the status `refused` is a refusal. A refusal MUST have exactly one reason code of X-9, in the member `reason`. A refusal MUST have the member `input`, which names the input that has the fault: `graph` or `table`.

**X-4.** A refusal MUST have the member `subject` if X-9 marks its reason code with "subject". A refusal with a different reason code MUST NOT have this member. The subject MUST be an object with exactly two members: `kind`, which is `outcome` or `step`, and `id`.

**X-5.** The ID in a subject MUST be a full match of the ID grammar (N-4). Vazhi MUST NOT copy text that failed the ID grammar into a result. An ID that passed the grammar can be a subject, also when no file declares it.

**X-6.** A result MAY have the member `detail`, a string for a person. This text is not normative. A comparison of two results MUST ignore it.

**X-7.** A result MUST NOT have a member that this specification does not define for it.

**X-8.** An internal fault of an implementation is not a refusal. An implementation MUST NOT give a reason code of this specification to an internal fault.

**X-9.** A refusal MUST use a reason code of this table. The check order of C-6 selects the code when an input has two or more faults.

| Reason code | A refusal has this code when | Subject | Clauses |
|---|---|---|---|
| `file-too-large` | A file has more than 1,048,576 bytes. | | C-9, C-10 |
| `invalid-json` | A file is not strict JSON, has a nesting depth larger than 8, or has an object with one member name two times. A surrogate escape that is not in a pair is not strict JSON. | | F-1, F-2, F-4, C-9 |
| `unknown-format` | The top value of a file is not an object, or its member `vazhi` is not the marker of that input. | | F-5, C-9 |
| `invalid-shape` | A file has an unknown member, a missing member, a value of a wrong type, or a group that is not valid. | | F-3, G-1, G-2, G-4, G-6, T-1, T-2, T-3, C-9 |
| `invalid-id` | A string in the position of an ID is not a full match of the ID grammar. | | N-4, C-9 |
| `invalid-number` | A string in the position of a decimal is not a valid decimal, or its value is not in its range. | | N-2, N-3, C-9 |
| `duplicate-id` | Two outcomes or two steps of one file have the same ID, or one group or one `requires` array has an ID two times. | subject | G-1, G-4, G-6, T-1, C-9 |
| `too-many-items` | A file has more than 1024 outcomes or more than 1024 steps, or the graph has more than 4096 need entries. | | C-9, C-10 |
| `unknown-outcome` | A group, a `meets` member or a `requires` array has an outcome ID that the graph does not declare. | subject: the unknown ID | G-5, G-6, C-9 |
| `cycle` | An outcome is a need of itself, directly or through other outcomes. | subject | G-5, C-9 |
| `unfolded-size-exceeded` | The unfolded size of an outcome is larger than 1000. | subject | G-11, C-9, C-10 |
| `question-worth-no-path` | A derived outcome has a question worth and no path to a direct outcome. | subject | G-12, C-9 |
| `unknown-table-id` | The table has an ID that the graph does not declare. | subject | T-4, C-9 |
| `missing-probability` | The graph declares an outcome or a step that has no entry in the table. | subject | T-4, T-5, C-9 |

**X-10.** A warning MUST use a warning code of this table.

| Warning code | An `ok` result has this warning for | Clause |
|---|---|---|
| `no-direct-path` | A derived outcome with no question worth and no path to a direct outcome. | C-12 |
| `shared-need` | An outcome with two need entries that have one outcome or more in common. | G-13, C-12 |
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

**N-3.** Each worth, question worth, cost and probability MUST be a decimal in its range:

| Decimal | Range |
|---|---|
| Worth | Negative, zero or positive |
| Question worth | Larger than 0 |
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

**F-5.** The top value of a file MUST be an object. Its member `vazhi` is the marker of the input. The marker MUST be the string `graph/1` in a graph file and the string `table/1` in a table file.

**F-6.** The order of the entries in an array of a file has no meaning. Two files that are different only in this order MUST give the same result, with the same reason code and the same subject.

Note: a JSON number goes through a binary float in many parsers, and a `null` or a boolean has a different effect in each language. Thus each number is a string, and F-3 permits no other scalar type.

Note: a surrogate that is not in a pair is not a Unicode scalar value. The JSON readers of different languages give different strings for it. A pair is correct JSON, and a strict reader accepts it.

Example: three strings as the `id` of an outcome. `"\ud83d\ude00"` is valid JSON, and the pair gives the code point U+1F600. The ID grammar check then refuses the file with `invalid-id`. `"\ud83d"` is refused with `invalid-json`, and `"\ude00\ud83d"` is refused with `invalid-json`.

Example: a graph file with the bytes `null` is refused with `unknown-format`, not with `invalid-shape`. A valid graph file has the nesting depth 6: the top object, the `outcomes` array, an outcome, its `needs` array, a group and the array of the group.

## 5. Outcome graph

**G-1.** A graph file MUST have exactly these members in its top object: `vazhi`, `outcomes` and `steps`. `outcomes` MUST be an array of outcome objects, and `steps` MUST be an array of step objects. Each array MAY be empty. Two outcomes MUST NOT have the same ID, and two steps MUST NOT have the same ID.

**G-2.** An outcome object MUST have the member `id`, an ID. It MAY have the members `worth` and `question_worth`, which are decimals, and `needs`. It MUST NOT have another member.

**G-3.** An outcome with the member `worth` is a direct outcome, also when the worth is `0`. An outcome with no member `worth` is a derived outcome. Vazhi MUST NOT give a worth to a derived outcome. A derived outcome gets its effect only from the direct outcomes that need it.

**G-4.** The member `needs` MUST be an array of groups. A group MUST be an object with exactly one member, `all_of` or `any_of`. The value of that member MUST be an array of 1 or more outcome IDs. Each ID in that array is a need entry. An ID MUST occur one time maximum in a group. An ID MAY be in two groups of one outcome. An outcome with no member `needs` has no group.

**G-5.** Outcome A is a need of outcome B when a group of B has the ID of A. This is the only relation between outcomes. In an all-of group, each need is necessary. In an any-of group, one need is sufficient. The graph MUST declare each ID in a group. An outcome MUST NOT be a need of itself, directly or through other outcomes.

**G-6.** A step object MUST have the members `id`, an ID, `meets`, an outcome ID, and `cost`, a decimal. It MAY have the members `requires` and `actor`. It MUST NOT have another member. `requires` MUST be an array of outcome IDs, and an ID MUST occur one time maximum in it. `actor` MUST be a string that is a full match of the ID grammar. The graph MUST declare the ID in `meets` and each ID in `requires`.

**G-7.** A step MUST meet exactly one outcome, which the member `meets` names. Two or more steps MAY meet the same outcome. An outcome MAY have no step.

**G-8.** The member `actor` names who does the step. It MUST NOT change a check, a probability, a score or an order.

**G-9.** A need is a soft relation: it changes a probability only. Vazhi MUST NOT stop a step because a need of its outcome is not met. The member `requires` is the hard gate of a step. To make a step wait until a need of its outcome is met, the owner MUST declare that need in `requires` of the step.

**G-10.** Outcome A has a path to a direct outcome when A is a need of an outcome B, and one of these is true: B is a direct outcome, or B has such a path. Vazhi MUST use this definition for G-12 and for the warning `no-direct-path`.

**G-11.** The unfolded size of an outcome is 1 plus the sum of the unfolded sizes of the outcomes of its need entries. The sum has one term for each need entry in each group, so a need in two groups counts two times. The unfolded size of each outcome MUST be 1000 maximum.

**G-12.** A derived outcome with the member `question_worth` MUST have a path to a direct outcome.

**G-13.** The outcomes of a need entry are the need and each outcome in the unfolded need tree of the need. These are the need and each outcome that is a need of it, directly or through other outcomes. Vazhi MUST use this definition for the warning `shared-need`. The definition reads only the graph, not a state.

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

**C-2.** An operation MUST take the exact bytes of the graph file and of the table file, not a parsed object. Each operation MUST do the file checks of C-6 before its other checks.

**C-3.** Vazhi MUST keep no data between two calls of an operation.

**C-4.** The JSON forms of this specification are the contract of the core. An API of the core in a programming language MUST have the same operations and the same fields. A conformance vector is an operation, its inputs and the expected result in the JSON form.

**C-5.** The operation `check` MUST do the file checks of C-6. If a check fails, the result is a refusal. If each check passes, the result MUST be `ok` with the warnings of C-12.

**C-6.** Vazhi MUST do the checks in one total order. First it does the checks 1 to 12 of C-9 on the graph file. Then it does the checks 1 to 8, 13 and 14 of C-9 on the table file. The first check that fails gives the one reason code of the refusal.

**C-7.** Vazhi MUST do each check on the full input before it starts the next check. Thus a parser that reads a stream and a parser that makes a tree give the same result.

**C-8.** One check can fail for two or more IDs. Then the subject MUST be the smallest ID in byte order that fails the check. This rule applies over each place that the check reads. For a check that reads outcome IDs and step IDs, an outcome comes before a step: if an outcome ID fails, the subject is the smallest such outcome ID.

**C-9.** The file checks MUST have this order and these reason codes.

| Order | Check | File | Reason code |
|---|---|---|---|
| 1 | The file has 1,048,576 bytes (1 MiB) maximum. | Graph, table | `file-too-large` |
| 2 | The file is strict JSON (F-1), no object has one member name two times (F-2), and the nesting depth is 8 maximum (F-4). | Graph, table | `invalid-json` |
| 3 | The top value is an object, and its member `vazhi` is the marker of this input (F-5). A top value of a different type, a missing marker, a marker that is not a string and a different marker value fail this check. | Graph, table | `unknown-format` |
| 4 | The shape is correct (G-1, G-2, G-4, G-6, T-1, T-2, T-3). These faults fail this check: an unknown member, a missing member and a value of a wrong type. A group with 0 members, a group with 2 or more members and a group with an empty array also fail it. | Graph, table | `invalid-shape` |
| 5 | Each string in the position of an ID is a full match of the ID grammar (N-4). The positions are `id`, each need entry, `meets`, each entry of `requires`, and `actor`. | Graph, table | `invalid-id` |
| 6 | Each string in the position of a decimal is a valid decimal in its range (N-2, N-3). The positions are `worth`, `question_worth`, `cost`, `probability` and `success`. | Graph, table | `invalid-number` |
| 7 | No two outcomes and no two steps of the file have the same ID. No group and no `requires` array has an ID two times. | Graph, table | `duplicate-id` |
| 8 | The file has 1024 outcomes maximum and 1024 steps maximum. The graph has 4096 need entries maximum (C-10). This check does not read the unfolded size. | Graph, table | `too-many-items` |
| 9 | The graph declares each outcome ID in a group, in `meets` and in `requires`. | Graph | `unknown-outcome` |
| 10 | The need relation has no cycle (G-5). | Graph | `cycle` |
| 11 | The unfolded size of each outcome is 1000 maximum (G-11). | Graph | `unfolded-size-exceeded` |
| 12 | Each derived outcome with a question worth has a path to a direct outcome (G-12). | Graph | `question-worth-no-path` |
| 13 | The graph declares each ID of the table (T-4). | Table | `unknown-table-id` |
| 14 | The table has an entry for each outcome and each step of the graph (T-4). | Table | `missing-probability` |

The subject of each check with a subject (X-9) is as follows:

- Check 7: the ID that occurs two times. Its kind is `step` for two steps with one ID. In each other case, its kind is `outcome`.
- Check 9: the unknown ID, with the kind `outcome`.
- Check 10: the smallest outcome ID that is a need of itself, directly or through other outcomes.
- Check 11: the outcome with an unfolded size larger than 1000.
- Check 12: the derived outcome with the question worth.
- Check 13: the ID that the graph does not declare, with the kind of its table array.
- Check 14: the ID that has no table entry, with its kind in the graph.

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

**C-12.** An `ok` result MUST have one warning for each outcome that agrees with a row of this table, and no other warning.

| Warning code | Outcome |
|---|---|
| `no-direct-path` | A derived outcome with no question worth and no path to a direct outcome (G-10). |
| `shared-need` | An outcome for which two of its need entries have one outcome or more in common (G-13). The two entries can be in one group or in two groups. One need in two groups of the outcome is two entries. The warning is only on the outcome at which the two entries come together. An outcome above it gets the warning only when two of its own need entries have an outcome in common. |
| `zero-base` | An outcome with a base probability of 0 that one or more steps meet. The base probability and the steps do not agree (T-6, T-7). |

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
- `book-borrowed` gets no warning: it has one need entry.

The probability rule multiplies the values of the need entries of an outcome as independent values. That is not correct where two entries share an outcome. With a base probability of 0.5 for `identity-shown` and 1 for each other outcome, the rule gives 0.5 × 0.5 = 0.25 for `loan-approved`. The true value is 0.5, because the two needs depend on the same outcome.

Example: `renewal-done` needs all of `loan-approved` and `identity-shown`. It gets the warning `shared-need`, because the entry `loan-approved` and the entry `identity-shown` have `identity-shown` in common.

Example: fixture A, where `identity-shown` has the member `"needs": [{"all_of": ["card-issued"]}]`. `card-issued` is a need of `identity-shown`, and `identity-shown` is a need of `card-issued`. Each of the two is a need of itself through the other. `card-issued` comes first in byte order.

```json
{"status": "refused", "reason": "cycle", "input": "graph", "subject": {"kind": "outcome", "id": "card-issued"}}
```

Example: the graph file has a cycle, and the table file is not JSON. The graph checks come first, so the reason is `cycle` and the input is `graph`.

Example: a graph file declares the outcome `card-issued` two times and the step `ask-address` two times. Check 7 fails for two IDs. An outcome comes before a step, so the subject is the outcome `card-issued`, although `ask-address` comes first in byte order.

Example: the table for fixture A has no entry for `ask-identity`, and it has an entry for the step `ask-passport`. Check 13 comes before check 14.

```json
{"status": "refused", "reason": "unknown-table-id", "input": "table", "subject": {"kind": "step", "id": "ask-passport"}}
```
