package products

import (
	"context"

	repo "github.com/volodymyr-miretskyi/go-ecom/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	AddProduct(ctx context.Context, args repo.AddProductParams) (int64, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *svc) AddProduct(ctx context.Context, args repo.AddProductParams) (int64, error) {
	return s.repo.AddProduct(ctx, args)
}
