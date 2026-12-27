package postgres

import (
	"context"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/domain"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/postgres"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ application.SessionRepository = (*SessionRepository)(nil)

type sessionRecord struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid"`
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (sessionRecord) TableName() string {
	return "refresh_tokens"
}

type SessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(ctx context.Context, session domain.Session) error {
	return postgres.Conn(ctx, r.db).Create(&sessionRecord{
		ID:        session.ID,
		UserID:    session.UserID,
		Token:     session.RefreshToken,
		ExpiresAt: session.ExpiresAt,
	}).Error
}

func (r *SessionRepository) Consume(ctx context.Context, refreshToken string) (domain.Session, error) {
	var records []sessionRecord
	err := postgres.Conn(ctx, r.db).Clauses(clause.Returning{}).Where("token = ?", refreshToken).Delete(&records).Error
	if err != nil {
		return domain.Session{}, err
	}
	if len(records) == 0 {
		return domain.Session{}, domain.ErrRefreshTokenNotFound
	}
	record := records[0]
	return domain.Session{
		ID:           record.ID,
		UserID:       record.UserID,
		RefreshToken: record.Token,
		ExpiresAt:    record.ExpiresAt,
	}, nil
}

func (r *SessionRepository) DeleteByUser(ctx context.Context, userID uuid.UUID) error {
	return postgres.Conn(ctx, r.db).Where("user_id = ?", userID).Delete(&sessionRecord{}).Error
}
