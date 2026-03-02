package products

import (
	"context"
	"testing"

	"encore.dev/et"
)

func TestDeleteSuccess(t *testing.T) {
	ctx := context.Background()

	db, _ = et.NewTestDatabase(ctx, "products")
	s, _ := initService()

	p := &Product{Name: "Test Product", PriceCents: 1000}
	if err := s.db.Create(p).Error; err != nil {
		t.Fatal(err)
	}

	if err := s.Delete(ctx, p.ID); err != nil {
		t.Fatal(err)
	}

	var count int64
	if err := s.db.Model(&Product{}).Where("id = ?", p.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("got %d products, want 0", count)
	}
}

func TestDeleteNotFound(t *testing.T) {
	ctx := context.Background()

	db, _ = et.NewTestDatabase(ctx, "products")
	s, _ := initService()

	if err := s.Delete(ctx, 999); err != nil {
		t.Fatal(err)
	}
}
