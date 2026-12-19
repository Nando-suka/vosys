# Component view

Who may call whom. Controllers never touch repositories, repositories never
touch HTTP, and only the service layer holds policy.

```mermaid
flowchart LR
    client([Client])

    subgraph http [HTTP edge]
        mw[Middleware<br/>CORS · Logger · RateLimit · Auth]
        ctrl[Controllers<br/>Voter · Candidate · Auth]
        resp[Response mapper<br/>AppError to status]
    end

    subgraph core [Domain]
        svc[Services<br/>Vote · Voter · Candidate · Auth]
        ports{{Ports<br/>VoteStore · VoterStore<br/>CandidateStore · AuthStore · TokenIssuer}}
        errs[[errorspkg<br/>sentinels + AppError]]
    end

    subgraph data [Persistence]
        repo[Repositories<br/>GORM adapters]
        db[(MySQL 8 / InnoDB)]
    end

    client --> mw --> ctrl --> svc
    svc --> ports
    ports -. implemented by .-> repo
    repo --> db
    ctrl --> resp
    svc --> errs
    ctrl --> errs
```

## Notes

- `middleware` depends on `errorspkg` only. It no longer knows about GORM; the
  repositories translate persistence errors into domain `AppError`s.
- `VoteRepository` is the only adapter that opens transactions. The invariant
  it protects is read by the service, which is why `InTx` hands out a `VoteTx`
  instead of a raw `*gorm.DB`.
- `token` is a leaf package: the auth service depends on `TokenIssuer`, and the
  JWT implementation lives behind it.
