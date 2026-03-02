package products

import (
	"context"
	"errors"
)

var (
	ErrInvalidName  = errors.New("invalid product name")
	ErrInvalidPrice = errors.New("invalid product price")
)

type AddParams struct {
	Name       string `json:"name"`
	PriceCents int    `json:"price_cents"`
}

func (p *AddParams) Validate() error {
	if p.Name == "" {
		return ErrInvalidName
	}
	if p.PriceCents <= 0 {
		return ErrInvalidPrice
	}
	return nil
}

//encore:api public method=POST path=/products
func (s *Service) Add(ctx context.Context, p *AddParams) (*Product, error) {
	product := &Product{
		Name:       p.Name,
		PriceCents: p.PriceCents,
	}
	if err := s.db.Create(product).Error; err != nil {
		return nil, err
	}
	return product, nil
}
