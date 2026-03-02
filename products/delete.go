package products

import "context"

//encore:api public method=DELETE path=/products/:id
func (s *Service) Delete(ctx context.Context, id int) error {
	if err := s.db.Delete(&Product{}, id).Error; err != nil {
		return err
	}
	return nil
}
