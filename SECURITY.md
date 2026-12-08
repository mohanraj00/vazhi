# Security boundary

The repository has the Go core and no release. This page gives the boundary of the core. It changes with the first release.

## Inputs

Vazhi reads an outcome graph, a probability table, a state and the inputs of a turn. It treats each one as data. It never loads or runs code from an input. It refuses an input that is not valid, with a reason code.

A step ID from a model is data. Vazhi compares it with the ranked list and refuses an ID that is not in the list.

## What the application must do

- Admit each fact before it goes into the state. Vazhi does not check that a fact is true.
- Check the actor and the tenant of each action before the application does it.
- Own access control, tenant isolation and deletion for the state and the receipts. A receipt has a copy of the state.
- Keep credentials out of the graph, the tables, the state and the receipts.

## Reporting

Use neutral data when you report a problem. For a possible vulnerability, use GitHub private vulnerability reporting. Do not post sensitive payloads or exploit details in a public issue. No response time is promised.
