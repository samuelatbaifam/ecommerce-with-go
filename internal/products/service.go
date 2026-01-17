package products

import "context"

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) List(ctx context.Context) ([]Product, error) {
	return []Product{}, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Product, error) {
	return &Product{ID: id}, nil
}

func (s *Service) Create(ctx context.Context, p Product) (*Product, error) {
	p.ID = "generated-id"
	return &p, nil
}

func (s *Service) Update(ctx context.Context, id string, p Product) (*Product, error) {
	p.ID = id
	return &p, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return nil
}
