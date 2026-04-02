#!/bin/bash

# Usage: ./scripts/generate-module.sh product
# This creates domain, service, repository, and handler for a new entity

if [ -z "$1" ]; then
    echo "❌ Error: Module name required"
    echo "Usage: ./scripts/generate-module.sh <module_name>"
    echo "Example: ./scripts/generate-module.sh product"
    exit 1
fi

MODULE_NAME=$1
MODULE_TITLE="$(tr '[:lower:]' '[:upper:]' <<< ${MODULE_NAME:0:1})${MODULE_NAME:1}"

echo "🚀 Generating module: ${MODULE_NAME}"

# 1. Create domain structure
echo "📁 Creating domain/${MODULE_NAME}..."
mkdir -p "domain/${MODULE_NAME}"

cat > "domain/${MODULE_NAME}/${MODULE_NAME}.go" <<EOF
package ${MODULE_NAME}

import (
	"time"
	"github.com/google/uuid"
)

type ${MODULE_TITLE} struct {
	ID        uuid.UUID \`json:"id" db:"id"\`
	Name      string    \`json:"name" db:"name"\`
	CreatedAt time.Time \`json:"created_at" db:"created_at"\`
	UpdatedAt time.Time \`json:"updated_at" db:"updated_at"\`
}

type Create${MODULE_TITLE}Request struct {
	Name string \`json:"name" validate:"required"\`
}

type Update${MODULE_TITLE}Request struct {
	ID   uuid.UUID \`json:"id"\`
	Name string    \`json:"name"\`
}
EOF

# 2. Create service
echo "📁 Creating service/${MODULE_NAME}..."
mkdir -p "service/${MODULE_NAME}"

cat > "service/${MODULE_NAME}/${MODULE_NAME}_service.go" <<EOF
package ${MODULE_NAME}

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	domain "YOUR_MODULE/domain/${MODULE_NAME}"
)

type Repository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.${MODULE_TITLE}, error)
	List(ctx context.Context, limit, offset int) ([]*domain.${MODULE_TITLE}, error)
	Create(ctx context.Context, req *domain.Create${MODULE_TITLE}Request) (string, error)
	Update(ctx context.Context, req *domain.Update${MODULE_TITLE}Request) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	repo   Repository
	logger zerolog.Logger
}

func NewService(repo Repository, logger zerolog.Logger) *Service {
	return &Service{
		repo:   repo,
		logger: logger.With().Str("service", "${MODULE_NAME}").Logger(),
	}
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*domain.${MODULE_TITLE}, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]*domain.${MODULE_TITLE}, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *Service) Create(ctx context.Context, req *domain.Create${MODULE_TITLE}Request) (string, error) {
	if req.Name == "" {
		return "", errors.New("name is required")
	}
	return s.repo.Create(ctx, req)
}

func (s *Service) Update(ctx context.Context, req *domain.Update${MODULE_TITLE}Request) error {
	return s.repo.Update(ctx, req)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
EOF

# 3. Create migration
echo "📁 Creating migration..."
TIMESTAMP=$(date +%s)
cat > "migrations/${TIMESTAMP}_create_${MODULE_NAME}_table.up.sql" <<EOF
CREATE TABLE IF NOT EXISTS ${MODULE_NAME}s (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_${MODULE_NAME}s_name ON ${MODULE_NAME}s(name);
EOF

cat > "migrations/${TIMESTAMP}_create_${MODULE_NAME}_table.down.sql" <<EOF
DROP TABLE IF EXISTS ${MODULE_NAME}s;
EOF

echo "✅ Module '${MODULE_NAME}' generated successfully!"
echo ""
echo "📝 Next steps:"
echo "  1. Update import paths in service/${MODULE_NAME}/${MODULE_NAME}_service.go"
echo "  2. Create internal/repository/postgres/${MODULE_NAME}.go"
echo "  3. Create internal/rest/${MODULE_NAME}.go (handler)"
echo "  4. Register routes in app/main.go"
echo "  5. Run: make migrate-up"
EOF

chmod +x "scripts/generate-module.sh"
