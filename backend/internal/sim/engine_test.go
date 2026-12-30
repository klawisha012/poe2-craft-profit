package sim

import (
	"testing"

	"github.com/klawisha012/poe2-craft-profit/backend/internal/catalog"
	"github.com/klawisha012/poe2-craft-profit/backend/internal/market"
)

func mockSnapshot() *market.MarketSnapshot {
	prices := make(map[string]float64, len(catalog.Currencies))
	for _, c := range catalog.Currencies {
		prices[c.Key] = c.FallbackDiv
	}
	floors := make(map[string]market.TradeFloorSnapshot)
	for _, bp := range catalog.Blueprints() {
		floors[bp.ID] = market.TradeFloorSnapshot{
			CraftID:      bp.ID,
			WhiteBaseDiv: bp.DefaultWhiteBaseDiv,
			PrepBaseDiv:  bp.DefaultPrepBaseDiv,
			SellFloorDiv: bp.DefaultSellFloorDiv,
			SellHighDiv:  bp.DefaultSellHighDiv,
			ListingsIB:   bp.DefaultListingsIB,
		}
	}
	return &market.MarketSnapshot{
		League:          "Conquerors of Wraeclast",
		DivineToChaos:   14.2,
		DivineToExalted: 380.0,
		ChaosToExalted:  26.76,
		PriceMapDiv:     prices,
		TradeFloors:     floors,
	}
}

func TestEvaluateAllDeterministicAndSorted(t *testing.T) {
	snap := mockSnapshot()
	a := EvaluateAll(snap, 2000, 0, 42)
	b := EvaluateAll(snap, 2000, 0, 42)

	if len(a) != 8 {
		t.Fatalf("expected 8 blueprints, got %d", len(a))
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Best.MeanNetCostDiv != b[i].Best.MeanNetCostDiv {
			t.Fatalf("simulation not deterministic at index %d", i)
		}
		if i > 0 && a[i-1].Best.NetMarginFloorDiv < a[i].Best.NetMarginFloorDiv {
			t.Fatalf("results not sorted descending by NetMarginFloorDiv: %v < %v",
				a[i-1].Best.NetMarginFloorDiv, a[i].Best.NetMarginFloorDiv)
		}
		if len(a[i].Best.Breakdown) == 0 {
			t.Fatalf("craft %s has empty currency breakdown", a[i].ID)
		}
	}
}

func TestBootsRareBaseBeatsExpensiveWhiteBase(t *testing.T) {
	snap := mockSnapshot()
	evals := EvaluateAll(snap, 3000, 0, 99)
	for _, e := range evals {
		if e.ID != "boots_horror_2sock" {
			continue
		}
		if e.Best.VariantID != "boots_rare_res_base" {
			t.Fatalf("expected rare 1-5c boots strategy to beat 7-8c white base, got %s", e.Best.VariantID)
		}
		return
	}
	t.Fatal("boots_horror_2sock not found")
}
