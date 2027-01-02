# Quickstart

This quickstart runs one example of vazhi: a library desk. The example calls no model, and it downloads no package.

## What you need

- Git.
- The Go toolchain, version 1.27 or later.

## Run the example

```sh
git clone https://github.com/mohanraj00/vazhi.git
cd vazhi/examples/library-desk
go run .
```

The program prints three turns. For each turn, it prints the message of the user, the state, the ranked list, the probability of each direct outcome, the suggested step and the receipt. Then it replays each receipt.

The file [expected.txt](../examples/library-desk/expected.txt) has the full output. Your output must have the same bytes. This command compares them, and it prints nothing when they are the same:

```sh
go run . | cmp - expected.txt
```

## The files

The folder [examples/library-desk/](../examples/library-desk/README.md) has these files:

| File | Content |
|---|---|
| `graph.json` | The outcome graph ([SPEC.md](../SPEC.md), section 5). |
| `table.json` | The probability table (section 6). |
| `main.go` | The application. It owns the state, it admits each fact and it keeps each receipt. |
| `expected.txt` | The stored output. It comes from the specification and the calculation by hand below. |
| `go.mod` | The module file. It names only the core of this checkout. |

## The graph and the table

The graph has 6 outcomes. A direct outcome has a worth. Each other outcome gets its effect from the outcomes that need it.

| Outcome | Worth | Question worth | Base probability | Needs |
|---|---|---|---|---|
| `card-issued` | 10 | none | 0.9 | all of `identity-shown`, `address-shown` |
| `identity-shown` | none | none | 0.8 | none |
| `address-shown` | none | none | 0.5 | none |
| `loan-answer` | none | 2 | 1 | all of `card-issued` |
| `book-borrowed` | 5 | none | 0.7 | all of `loan-answer` |
| `newsletter-joined` | 1 | none | 0.6 | none |

The graph has 4 steps. Each step meets one outcome.

| Step | Meets | Requires | Actor | Success probability | Cost |
|---|---|---|---|---|---|
| `ask-identity` | `identity-shown` | none | `member` | 0.9 | 0.1 |
| `ask-address` | `address-shown` | none | `member` | 0.6 | 0.2 |
| `issue-card` | `card-issued` | `identity-shown`, `address-shown` | `librarian` | 0.95 | 0.5 |
| `offer-newsletter` | `newsletter-joined` | none | none | 0.5 | 0.1 |

## The rule

The clause IDs refer to [SPEC.md](../SPEC.md).

- The probability P(o) of a met outcome is 1. For each other outcome of this example, P(o) is its base probability times P(n) of each of its needs (P-1, P-2).
- The expected worth EW is the sum of the worth × P(o) for each outcome (R-2).
- The gain of an outcome is EW with that outcome met, minus EW (R-4).
- The score of a step is its success probability × the gain of its outcome, minus its cost (R-5).
- A step is possible when its outcome is not met and each outcome in its `requires` is met (R-3). The list has each possible step with a gain and a success probability that are larger than 0 (R-6). The largest score comes first (R-7).

## Turn 1

The user says "I want a library card." No outcome is met.

- P(`card-issued`) = 0.9 × 0.8 × 0.5 = 0.36. P(`loan-answer`) = 1 × 0.36 = 0.36. P(`book-borrowed`) = 0.7 × 0.36 = 0.252. P(`newsletter-joined`) = 0.6.
- EW = 10 × 0.36 + 5 × 0.252 + 1 × 0.6 = 3.6 + 1.26 + 0.6 = 5.46.
- With `address-shown` met, P(`card-issued`) = 0.72 and P(`book-borrowed`) = 0.504. EW = 7.2 + 2.52 + 0.6 = 10.32. The gain is 4.86. The score of `ask-address` is 0.6 × 4.86 - 0.2 = 2.716.
- With `identity-shown` met, P(`card-issued`) = 0.45 and P(`book-borrowed`) = 0.315. EW = 4.5 + 1.575 + 0.6 = 6.675. The gain is 1.215. The score of `ask-identity` is 0.9 × 1.215 - 0.1 = 0.9935.
- With `newsletter-joined` met, EW = 5.46 - 0.6 + 1 = 5.86. The gain is 0.4. The score of `offer-newsletter` is 0.5 × 0.4 - 0.1 = 0.1. This gain and this score are the same in each turn.
- `issue-card` is not possible, because its required outcomes are not met.

The list is `ask-address` (`2.716000`), `ask-identity` (`0.993500`), `offer-newsletter` (`0.100000`). The fixed function returns the first step, `ask-address`.

## Turn 2

The user gives a letter with an address. The application calls `act` for the step `ask-address`, and then it admits `address-shown`.

- P(`card-issued`) = 0.9 × 0.8 × 1 = 0.72. P(`book-borrowed`) = 0.504. EW = 7.2 + 2.52 + 0.6 = 10.32.
- With `identity-shown` met, P(`card-issued`) = 0.9 and P(`book-borrowed`) = 0.63. EW = 9 + 3.15 + 0.6 = 12.75. The gain is 2.43. The score of `ask-identity` is 0.9 × 2.43 - 0.1 = 2.087.
- `ask-address` is not possible, because its outcome is met. `issue-card` is not possible, because `identity-shown` is not met.

The list is `ask-identity` (`2.087000`), `offer-newsletter` (`0.100000`). The fixed function returns `ask-identity`.

## Turn 3

The user shows an identity card and asks "Can I borrow a book today?". The application calls `act` for the step `ask-identity`, and then it admits `identity-shown`. The question has the answer outcome `loan-answer`. For this turn, vazhi adds the question worth 2 to the worth of that outcome (R-1).

- P(`card-issued`) = 0.9. P(`loan-answer`) = 0.9. P(`book-borrowed`) = 0.7 × 0.9 = 0.63.
- EW = 10 × 0.9 + 2 × 0.9 + 5 × 0.63 + 0.6 = 9 + 1.8 + 3.15 + 0.6 = 14.55.
- With `card-issued` met, P(`loan-answer`) = 1 and P(`book-borrowed`) = 0.7. EW = 10 + 2 + 3.5 + 0.6 = 16.1. The gain is 1.55. The score of `issue-card` is 0.95 × 1.55 - 0.5 = 0.9725.
- `issue-card` is possible now, because its two required outcomes are met.

The list is `issue-card` (`0.972500`), `offer-newsletter` (`0.100000`). The fixed function returns `issue-card`.

Without the answer outcome, EW is 12.75, and with `card-issued` met it is 14.1. The gain is 1.35, and the score of `issue-card` is 0.95 × 1.35 - 0.5 = 0.7825. Thus the question increases the score of the step that opens its answer.

## The receipt

Each turn gives one receipt ([SPEC.md](../SPEC.md), section 12). The receipt has each input that changes the list, and the list:

- `graph` and `table` are the SHA-256 digests of the exact bytes of the two files.
- `state`, `answer`, `focus`, `unavailable` and `policy` are the inputs of the request. In this example, no request has a focus outcome, so `focus` is an empty array.
- `list` is the ranked list.
- `suggested` is the step ID that the model returned. In this example, the fixed function returns it.

The application keeps each receipt. The operation `replay` calculates the list again from the two files and the receipt, and it compares the two lists. The last lines of the output show the replay of the three receipts.

## The turn order

`main.go` follows the turn order of U-1:

1. For an action of the user, it calls `act`. Vazhi checks that the step is possible.
2. It admits the new fact into the state.
3. It calls `rank` with the state, and with the answer outcome when the message has a question.
4. It calls the function `suggestStep`, which is in the place of the model call. The function returns the first step of the list.
5. It calls `suggest` with the receipt of that `rank` and the suggestion. Vazhi checks the suggestion and completes the receipt.

## Change the example

Change a worth, a probability or a cost in `graph.json` or `table.json`, and run the program again. The digests in the receipts change, and the scores can change.

When you write a graph, follow this rule. If an outcome in `requires` of a step must get a gain, declare that outcome also as a need of the outcome of the step. If you do not, the list can be empty although steps are open. The operation `check` gives such an outcome the warning `required-not-need`. You can accept the warning when the outcome gets its gain from its own worth or from a different outcome. In this example, `issue-card` requires `identity-shown` and `address-shown`, and the two are needs of `card-issued`. Thus `ask-identity` and `ask-address` get a gain from the worth of `card-issued`.
