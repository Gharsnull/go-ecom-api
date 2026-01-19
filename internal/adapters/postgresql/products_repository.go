package postgresql

import (
	"context"

	repo "github.com/gharsnull/go-ecom/internal/adapters/postgresql/sqlc"
	"github.com/gharsnull/go-ecom/internal/products"
)

type ProductsRepository struct {
	q *repo.Queries
}

func NewProductsRepository(q *repo.Queries) *ProductsRepository {
	return &ProductsRepository{q: q}
}

func (r *ProductsRepository) List(ctx context.Context) ([]products.Product, error) {
	rows, err := r.q.ListProducts(ctx)

	if err != nil {
		return nil, err
	}

	res := make([]products.Product, 0, len(rows))
	for _, p := range rows {
		res = append(res, products.Product{
			ID:    p.ID,
			Name:  p.Name,
			Price: int64(p.PriceInCents),
		})
	}

	return res, nil
}

func (r *ProductsRepository) FindById(ctx context.Context, id int64) (products.Product, error) {
	p, err := r.q.FindProductByID(ctx, id)
	if err != nil {
		return products.Product{}, err
	}

	return products.Product{
		ID:    p.ID,
		Name:  p.Name,
		Price: int64(p.PriceInCents),
	}, nil
}
