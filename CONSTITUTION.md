# Vazhi constitution

Version 6, 2027-01-02.

This document has authority over the specification.

## Purpose

Vazhi is a router for nondeterministic applications. It routes each turn to the step with the best expected outcome, from a declared outcome graph. The name is the Tamil word for "way".

A deterministic application has routes and workflows in code. An application with a language model in each turn has no such code for the next step. Vazhi gives that application a deterministic rule. The owner of the application declares the outcomes and the steps. The owner sets a worth on each outcome that has a direct value. Each other outcome gets its effect from the outcomes that need it. From the admitted facts of the current state, vazhi ranks the possible next steps. A model writes the response from that list.

### Consumers

- Developers of applications in which a model writes each response, and in which the next step must be reproducible.
- Owners of an application. They declare the outcome graph, the worth of each outcome and the probability table.
- Model callers. A caller gives the ranked list to a model, and it gives the step ID that the model returns to vazhi.
- Test tools. A test replays a decision receipt and compares the ranked list.

## Boundaries

Vazhi owns the format of the outcome graph, of the probability table and of the scenario file. It also owns the score rule, the turn order, the check of a step ID, the decision receipt and the format of the result of a comparison of two versions. It also owns the formats of the observation record, of its aggregate and of the restricted view of an aggregate, and the formats of the export record and of the version record. It also owns the formats of the notes file and of the change map.

An application owns the content of its graph, its tables and its scenario files, the admission of each fact, the state store, the model call, the wording of each response and each step that it does. It also owns the access control, the tenant isolation and the deletion of its state and its receipts. The same applies to its observation records, its export records, its aggregates, its version records, its notes files and its change maps. The application decides which of them leave it.

Vazhi ranks. It does not admit a fact, call a model, do a step or decide an approval. It does not store the state of an application.

Vazhi counts the observation records that an application gives in one call. It does not collect or keep a record. A count never changes a graph, a table or a ranked list. Vazhi checks a notes file against a graph and a table. A note never changes a ranked list, and vazhi does not use the text of a label. Vazhi applies a change map to the state or the step ID of one call. It moves a fact only for a new name that the owner declares. Each other change gives a candidate, and the application admits a candidate or not.

The graph and the tables are versioned files. A store with approval and activation is an optional adapter behind a generic interface. Vazhi works without one.

The project can have its own dashboard after the first release. It shows a graph, the tables and the receipts, and it is not a part of the core.

These items are out of scope: a model runtime, an agent framework, a rule engine, a workflow engine, the user interface of an application and a learning service.

## Principles

1. **No model in the core.** A ranked list is a pure function of its inputs. A model never estimates a probability, a worth or a score.
2. **Each decision has a receipt.** The receipt has each input that changes the list, and the list. A replay of the inputs gives the same list.
3. **Admitted facts only.** The state holds only facts that the application admitted. A model can propose a fact, but it cannot admit one.
4. **Closed results.** A missing value, an unknown ID or a graph with a cycle gives a refusal with a reason code. Vazhi never uses a default in place of a missing value.
5. **One worth.** All value is one number in the terms of the owner. A cost is a deduction in the same unit.
6. **Exact arithmetic.** Vazhi calculates with exact fractions. The order of the list does not depend on the platform or the language.
7. **The list is the limit of a suggestion.** A model returns a step ID from the list. Vazhi refuses an ID that is not in the list. The application sets the suggestion policy. With the policy `best`, which is the default, vazhi accepts only the first step of the list. With the policy `listed`, it accepts each step of the list. If the list is empty, the valid result has no step ID. A model can still answer a question that is not a step.
8. **No third-party dependency in the core.** The core uses only the standard library of its language. To add a dependency, first amend this principle.
9. **The spec comes first.** A change of behavior is a change of the specification and of the conformance vectors, before the code.

## Evidence

The specification has authority over the implementation. The conformance vectors have authority over the claims. An expected outcome comes from the specification or from a calculation by hand, never from an implementation run. Each refusal vector has a positive pair.

Each implementation and each bridge passes the same vectors. Keep a failed case with its vector. Do not claim speed, model quality or business results without a test that shows them.

## Contributions

Do not add private application material, product names, customer data, credentials or generated binaries. Examples and test data are synthetic and neutral, for example a library desk or a toy shop. Review each example before its first commit. The license is Apache-2.0.

## Governance

<!-- governance:start v1 -->
This project follows the project standard in `docs/STANDARD.md`. That file is an exact copy from `mohanraj00/.github`. The standard owns the rules for builds, reviews, approvals and CI. A project exception to the standard is valid only when the standard records it.

The documents own these topics:

- `CONSTITUTION.md`: the purpose, the boundaries, the principles, the evidence rules, the contribution rules and the version log.
- `docs/STANDARD.md`: the builds, the reviews, the approvals and CI.
- `AGENTS.md`: the layout, the check command and the review guidelines.
- `CLAUDE.md` and `GEMINI.md`: imports only.

These rules apply to each change:

1. A harness does not review its own change. The Codex security review is the one exception, as the standard says.
2. The agents use the owner login. An agent never approves a PR and never merges a level 1 PR. An agent never adds the labels `accepted`, `security-reviewed`, `cross-reviewed` or `ready-for-review`.
3. The owner merges each level 1 PR.
4. Each tag, release, package publication, visibility change and outreach step needs a separate owner approval.
<!-- governance:end v1 -->

## Amendment

Change this constitution when the owner changes direction or evidence changes a decision. A change is a level 1 PR. Record the reason in the change, and add an entry to the version log.

Change the governance block only with a new version of the template in `mohanraj00/.github`.

## Version log

### Version 6, 2027-01-02

The boundaries include the format of the change map. The application owns the content of its change maps. Vazhi moves a fact only for a declared new name, and it admits no candidate. Reason: the operation `migrate` adds this format to the specification (#34).

### Version 5, 2027-01-02

The boundaries include the format of the notes file. The application owns the content of its notes files. A note never changes a ranked list. Reason: the operation `check-notes` adds this format to the specification (#31).

### Version 4, 2027-01-02

The boundaries include the formats of the observation record, its aggregate, the restricted view, the export record and the version record. The application owns the records and decides which of them leave it. Vazhi only counts the records of one call, and a learning service stays out of scope. Reason: sections 16 and 17 of the specification define these formats (#35, #36).

### Version 3, 2026-12-11

The boundaries include the format of the scenario file and the format of the result of a comparison of two versions. The content of a scenario file belongs to the application. Reason: the operation `compare` adds these two formats to the specification (#32).

### Version 2, 2026-12-07

The purpose says which outcomes have a declared worth. The boundaries permit a dashboard of the project and put only the user interface of an application out of scope. Principle 7 gives the suggestion policy and the result for an empty list. Reason: a review of the first commit found that these texts did not agree with the design of the project (#1).

### Version 1, 2026-12-07

The first version of the constitution. Reason: the start of the project.
