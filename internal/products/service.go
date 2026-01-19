package products

import (
	"context"
)

type Service interface {
	ListProducts(ctx context.Context) ([]Product, error)
	FindProductByID(ctx context.Context, id int64) (Product, error)
}

type svc struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &svc{repo: repo}
}

func (s *svc) ListProducts(ctx context.Context) ([]Product, error) {
	return s.repo.List(ctx)
}

func (s *svc) FindProductByID(ctx context.Context, id int64) (Product, error) {
	return s.repo.FindById(ctx, int64(id))
}
