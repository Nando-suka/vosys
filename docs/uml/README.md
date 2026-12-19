# Voting-system UML

Small set of UML views of the `voting-system` service. Each file answers one
question and stays intentionally narrow: no deployment topology, no auth
internals beyond the port it needs.

Diagrams are written in [Mermaid](https://mermaid.js.org/), a UML subset that
GitHub, VS Code and most IDEs render inline. The source lives next to the code
so it is reviewed like code ("diagrams-as-code") and updated in the same commit
as the interface it describes.

| File | UML view | Question it answers |
|---|---|---|
| [`01-component.md`](01-component.md) | Component | Which parts exist and who may call whom? |
| [`02-class.md`](02-class.md) | Class | What are the types, ports and adapters? |
| [`03-sequence-cast-vote.md`](03-sequence-cast-vote.md) | Sequence | How does one vote travel through the system? |
| [`04-state-voter.md`](04-state-voter.md) | State machine | Which states can a voter be in, and what moves it? |

## Reading conventions

- A **port** is an interface owned by the service layer (`service/stores.go`).
  A **repository** is the GORM adapter that implements it.
- Dashed arrows are dependencies on an abstraction; solid arrows are calls.
- The one-voter-one-vote invariant lives in `VoteService.Cast`, not in SQL.
  `VoteTx` only supplies the atomic primitives the invariant needs.

## When to update

Change a diagram in the same pull request whenever a port, a service method or
the request flow changes. If a diagram and the code disagree, the code wins and
the diagram is a bug.
