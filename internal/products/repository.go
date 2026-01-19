package products

import "context"

type Repository interface {
	List(ctx context.Context) ([]Product, error)
	FindById(ctx context.Context, id int64) (Product, error)
}
