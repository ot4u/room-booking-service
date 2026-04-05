package repository

import (
	"github.com/avito-internships/test-backend-1-ot4u/internal/database/sqlc"
)

type Repository struct {
	db sqlc.DBTX
	q  *sqlc.Queries
}

func New(db sqlc.DBTX) *Repository {
	return &Repository{db: db, q: sqlc.New(db)}
}
