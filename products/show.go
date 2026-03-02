package products

import (
	"context"
	"errors"

	"encore.dev/beta/errs"
	"gorm.io/gorm"
)

//encore:api public method=GET path=/products/:id
func (s *Service) Show(ctx context.Context, id int) (*Product, error) {
	var product Product
	if err := s.db.First(&product, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &errs.Error{
				Code:    errs.NotFound,
				Message: "Product not found",
			}
		}

		return nil, err
	}

	return &product, nil
}
