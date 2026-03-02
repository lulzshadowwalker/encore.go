// Service pricing handles calculating cart prices.
package pricing

import (
	"context"
	"fmt"
	"math"

	"encore.app/products"
	"encore.dev/beta/errs"
)

type PricingItem struct {
	ProductID int
	Quanttiy  int
}

type PricingParams struct {
	Items []PricingItem
}

type PricingResponse struct {
	SubtotalCents int
	TaxCents      int
	DiscountCents int
	TotalCents    int
}

//encore:api public method=POST path=/pricing
func GetPricing(ctx context.Context, p PricingParams) (*PricingResponse, error) {
	mapped := make([]*BaseProduct, len(p.Items))
	for idx, item := range p.Items {
		product, err := products.Show(ctx, item.ProductID)
		if err != nil {
			return nil, &errs.Error{
				Code:    errs.NotFound,
				Message: fmt.Sprintf("Product with ID %d not found", item.ProductID),
			}
		}
		mapped[idx] = &BaseProduct{*product}
	}

	var subtotalCents int
	var discountedSubtotal int

	for idx, item := range p.Items {
		if item.Quanttiy <= 0 {
			continue
		}

		base := mapped[idx]
		unitCost, err := base.GetCostCents()
		if err != nil {
			return nil, err
		}

		lineQty := item.Quanttiy
		lineSubtotal := unitCost * lineQty
		subtotalCents += lineSubtotal

		modifier := PriceModifier(base)
		if lineQty >= 3 {
			discountModifier := NewDiscountModifier(base)
			modifier = discountModifier
		}

		discountedUnitCost, err := modifier.GetCostCents()
		if err != nil {
			return nil, err
		}

		discountedSubtotal += discountedUnitCost * lineQty
	}

	discountCents := max(subtotalCents-discountedSubtotal, 0)

	taxCents := int(math.Round(float64(discountedSubtotal) * 0.08))
	totalCents := discountedSubtotal + taxCents

	return &PricingResponse{
		SubtotalCents: subtotalCents,
		TaxCents:      taxCents,
		DiscountCents: discountCents,
		TotalCents:    totalCents,
	}, nil
}

type PriceModifier interface {
	GetCostCents() (int, error)
	GetDescription() string
}

type BaseProduct struct {
	products.Product
}

func (bp *BaseProduct) GetCostCents() (int, error) {
	return bp.PriceCents, nil
}

func (bp *BaseProduct) GetDescription() string {
	return bp.Name
}

type DiscountModifier struct {
	m PriceModifier
}

func NewDiscountModifier(m PriceModifier) DiscountModifier {
	return DiscountModifier{m}
}

func (d DiscountModifier) GetCostCents() (int, error) {
	cost, err := d.m.GetCostCents()
	if err != nil {
		return 0, err
	}

	return int(float64(cost) * 0.9), nil
}

func (d DiscountModifier) GetDescription() string {
	return d.m.GetDescription() + " with discount"
}
