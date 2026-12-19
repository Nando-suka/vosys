# State: voter lifecycle

The smallest model that makes the invariant obvious. A voter has exactly one
vote, and only one transition may succeed.

```mermaid
stateDiagram-v2
    [*] --> Unregistered
    Unregistered --> Registered: Create(name, email)
    Registered --> Voted: Cast(voter, candidate)
    Registered --> Registered: Cast unknown candidate - rejected 404
    Voted --> Voted: Cast again - rejected 409

    Voted --> [*]
```

## Invariants

- `Registered` means `voted = false`. `Voted` means `voted = true` and
  `candidate_id` is set to the candidate that received the vote.
- There is no transition out of `Voted`. A second vote is a conflict, never an
  update.
- Candidate deletion is refused while the candidate has votes, so `Voted`
  cannot silently point at a missing candidate.

## Where the invariant is enforced

| Layer | Contribution |
|---|---|
| Service | Checks `voter.Voted` and returns `ALREADY_VOTED` |
| Repository | `SELECT ... FOR UPDATE` serialises concurrent attempts |
| Repository | `UPDATE ... WHERE voted = false` makes the flip conditional |
| Database | Unique email index; one row per voter |

The service is the only layer that can see the whole sequence, which is why the
rule lives there and the rest of the layers merely make it safe.
