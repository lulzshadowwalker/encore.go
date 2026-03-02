package products

import (
	"context"
	"testing"

	"encore.dev/et"
)

func TestAdd(t *testing.T) {
	ctx := context.Background()

	db, _ = et.NewTestDatabase(ctx, "products")
	s, _ := initService()

	params := &AddParams{
		Name:       "Test Product",
		PriceCents: 1000,
	}

	product, err := s.Add(ctx, params)
	if err != nil {
		t.Fatal(err)
	}
	if product.ID <= 0 {
		t.Fatalf("got id %d, want positive integer", product.ID)
	}
	if product.Name != params.Name {
		t.Fatalf("got name %q, want %q", product.Name, params.Name)
	}
	if product.PriceCents != params.PriceCents {
		t.Fatalf("got price %d, want %d", product.PriceCents, params.PriceCents)
	}
}
