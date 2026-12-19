# Sequence: casting a vote

The path that matters most: `POST /api/v1/public/vote` (and the legacy
`POST /vote` alias). One transaction, one row lock, one counter increment.

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant MW as Middleware
    participant C as VoterController
    participant S as VoteService
    participant R as VoteRepository
    participant T as voteTx
    participant DB as MySQL

    Client->>MW: POST /vote {voter_id, candidate_id}
    MW->>MW: rate limit, auth, logging
    MW->>C: Vote(gin.Context)
    C->>C: bind + validate payload
    C->>S: Cast(ctx, voterID, candidateID)

    S->>R: InTx(ctx, fn)
    R->>DB: BEGIN
    R->>T: new voteTx(tx)
    S->>T: GetVoter(ctx, voterID)
    T->>DB: SELECT ... FOR UPDATE
    DB-->>T: voter row (or not found)
    T-->>S: voter

    alt voter.Voted
        S-->>R: ErrAlreadyVoted
        R->>DB: ROLLBACK
        R-->>S: ErrAlreadyVoted
        S-->>C: ALREADY_VOTED (409)
    else not voted
        S->>T: GetCandidate(ctx, candidateID)
        T->>DB: SELECT candidate
        DB-->>T: candidate
        S->>T: MarkVoted(ctx, voterID, candidateID)
        T->>DB: UPDATE voters SET voted = true WHERE id = ? AND voted = false
        S->>T: IncrementVotes(ctx, candidateID)
        T->>DB: UPDATE candidates SET votes = votes + 1 WHERE id = ?
        R->>DB: COMMIT
        R-->>S: nil
        S-->>C: nil
        C-->>Client: 200 success envelope
    end
```

## What the diagram encodes

- The lock is taken on the **voter** row, not the candidate row. Two voters
  voting for the same candidate therefore do not block each other, but two
  requests for the same voter serialise.
- `MarkVoted` is a conditional update, so even without the lock a second
  request cannot flip the flag twice.
- Any failure rolls back the whole transaction: a failed counter update cannot
  leave a voter marked without their vote being counted.
