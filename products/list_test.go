package products

import (
	"context"
	"testing"

	"encore.dev/et"
)

func TestListEmpty(t *testing.T) {
	ctx := context.Background()

	db, _ = et.NewTestDatabase(ctx, "products")
	s, _ := initService()

	resp, err := s.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Products) != 0 {
		t.Fatalf("got %d products, want 0", len(resp.Products))
	}
}

func TestListWithProducts(t *testing.T) {
	ctx := context.Background()

	db, _ = et.NewTestDatabase(ctx, "products")
	s, _ := initService()

	p1 := &Product{Name: "Test Product 1", PriceCents: 1000}
	p2 := &Product{Name: "Test Product 2", PriceCents: 2000}
	if err := s.db.Create(p1).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.db.Create(p2).Error; err != nil {
		t.Fatal(err)
	}

	resp, err := s.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Products) != 2 {
		t.Fatalf("got %d products, want 2", len(resp.Products))
	}
	if resp.Products[0].Name != p1.Name {
		t.Fatalf("got first product %q, want %q", resp.Products[0].Name, p1.Name)
	}
	if resp.Products[1].Name != p2.Name {
		t.Fatalf("got second product %q, want %q", resp.Products[1].Name, p2.Name)
	}
}
