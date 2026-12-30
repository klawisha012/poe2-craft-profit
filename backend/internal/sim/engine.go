package sim

import (
	"math"
	"math/rand/v2"
	"sort"

	"github.com/klawisha012/poe2-craft-profit/backend/internal/catalog"
	"github.com/klawisha012/poe2-craft-profit/backend/internal/market"
)

// CurrencyUsage summarizes average consumption of one Russian currency per completed craft.
type CurrencyUsage struct {
	Key        string  `json:"key"`
	RuName     string  `json:"ruName"`
	AvgQty     float64 `json:"avgQty"`
	UnitDiv    float64 `json:"unitDiv"`
	AvgCostDiv float64 `json:"avgCostDiv"`
}

// VariantSimResult holds the full Monte Carlo distribution for one strategy variant.
type VariantSimResult struct {
	VariantID          string                     `json:"variantId"`
	NameRu             string                     `json:"nameRu"`
	SummaryRu          string                     `json:"summaryRu"`
	BaseModeRu         string                     `json:"baseModeRu"`
	BaseCostDiv        float64                    `json:"baseCostDiv"`
	Trials             int                        `json:"trials"`
	MeanGrossCostDiv   float64                    `json:"meanGrossCostDiv"`
	MeanExitRevenueDiv float64                    `json:"meanExitRevenueDiv"`
	MeanNetCostDiv     float64                    `json:"meanNetCostDiv"`
	MedianCostDiv      float64                    `json:"medianCostDiv"`
	P90CostDiv         float64                    `json:"p90CostDiv"`
	AvgBasesUsed       float64                    `json:"avgBasesUsed"`
	SuccessPerBasePct  float64                    `json:"successPerBasePct"`
	NetMarginFloorDiv  float64                    `json:"netMarginFloorDiv"`
	NetMarginHighDiv   float64                    `json:"netMarginHighDiv"`
	ROIFloorPct        float64                    `json:"roiFloorPct"`
	ROIHighPct         float64                    `json:"roiHighPct"`
	RecommendedBankDiv float64                    `json:"recommendedBankDiv"`
	Breakdown          []CurrencyUsage            `json:"breakdown"`
	StepsRu            []catalog.StrategyStepDesc `json:"stepsRu"`
	IsWinner           bool                       `json:"isWinner"`
}

// CraftEvaluation is the complete ranked card for one meta craft.
type CraftEvaluation struct {
	ID               string                    `json:"id"`
	Rank             int                       `json:"rank"`
	NameRu           string                    `json:"nameRu"`
	BasesRu          string                    `json:"basesRu"`
	MetaArchetypesRu string                    `json:"metaArchetypesRu"`
	MetaDemandPct    float64                   `json:"metaDemandPct"`
	TargetSpecRu     string                    `json:"targetSpecRu"`
	ExitRuleRu       string                    `json:"exitRuleRu"`
	WhiteBaseLabelRu string                    `json:"whiteBaseLabelRu"`
	PrepBaseLabelRu  string                    `json:"prepBaseLabelRu"`
	Floor            market.TradeFloorSnapshot `json:"floor"`
	SellFilterHint   string                    `json:"sellFilterHint"`
	BaseFilterHint   string                    `json:"baseFilterHint"`
	Best             VariantSimResult          `json:"best"`
	Variants         []VariantSimResult        `json:"variants"`
	FitsBankroll     bool                      `json:"fitsBankroll"`
	Profitable       bool                      `json:"profitable"`
}

// EvaluateAll runs automatic Monte Carlo simulations across every blueprint and variant,
// automatically selects the highest-margin strategy per item, and sorts items by max net margin.
func EvaluateAll(snap *market.MarketSnapshot, trials int, bankrollDiv float64, seed uint64) []CraftEvaluation {
	if trials < 500 {
		trials = 500
	}
	if trials > 25000 {
		trials = 25000
	}
	curDefs := catalog.CurrencyByKey()
	bps := catalog.Blueprints()
	evals := make([]CraftEvaluation, 0, len(bps))

	for i, bp := range bps {
		floor, ok := snap.TradeFloors[bp.ID]
		if !ok {
			floor = market.TradeFloorSnapshot{
				CraftID:      bp.ID,
				WhiteBaseDiv: bp.DefaultWhiteBaseDiv,
				PrepBaseDiv:  bp.DefaultPrepBaseDiv,
				SellFloorDiv: bp.DefaultSellFloorDiv,
				SellHighDiv:  bp.DefaultSellHighDiv,
				ListingsIB:   bp.DefaultListingsIB,
			}
		}

		variants := make([]VariantSimResult, 0, len(bp.Variants))
		bestIdx := 0
		for j, v := range bp.Variants {
			baseCost := floor.PrepBaseDiv
			if v.BaseQueryKey == "white" {
				baseCost = floor.WhiteBaseDiv
			}
			res := SimulateVariant(v, baseCost, floor.SellFloorDiv, floor.SellHighDiv, snap.PriceMapDiv, curDefs, trials, seed+uint64(i*97+j*13))
			variants = append(variants, res)
			if res.NetMarginFloorDiv > variants[bestIdx].NetMarginFloorDiv {
				bestIdx = j
			}
		}
		variants[bestIdx].IsWinner = true
		best := variants[bestIdx]

		sellHint := ""
		if bp.SellQuery != nil {
			sellHint = bp.SellQuery.FilterHint
		}
		baseHint := ""
		if bp.WhiteBaseQuery != nil {
			baseHint = bp.WhiteBaseQuery.FilterHint
		} else if bp.PrepBaseQuery != nil {
			baseHint = bp.PrepBaseQuery.FilterHint
		}

		fits := bankrollDiv <= 0 || best.RecommendedBankDiv <= bankrollDiv
		evals = append(evals, CraftEvaluation{
			ID:               bp.ID,
			NameRu:           bp.NameRu,
			BasesRu:          bp.BasesRu,
			MetaArchetypesRu: bp.MetaArchetypesRu,
			MetaDemandPct:    bp.MetaDemandPct,
			TargetSpecRu:     bp.TargetSpecRu,
			ExitRuleRu:       bp.ExitRuleRu,
			WhiteBaseLabelRu: bp.WhiteBaseLabelRu,
			PrepBaseLabelRu:  bp.PrepBaseLabelRu,
			Floor:            floor,
			SellFilterHint:   sellHint,
			BaseFilterHint:   baseHint,
			Best:             best,
			Variants:         variants,
			FitsBankroll:     fits,
			Profitable:       best.NetMarginFloorDiv > 0,
		})
	}

	sort.Slice(evals, func(i, j int) bool {
		return evals[i].Best.NetMarginFloorDiv > evals[j].Best.NetMarginFloorDiv
	})
	for i := range evals {
		evals[i].Rank = i + 1
	}
	return evals
}

// SimulateVariant runs N automated Craft-of-Exile-style Monte Carlo trials until a finished target item is crafted.
func SimulateVariant(
	v catalog.StrategyVariant,
	baseCostDiv float64,
	sellFloorDiv float64,
	sellHighDiv float64,
	prices map[string]float64,
	curDefs map[string]catalog.CurrencyDef,
	trials int,
	seed uint64,
) VariantSimResult {
	rng := rand.New(rand.NewPCG(seed+1, seed*6364136223846793005+1442695040888963407))
	priceOf := func(k string) float64 {
		if k == "" {
			return 0
		}
		if p, ok := prices[k]; ok && p > 0 {
			return p
		}
		if d, ok := curDefs[k]; ok {
			return d.FallbackDiv
		}
		return 0
	}

	netCosts := make([]float64, trials)
	var sumGross, sumExit, sumNet, sumBases float64
	totalQty := make(map[string]float64)

	for t := 0; t < trials; t++ {
		var gross, exitRev float64
		var basesUsed float64
		completed := false

		// Repeat base attempts until 1 finished target item is produced (capped at 40 bases for safety).
		for attempt := 0; attempt < 40 && !completed; attempt++ {
			basesUsed++
			gross += baseCostDiv
			totalQty["__base__"]++
			failed := false

			for _, op := range v.Ops {
				if failed {
					break
				}
				switch op.Kind {
				case catalog.RuleBuyPreparedBase:
					// Base already paid at start of attempt.

				case catalog.RuleRollMagicBase:
					// Simulate rolling a white base until hitting a T1/T2 starter mod (buying new white bases on miss).
					p := clampProb(op.SuccessProb, 0.15)
					maxTries := op.MaxRetries
					if maxTries <= 0 {
						maxTries = 15
					}
					hit := false
					for r := 0; r < maxTries; r++ {
						if r > 0 {
							basesUsed++
							gross += baseCostDiv
							totalQty["__base__"]++
						}
						// Step 1: Transmute
						gross += priceOf(op.CurrencyKey)
						totalQty[op.CurrencyKey]++
						if rng.Float64() < p*0.65 {
							// Hit on Transmute -> apply Aug + Regal
							gross += priceOf(op.AuxCurrencyKey) + priceOf(op.OmenKey)
							totalQty[op.AuxCurrencyKey]++
							totalQty[op.OmenKey]++
							hit = true
							break
						}
						// Missed on Transmute -> cheap Aug check
						gross += priceOf(op.AuxCurrencyKey)
						totalQty[op.AuxCurrencyKey]++
						if rng.Float64() < p*0.50 {
							gross += priceOf(op.OmenKey)
							totalQty[op.OmenKey]++
							hit = true
							break
						}
					}
					if !hit {
						failed = true
					}

				case catalog.RuleQualityAndCatalyst:
					q := op.Qty
					if q <= 0 {
						q = 1
					}
					gross += priceOf(op.CurrencyKey) * q
					totalQty[op.CurrencyKey] += q
					if op.AuxCurrencyKey != "" {
						gross += priceOf(op.AuxCurrencyKey) * 2
						totalQty[op.AuxCurrencyKey] += 2
					}

				case catalog.RuleFracture:
					p := clampProb(op.SuccessProb, 0.25)
					gross += priceOf(op.CurrencyKey)
					totalQty[op.CurrencyKey]++
					if rng.Float64() >= p {
						// Missed fracture -> check exit liquidity recovery
						if op.ExitValueDiv > 0 && rng.Float64() < op.ExitProb {
							exitRev += op.ExitValueDiv
						}
						failed = true
					}

				case catalog.RuleChaosRollMod:
					p := clampProb(op.SuccessProb, 0.05)
					maxTries := op.MaxRetries
					if maxTries <= 0 {
						maxTries = 50
					}
					hit := false
					for r := 0; r < maxTries; r++ {
						gross += priceOf(op.CurrencyKey)
						totalQty[op.CurrencyKey]++
						if rng.Float64() < p {
							hit = true
							break
						}
					}
					if !hit {
						failed = true
					}

				case catalog.RuleForgemark:
					p := clampProb(op.SuccessProb, 0.65)
					maxTries := op.MaxRetries
					if maxTries <= 0 {
						maxTries = 1
					}
					hit := false
					for r := 0; r < maxTries; r++ {
						gross += priceOf(op.CurrencyKey)
						totalQty[op.CurrencyKey]++
						if rng.Float64() < p {
							hit = true
							break
						}
					}
					if !hit {
						failed = true
					}

				case catalog.RuleCrystalEssence:
					p := clampProb(op.SuccessProb, 1.0)
					gross += priceOf(op.OmenKey) + priceOf(op.CurrencyKey)
					totalQty[op.OmenKey]++
					totalQty[op.CurrencyKey]++
					if rng.Float64() >= p {
						if op.ExitValueDiv > 0 && rng.Float64() < op.ExitProb {
							exitRev += op.ExitValueDiv
						}
						failed = true
					}

				case catalog.RuleAbyssDesecrate:
					p := clampProb(op.SuccessProb, 0.55)
					maxTries := op.MaxRetries
					if maxTries <= 0 {
						maxTries = 1
					}
					hit := false
					for r := 0; r < maxTries; r++ {
						gross += priceOf(op.OmenKey) + priceOf(op.AuxCurrencyKey) + priceOf(op.CurrencyKey)
						totalQty[op.OmenKey]++
						totalQty[op.AuxCurrencyKey]++
						totalQty[op.CurrencyKey]++
						if rng.Float64() < p {
							hit = true
							break
						}
						if op.UseLightReset && r+1 < maxTries {
							// Safely annul ONLY the desecrated mod using Omen of Light + Orb of Annulment
							resetKey := op.ResetOmenKey
							if resetKey == "" {
								resetKey = "omen_light"
							}
							gross += priceOf(resetKey) + priceOf("annul")
							totalQty[resetKey]++
							totalQty["annul"]++
						} else {
							break
						}
					}
					if !hit {
						if op.ExitValueDiv > 0 && rng.Float64() < op.ExitProb {
							exitRev += op.ExitValueDiv
						}
						failed = true
					}

				case catalog.RuleCelestialAlloy:
					gross += priceOf(op.CurrencyKey)
					totalQty[op.CurrencyKey]++
					if !op.IsProtected {
						keep := clampProb(op.KeepFraction, 0.80)
						if rng.Float64() >= keep {
							failed = true
						}
					}

				case catalog.RuleWhittlingFinish:
					p := clampProb(op.SuccessProb, 0.75)
					// Try up to 2 whittles + 1 exalt
					for r := 0; r < 2; r++ {
						gross += priceOf(op.CurrencyKey) + priceOf(op.AuxCurrencyKey)
						totalQty[op.CurrencyKey]++
						totalQty[op.AuxCurrencyKey]++
						if rng.Float64() < p {
							break
						}
					}
					if op.OmenKey != "" {
						gross += priceOf(op.OmenKey) + priceOf("greater_exalt")
						totalQty[op.OmenKey]++
						totalQty["greater_exalt"]++
					}
				}
			}

			if !failed {
				completed = true
			}
		}

		net := gross - exitRev
		if net < 0.05 {
			net = 0.05
		}
		netCosts[t] = net
		sumGross += gross
		sumExit += exitRev
		sumNet += net
		sumBases += basesUsed
	}

	sort.Float64s(netCosts)
	fTrials := float64(trials)
	meanGross := sumGross / fTrials
	meanExit := sumExit / fTrials
	meanNet := sumNet / fTrials
	median := netCosts[trials/2]
	p90 := netCosts[int(float64(trials)*0.90)]
	avgBases := sumBases / fTrials

	marginFloor := sellFloorDiv - meanNet
	marginHigh := sellHighDiv - meanNet
	roiFloor := 0.0
	roiHigh := 0.0
	if meanNet > 0 {
		roiFloor = (marginFloor / meanNet) * 100.0
		roiHigh = (marginHigh / meanNet) * 100.0
	}

	breakdown := make([]CurrencyUsage, 0, len(totalQty))
	for k, qtySum := range totalQty {
		if k == "" || qtySum <= 0 {
			continue
		}
		avgQty := qtySum / fTrials
		if k == "__base__" {
			breakdown = append(breakdown, CurrencyUsage{
				Key:        "base",
				RuName:     "Входная база (" + v.BaseModeRu + ")",
				AvgQty:     round2(avgQty),
				UnitDiv:    round3(baseCostDiv),
				AvgCostDiv: round2(avgQty * baseCostDiv),
			})
			continue
		}
		unit := priceOf(k)
		name := k
		if d, ok := curDefs[k]; ok {
			name = d.RuName
		}
		breakdown = append(breakdown, CurrencyUsage{
			Key:        k,
			RuName:     name,
			AvgQty:     round2(avgQty),
			UnitDiv:    round3(unit),
			AvgCostDiv: round2(avgQty * unit),
		})
	}
	sort.Slice(breakdown, func(i, j int) bool {
		return breakdown[i].AvgCostDiv > breakdown[j].AvgCostDiv
	})

	successPct := 100.0
	if avgBases > 0 {
		successPct = 100.0 / avgBases
	}

	return VariantSimResult{
		VariantID:          v.ID,
		NameRu:             v.NameRu,
		SummaryRu:          v.SummaryRu,
		BaseModeRu:         v.BaseModeRu,
		BaseCostDiv:        round3(baseCostDiv),
		Trials:             trials,
		MeanGrossCostDiv:   round2(meanGross),
		MeanExitRevenueDiv: round2(meanExit),
		MeanNetCostDiv:     round2(meanNet),
		MedianCostDiv:      round2(median),
		P90CostDiv:         round2(p90),
		AvgBasesUsed:       round2(avgBases),
		SuccessPerBasePct:  round1(successPct),
		NetMarginFloorDiv:  round2(marginFloor),
		NetMarginHighDiv:   round2(marginHigh),
		ROIFloorPct:        round1(roiFloor),
		ROIHighPct:         round1(roiHigh),
		RecommendedBankDiv: round1(math.Max(p90*1.15, meanGross*1.5)),
		Breakdown:          breakdown,
		StepsRu:            v.StepsRu,
	}
}

func clampProb(p, fallback float64) float64 {
	if p <= 0 {
		return fallback
	}
	if p > 1 {
		return 1
	}
	return p
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
