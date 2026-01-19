package app

import (
	"github.com/gharsnull/go-ecom/internal/adapters/postgresql"
	repo "github.com/gharsnull/go-ecom/internal/adapters/postgresql/sqlc"
	"github.com/gharsnull/go-ecom/internal/products"
	"github.com/jackc/pgx/v5"
)

type Repositories struct {
	Products products.Repository
}

type Deps struct {
	Repos Repositories
}

func NewDeps(db *pgx.Conn) Deps {
	q := repo.New(db)

	return Deps{
		Repos: Repositories{
			Products: postgresql.NewProductsRepository(q),
		},
	}
}
