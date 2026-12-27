package application

import (
	"context"
	"errors"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/domain"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/contract"
	"github.com/google/uuid"
)

type Dependencies struct {
	Accounts   contract.Accounts
	Sessions   SessionRepository
	Tokens     TokenManager
	Notifier   Notifier
	Transactor Transactor
	RefreshTTL time.Duration
}

type Service struct {
	Dependencies
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	Role         string
}

func NewService(dependencies Dependencies) *Service {
	return &Service{Dependencies: dependencies}
}

func (s *Service) Register(ctx context.Context, registration contract.Registration) (contract.Account, error) {
	return s.Accounts.Register(ctx, registration)
}

func (s *Service) Login(ctx context.Context, email, password string) (TokenPair, error) {
	account, err := s.Accounts.Authenticate(ctx, email, password)
	switch {
	case errors.Is(err, contract.ErrAccountNotFound):
		return TokenPair{}, domain.ErrEmailNotFound
	case errors.Is(err, contract.ErrWrongPassword):
		return TokenPair{}, domain.ErrInvalidCredentials
	case err != nil:
		return TokenPair{}, err
	}
	return s.startSession(ctx, account)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	var pair TokenPair
	expired := false
	err := s.Transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		session, err := s.Sessions.Consume(ctx, refreshToken)
		if err != nil {
			return err
		}
		if expired = session.IsExpired(time.Now()); expired {
			return nil
		}

		account, err := s.Accounts.FindByID(ctx, session.UserID)
		if err != nil {
			return err
		}
		pair, err = s.startSession(ctx, account)
		return err
	})
	if err == nil && expired {
		err = domain.ErrRefreshTokenExpired
	}
	return pair, err
}

func (s *Service) Logout(ctx context.Context, userID uuid.UUID) error {
	return s.Sessions.DeleteByUser(ctx, userID)
}

func (s *Service) SendVerificationEmail(ctx context.Context, email string) error {
	account, err := s.findByEmail(ctx, email)
	if err != nil {
		return err
	}
	if account.IsVerified {
		return domain.ErrAccountAlreadyVerified
	}

	token, err := s.Tokens.Issue(domain.Claims{UserID: account.ID, Purpose: domain.PurposeVerification})
	if err != nil {
		return err
	}
	return s.Notifier.SendVerification(ctx, account.Email, token)
}

func (s *Service) VerifyEmail(ctx context.Context, token string) (contract.Account, error) {
	claims, err := s.Tokens.Verify(token, domain.PurposeVerification)
	if err != nil {
		return contract.Account{}, domain.ErrTokenInvalid
	}
	return s.Accounts.MarkVerified(ctx, claims.UserID)
}

func (s *Service) SendPasswordReset(ctx context.Context, email string) error {
	account, err := s.findByEmail(ctx, email)
	if err != nil {
		return err
	}

	token, err := s.Tokens.Issue(domain.Claims{
		UserID:            account.ID,
		Purpose:           domain.PurposePasswordReset,
		CredentialVersion: account.CredentialVersion,
	})
	if err != nil {
		return err
	}
	return s.Notifier.SendPasswordReset(ctx, account.Email, token)
}

func (s *Service) ResetPassword(ctx context.Context, token, newPassword string) error {
	claims, err := s.Tokens.Verify(token, domain.PurposePasswordReset)
	if err != nil {
		return domain.ErrPasswordResetToken
	}

	err = s.Transactor.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.Accounts.ChangePassword(ctx, claims.UserID, claims.CredentialVersion, newPassword); err != nil {
			return err
		}
		return s.Sessions.DeleteByUser(ctx, claims.UserID)
	})
	if errors.Is(err, contract.ErrCredentialChanged) {
		return domain.ErrPasswordResetToken
	}
	return err
}

func (s *Service) startSession(ctx context.Context, account contract.Account) (TokenPair, error) {
	accessToken, err := s.Tokens.Issue(domain.Claims{
		UserID:  account.ID,
		Role:    account.Role,
		Purpose: domain.PurposeAccess,
	})
	if err != nil {
		return TokenPair{}, err
	}
	session, err := domain.NewSession(account.ID, time.Now(), s.RefreshTTL)
	if err != nil {
		return TokenPair{}, err
	}
	if err := s.Sessions.Create(ctx, session); err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: accessToken, RefreshToken: session.RefreshToken, Role: account.Role}, nil
}

func (s *Service) findByEmail(ctx context.Context, email string) (contract.Account, error) {
	account, err := s.Accounts.FindByEmail(ctx, email)
	if errors.Is(err, contract.ErrAccountNotFound) {
		return contract.Account{}, domain.ErrEmailNotFound
	}
	return account, err
}
