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

	if len(a) < 20 {
		t.Fatalf("expected full-market catalog (>=20 blueprints), got %d", len(a))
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

func TestBootsWhiteT3BeatsRibDesecratePerCraftOfExile(t *testing.T) {
	snap := mockSnapshot()
	evals := EvaluateAll(snap, 3000, 0, 99)
	for _, e := range evals {
		if e.ID != "boots_horror_2sock" {
			continue
		}
		// Craft of Exile Conquerors 1.0.0 exact weights: 35% MS is 1000/2000 (50%) of ilvl 70+ boot prefixes,
		// whereas Ancient Rib (minLvl 40) is only 1000/17000 (30.5% with Echoes) -> white T3 wins!
		if e.Best.VariantID != "boots_white_t3" {
			t.Fatalf("expected white T3 boots (50%% ilvl70+ MS prefix pool) to beat Rib desecrate, got %s", e.Best.VariantID)
		}
		return
	}
	t.Fatal("boots_horror_2sock not found")
}

func TestSolarPrepBeatsChaosSpamPerCraftOfExile(t *testing.T) {
	snap := mockSnapshot()
	evals := EvaluateAll(snap, 2000, 0, 55)
	for _, e := range evals {
		if e.ID != "solar_amulet_4" {
			continue
		}
		// Craft of Exile Conquerors 1.0.0: +3 Melee weight is 100/54900 (0.18% suffix), so prep +3 beats Greater Chaos spam.
		if e.Best.VariantID != "solar_prep_melee3" {
			t.Fatalf("expected solar_prep_melee3 to beat Greater Chaos spam, got %s", e.Best.VariantID)
		}
		return
	}
	t.Fatal("solar_amulet_4 not found")
}

func TestStageSkipValuationReconciles(t *testing.T) {
	snap := mockSnapshot()
	evals := EvaluateAll(snap, 1000, 0, 77)
	for _, e := range evals {
		if len(e.ValuableMods) == 0 {
			t.Fatalf("craft %s has empty ValuableMods", e.ID)
		}
		for _, st := range e.Best.Flow {
			if st.Kind == "omen" || st.Kind == "finish" {
				continue
			}
			sum := st.StageCostDiv + st.RemainingCostDiv
			diff := sum - e.Best.MeanNetCostDiv
			if diff < -0.05 || diff > 0.05 {
				t.Fatalf("craft %s step %d cost does not reconcile: stage %.2f + rem %.2f = %.2f vs ev %.2f",
					e.ID, st.StepNum, st.StageCostDiv, st.RemainingCostDiv, sum, e.Best.MeanNetCostDiv)
			}
			if st.TradeURL == "" {
				t.Fatalf("craft %s step %d missing stage TradeURL", e.ID, st.StepNum)
			}
		}
	}
}

func TestTrapsAreDynamicNotHardcoded(t *testing.T) {
	snap := mockSnapshot()
	evals := EvaluateAll(snap, 2000, 0, 77)
	traps := DeriveTraps(evals, snap.DivineToChaos, snap.DivineToExalted)

	if len(traps) == 0 {
		t.Fatal("expected dynamically detected traps on default market snapshot")
	}

	// Verify previously dead niche disappears from traps if its market floor rises well above EV.
	tiara := snap.TradeFloors["tiara_450_es"]
	tiara.SellFloorDiv = 100.0
	tiara.SellHighDiv = 120.0
	tiara.ListingsIB = 100
	snap.TradeFloors["tiara_450_es"] = tiara

	// And verify a profitable craft turns into a trap if its sell floor crashes below EV.
	dagger := snap.TradeFloors["dagger_800"]
	dagger.SellFloorDiv = 5.0
	dagger.SellHighDiv = 8.0
	snap.TradeFloors["dagger_800"] = dagger

	evals2 := EvaluateAll(snap, 2000, 0, 77)
	traps2 := DeriveTraps(evals2, snap.DivineToChaos, snap.DivineToExalted)

	foundTiara, foundDagger := false, false
	for _, tr := range traps2 {
		if tr.CraftID == "tiara_450_es" {
			foundTiara = true
		}
		if tr.CraftID == "dagger_800" {
			foundDagger = true
		}
	}
	if foundTiara {
		t.Fatal("tiara_450_es should leave traps once sell floor exceeds crafting EV")
	}
	if !foundDagger {
		t.Fatal("dagger_800 should enter traps once sell floor crashes below crafting EV")
	}
}

func TestCraftFlowIsOneCurrencyPerStep(t *testing.T) {
	snap := mockSnapshot()
	evals := EvaluateAll(snap, 500, 0, 123)
	for _, e := range evals {
		for _, v := range e.Variants {
			if len(v.Flow) < 3 {
				t.Fatalf("variant %s/%s has too few flow steps: %d", e.ID, v.VariantID, len(v.Flow))
			}
			if v.Flow[len(v.Flow)-1].Kind != "finish" {
				t.Fatalf("variant %s/%s must end with finish node, got %s", e.ID, v.VariantID, v.Flow[len(v.Flow)-1].Kind)
			}
			for _, st := range v.Flow {
				if st.Kind == "orb" || st.Kind == "omen" || st.Kind == "decision" {
					if st.CurrencyKey == "" || st.CurrencyRu == "" {
						t.Fatalf("variant %s/%s step %d missing single currency info", e.ID, v.VariantID, st.StepNum)
					}
				}
			}
		}
	}
}
