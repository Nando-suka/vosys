# Class view

The stable part of the design: entities, ports, and the adapters that satisfy
them. Fields that only exist for persistence (`gorm.Model`) are abbreviated.

```mermaid
classDiagram
    class Voter {
        +uint ID
        +string Name
        +string Email
        +bool Voted
        +uint CandidateID
    }

    class Candidate {
        +uint ID
        +string Name
        +int Votes
        +string Country
    }

    class VoteService {
        -VoteStore repo
        +Cast(ctx, voterID, candidateID) error
    }

    class VoteStore {
        <<interface>>
        +InTx(ctx, fn) error
    }

    class VoteTx {
        <<interface>>
        +GetVoter(ctx, id) Voter
        +GetCandidate(ctx, id) Candidate
        +MarkVoted(ctx, voterID, candidateID) error
        +IncrementVotes(ctx, candidateID) error
    }

    class VoteRepository {
        -gorm.DB db
        +InTx(ctx, fn) error
    }

    class voteTx {
        -gorm.DB tx
        +GetVoter(ctx, id) Voter
        +GetCandidate(ctx, id) Candidate
        +MarkVoted(ctx, voterID, candidateID) error
        +IncrementVotes(ctx, candidateID) error
    }

    class VoterService {
        +List() Voter[]
        +Create(name, email) Voter
    }

    class CandidateService {
        +List() Candidate[]
        +GetByID(id) Candidate
        +Ranking() Candidate[]
        +Create(name, country) Candidate
        +Delete(id) error
    }

    VoteService --> VoteStore : uses
    VoteStore ..> VoteTx : hands out
    VoteRepository ..|> VoteStore : implements
    voteTx ..|> VoteTx : implements
    VoteRepository --> voteTx : creates
    VoteService ..> Voter : reads
    VoteService ..> Candidate : counts
```

## Why the port is shaped this way

`VoteStore` exposes one method, `InTx`. The invariant ("voter exists, has not
voted, candidate exists, count once") is a sequence of steps that only makes
sense inside a transaction, so the port hands the service a transaction-scoped
surface rather than four independent repository methods. The adapter keeps SQL
and locking; the service keeps policy. Tests implement the same two interfaces
in memory, so the invariant is exercised without MySQL.
