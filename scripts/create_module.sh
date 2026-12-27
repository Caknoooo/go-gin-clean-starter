#!/usr/bin/env bash
set -euo pipefail

name=${1:-}
table=${2:-${name}s}
snake_case='^[a-z][a-z0-9]*(_[a-z0-9]+)*$'
if ! [[ $name =~ $snake_case && $table =~ $snake_case ]]; then
    echo "Usage: ./scripts/create_module.sh <module_name> [table_name] (snake_case)" >&2
    exit 1
fi

to_pascal() {
    echo "$1" | awk -F_ '{ for (i = 1; i <= NF; i++) printf "%s%s", toupper(substr($i, 1, 1)), substr($i, 2) }'
}

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

dir=internal/modules/$name
if [ -e "$dir" ]; then
    echo "Module $name already exists" >&2
    exit 1
fi

pascal=$(to_pascal "$name")
plural=$(to_pascal "$table")
label=${name//_/ }
project=$(awk '/^module / { print $2; exit }' go.mod)
base=$project/$dir
migration=migrations/$(date +%Y%m%d%H%M%S)_create_${table}_table

mkdir -p "$dir"/{domain,application,adapter/http,adapter/postgres}

cat > "$dir/domain/errors.go" << TEMPLATE
package domain

import "$project/internal/shared/fault"

var ErrNotFound = fault.New("$label not found")
TEMPLATE

cat > "$dir/domain/$name.go" << TEMPLATE
package domain

import "github.com/google/uuid"

type $pascal struct {
	ID   uuid.UUID
	Name string
}

func New(name string) $pascal {
	return $pascal{ID: uuid.New(), Name: name}
}
TEMPLATE

cat > "$dir/application/ports.go" << TEMPLATE
package application

import (
	"context"

	"$base/domain"
	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, item domain.$pascal) error
	FindByID(ctx context.Context, id uuid.UUID) (domain.$pascal, error)
}
TEMPLATE

cat > "$dir/application/service.go" << TEMPLATE
package application

import (
	"context"

	"$base/domain"
	"github.com/google/uuid"
)

type Service struct {
	items Repository
}

func NewService(items Repository) *Service {
	return &Service{items: items}
}

func (s *Service) Create(ctx context.Context, name string) (domain.$pascal, error) {
	item := domain.New(name)
	if err := s.items.Create(ctx, item); err != nil {
		return domain.$pascal{}, err
	}
	return item, nil
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (domain.$pascal, error) {
	return s.items.FindByID(ctx, id)
}
TEMPLATE

cat > "$dir/application/service_test.go" << TEMPLATE
package application_test

import (
	"context"
	"testing"

	"$base/application"
	"$base/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memory map[uuid.UUID]domain.$pascal

func (m memory) Create(_ context.Context, item domain.$pascal) error {
	m[item.ID] = item
	return nil
}

func (m memory) FindByID(_ context.Context, id uuid.UUID) (domain.$pascal, error) {
	item, ok := m[id]
	if !ok {
		return domain.$pascal{}, domain.ErrNotFound
	}
	return item, nil
}

func TestCreateThenGet(t *testing.T) {
	service := application.NewService(memory{})
	created, err := service.Create(t.Context(), "example")
	require.NoError(t, err)

	found, err := service.Get(t.Context(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, created, found)

	_, err = service.Get(t.Context(), uuid.New())
	assert.ErrorIs(t, err, domain.ErrNotFound)
}
TEMPLATE

cat > "$dir/adapter/postgres/repository.go" << TEMPLATE
package postgres

import (
	"context"
	"errors"
	"time"

	"$base/application"
	"$base/domain"
	"$project/internal/platform/postgres"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var _ application.Repository = (*Repository)(nil)

type record struct {
	ID        uuid.UUID \`gorm:"type:uuid;primaryKey"\`
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (record) TableName() string {
	return "$table"
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, item domain.$pascal) error {
	return postgres.Conn(ctx, r.db).Create(&record{ID: item.ID, Name: item.Name}).Error
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (domain.$pascal, error) {
	var found record
	err := postgres.Conn(ctx, r.db).Where("id = ?", id).Take(&found).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.$pascal{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.$pascal{}, err
	}
	return domain.$pascal{ID: found.ID, Name: found.Name}, nil
}
TEMPLATE

cat > "$dir/adapter/http/dto.go" << TEMPLATE
package http

import "$base/domain"

type (
	CreateRequest struct {
		Name string \`json:"name" form:"name" binding:"required,max=100"\`
	}

	Response struct {
		ID   string \`json:"id"\`
		Name string \`json:"name"\`
	}
)

func toResponse(item domain.$pascal) Response {
	return Response{ID: item.ID.String(), Name: item.Name}
}
TEMPLATE

cat > "$dir/adapter/http/handler.go" << TEMPLATE
package http

import (
	"net/http"

	"$base/application"
	"$base/domain"
	"$project/internal/platform/httpx"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router gin.IRouter, guard httpx.Guard) {
	routes := router.Group("/api/$name", guard.Authenticated())
	routes.POST("", h.create)
	routes.GET("/:id", h.get)
}

func (h *Handler) create(ctx *gin.Context) {
	request, ok := httpx.Bind[CreateRequest](ctx)
	if !ok {
		return
	}

	item, err := h.service.Create(ctx.Request.Context(), request.Name)
	if err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, "failed create $label", err)
		return
	}
	httpx.OK(ctx, "success create $label", toResponse(item))
}

func (h *Handler) get(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		httpx.Fail(ctx, http.StatusNotFound, "failed get $label", domain.ErrNotFound)
		return
	}

	item, err := h.service.Get(ctx.Request.Context(), id)
	if err != nil {
		httpx.Fail(ctx, http.StatusNotFound, "failed get $label", err)
		return
	}
	httpx.OK(ctx, "success get $label", toResponse(item))
}
TEMPLATE

cat > "$dir/module.go" << TEMPLATE
package $name

import (
	"$base/adapter/http"
	"$base/application"
	"$project/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Module struct {
	handler *http.Handler
}

func New(items application.Repository) *Module {
	return &Module{handler: http.NewHandler(application.NewService(items))}
}

func (m *Module) RegisterRoutes(router gin.IRouter, guard httpx.Guard) {
	m.handler.RegisterRoutes(router, guard)
}
TEMPLATE

cat > "$migration.up.sql" << TEMPLATE
CREATE TABLE $table (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name varchar(100) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
TEMPLATE
echo "DROP TABLE IF EXISTS $table;" > "$migration.down.sql"

gofmt -w "$dir"

cat << MESSAGE
Module $name created in $dir
Migration created: $migration.up.sql

Wire it up:
  1. internal/app/app.go, struct Stores:    $plural ${name}app.Repository
  2. internal/app/app.go, list of modules:  $name.New(stores.$plural),
  3. internal/app/run.go, PostgresStores:   $plural: ${name}postgres.NewRepository(db),
  4. make migrate
MESSAGE
