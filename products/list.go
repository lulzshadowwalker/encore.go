package products

import "context"

type ListResponse struct {
	Products []Product `json:"products"`
}

//encore:api public method=GET path=/products
func (s *Service) List(ctx context.Context) (*ListResponse, error) {
	var products []Product
	if err := s.db.Find(&products).Error; err != nil {
		return nil, err
	}
	return &ListResponse{Products: products}, nil
}
