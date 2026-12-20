package platform

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type DropProduct struct {
	ProductID string
	Limit     int
}
type PickupConfig struct {
	Start, End time.Time
	Capacity   int
}

func validateProducts(ctx context.Context, tx pgx.Tx, bakery, owner string, products []DropProduct, demo bool) error {
	if len(products) < 1 || len(products) > 20 {
		return fmt.Errorf("Invalid product list")
	}
	pack, e := activePack(ctx, tx)
	if e != nil {
		return e
	}
	seen := map[string]bool{}
	for _, p := range products {
		if p.Limit < 1 || seen[p.ProductID] {
			return fmt.Errorf("Invalid product limit")
		}
		seen[p.ProductID] = true
		var ok bool
		if tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM products p JOIN bakeries b ON b.id=p.bakery_id WHERE b.id=$1 AND b.owner_id=$2 AND p.id=$3 AND p.reviewed AND b.training)`, bakery, owner, p.ProductID).Scan(&ok) != nil || !ok {
			return fmt.Errorf("Product access denied")
		}
		if !demo {
			var version, status string
			if tx.QueryRow(ctx, "SELECT pack_version,status FROM compliance_assessments WHERE product_id=$1 ORDER BY created DESC,id DESC LIMIT 1", p.ProductID).Scan(&version, &status) != nil || version != pack.Version || status != "requirements_met" {
				return fmt.Errorf("Current product assessment required")
			}
		}
	}
	return nil
}
func validWindows(w []PickupConfig) bool {
	if len(w) < 1 || len(w) > 20 {
		return false
	}
	for _, p := range w {
		if p.Capacity < 1 || !p.Start.Before(p.End) {
			return false
		}
	}
	return true
}
