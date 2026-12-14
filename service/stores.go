package service

import (
	"context"
	"time"
	"voting-system/models"
)

// CandidateStore is the persistence surface CandidateService needs.
type CandidateStore interface {
	FindAll() ([]models.Candidate, error)
	FindByID(id uint) (*models.Candidate, error)
	FindRanking() ([]models.Candidate, error)
	Create(candidate *models.Candidate) error
	Delete(candidate *models.Candidate) error
}

// VoterStore is the persistence surface VoterService needs.
type VoterStore interface {
	FindAll() ([]models.Voter, error)
	Create(voter *models.Voter) error
}

// VoteStore is the persistence surface VoteService needs. InTx runs fn inside
// a transaction, handing it the atomic primitives required to enforce the
// one-voter-one-vote invariant.
type VoteStore interface {
	InTx(ctx context.Context, fn func(VoteTx) error) error
}

// VoteTx is the transaction-scoped surface VoteService uses to enforce the
// ballot invariant. Implementations must lock the voter row (or serialise
// equivalent writes) for the duration of the transaction.
type VoteTx interface {
	GetVoter(ctx context.Context, id uint) (*models.Voter, error)
	GetCandidate(ctx context.Context, id uint) (*models.Candidate, error)
	MarkVoted(ctx context.Context, voterID, candidateID uint) error
	IncrementVotes(ctx context.Context, candidateID uint) error
}

// AuthStore is the persistence surface AuthService needs.
type AuthStore interface {
	FindAdminByEmail(email string) (*models.Admin, error)
	FindAdminByID(id uint) (*models.Admin, error)
	CreateAdmin(admin *models.Admin) error
	UpdateAdminPassword(adminID uint, passwordHash string) error
	UpsertRefreshToken(token *models.RefreshToken) error
	FindRefreshTokenByHash(hash string) (*models.RefreshToken, error)
	RevokeRefreshToken(id string, now time.Time) error
}

// TokenIssuer mints access tokens. Implemented by the token package, not HTTP middleware.
type TokenIssuer interface {
	GenerateAccessToken(userID uint, email, role string) (string, error)
	AccessTokenTTL() time.Duration
}
