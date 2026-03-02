package products

import (
	"context"
	"testing"

	"encore.dev/beta/errs"
	"encore.dev/et"
)

func TestShowNotFound(t *testing.T) {
	ctx := context.Background()

	db, _ = et.NewTestDatabase(ctx, "products")
	s, _ := initService()

	_, err := s.Show(ctx, 1)
	if err == nil {
		t.Fatal("expected error")
	}
	e, ok := err.(*errs.Error)
	if !ok || e.Code != errs.NotFound {
		t.Fatalf("got error %v, want NotFound", err)
	}
}

func TestShowSuccess(t *testing.T) {
	ctx := context.Background()

	db, _ = et.NewTestDatabase(ctx, "products")
	s, _ := initService()

	p := &Product{Name: "Test Product", PriceCents: 1000}
	if err := s.db.Create(p).Error; err != nil {
		t.Fatal(err)
	}

	product, err := s.Show(ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if product.ID != p.ID {
		t.Fatalf("got id %d, want %d", product.ID, p.ID)
	}
	if product.Name != p.Name {
		t.Fatalf("got name %q, want %q", product.Name, p.Name)
	}
	if product.PriceCents != p.PriceCents {
		t.Fatalf("got price %d, want %d", product.PriceCents, p.PriceCents)
	}
}
