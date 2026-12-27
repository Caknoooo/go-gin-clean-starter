package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/domain"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/postgres"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	_ application.Repository = (*Repository)(nil)

	likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

	sortableColumns = map[string]bool{
		"id": true, "name": true, "email": true, "telp_number": true, "role": true,
		"is_verified": true, "created_at": true, "updated_at": true,
	}
)

type userRecord struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name       string
	Email      string
	TelpNumber string
	Password   string
	Role       string
	ImageURL   string `gorm:"column:image_url"`
	IsVerified bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (userRecord) TableName() string {
	return "users"
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, user domain.User) error {
	record := userRecord{
		ID:         user.ID,
		Name:       user.Name,
		Email:      user.Email,
		TelpNumber: user.TelpNumber,
		Password:   user.PasswordHash,
		Role:       string(user.Role),
		ImageURL:   user.ImageURL,
		IsVerified: user.IsVerified,
	}
	return translate(postgres.Conn(ctx, r.db).Create(&record).Error)
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return r.find(ctx, "id = ?", id)
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return r.find(ctx, "email = ?", email)
}

func (r *Repository) List(ctx context.Context, query application.ListQuery) ([]domain.User, int64, error) {
	filtered := postgres.Conn(ctx, r.db).Model(&userRecord{})
	if query.Search != "" {
		filtered = filtered.Where("name ILIKE ?", "%"+likeEscaper.Replace(query.Search)+"%")
	}
	filtered = filtered.Session(&gorm.Session{})

	var total int64
	if err := filtered.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filtered
	if sortableColumns[query.SortBy] {
		page = page.Order(clause.OrderByColumn{Column: clause.Column{Name: query.SortBy}, Desc: query.Descending})
	}
	var records []userRecord
	if err := page.Order("id").Offset(query.Offset).Limit(query.Limit).Find(&records).Error; err != nil {
		return nil, 0, err
	}

	users := make([]domain.User, 0, len(records))
	for _, record := range records {
		users = append(users, record.toDomain())
	}
	return users, total, nil
}

func (r *Repository) UpdateProfile(ctx context.Context, user domain.User) error {
	return affected(r.byID(ctx, user.ID).Updates(map[string]any{
		"name":        user.Name,
		"email":       user.Email,
		"telp_number": user.TelpNumber,
	}), domain.ErrNotFound)
}

func (r *Repository) MarkVerified(ctx context.Context, id uuid.UUID) error {
	return affected(r.byID(ctx, id).Update("is_verified", true), domain.ErrNotFound)
}

func (r *Repository) ReplacePassword(ctx context.Context, id uuid.UUID, currentHash, newHash string) error {
	return affected(r.byID(ctx, id).Where("password = ?", currentHash).Update("password", newHash), domain.ErrCredentialChanged)
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	return affected(r.byID(ctx, id).Delete(&userRecord{}), domain.ErrNotFound)
}

func (r *Repository) byID(ctx context.Context, id uuid.UUID) *gorm.DB {
	return postgres.Conn(ctx, r.db).Model(&userRecord{}).Where("id = ?", id)
}

func (r *Repository) find(ctx context.Context, condition string, value any) (domain.User, error) {
	var record userRecord
	if err := postgres.Conn(ctx, r.db).Where(condition, value).Take(&record).Error; err != nil {
		return domain.User{}, translate(err)
	}
	return record.toDomain(), nil
}

func (r userRecord) toDomain() domain.User {
	return domain.User{
		ID:           r.ID,
		Name:         r.Name,
		Email:        r.Email,
		TelpNumber:   r.TelpNumber,
		PasswordHash: r.Password,
		Role:         domain.Role(r.Role),
		ImageURL:     r.ImageURL,
		IsVerified:   r.IsVerified,
	}
}

func affected(result *gorm.DB, missing error) error {
	if result.Error != nil {
		return translate(result.Error)
	}
	if result.RowsAffected == 0 {
		return missing
	}
	return nil
}

func translate(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return domain.ErrNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return domain.ErrEmailTaken
	default:
		return err
	}
}
