package sim

import (
	"fmt"
	"math"

	"github.com/klawisha012/poe2-craft-profit/backend/internal/catalog"
	"github.com/klawisha012/poe2-craft-profit/backend/internal/market"
)

// FlowSubStep represents one atomic 1-currency step inside a rollback branch (e.g. Omen of Light -> Orb of Annulment).
type FlowSubStep struct {
	CurrencyKey  string  `json:"currencyKey"`
	CurrencyRu   string  `json:"currencyRu"`
	ActionRu     string  `json:"actionRu"`
	UnitPriceDiv float64 `json:"unitPriceDiv"`
	ImageURL     string  `json:"imageUrl,omitempty"`
}

// FlowStep is one atomic node in the visual crafting flowchart: strictly 1 currency (or base/finish) per step.
type FlowStep struct {
	StepNum        int           `json:"stepNum"`
	Kind           string        `json:"kind"` // "base" | "omen" | "orb" | "decision" | "finish"
	ActionRu       string        `json:"actionRu"`
	CurrencyKey    string        `json:"currencyKey,omitempty"`
	CurrencyRu     string        `json:"currencyRu"`
	QtyLabel         string        `json:"qtyLabel,omitempty"`
	UnitPriceDiv     float64       `json:"unitPriceDiv,omitempty"`
	StageCostDiv     float64       `json:"stageCostDiv,omitempty"`
	RemainingCostDiv float64       `json:"remainingCostDiv,omitempty"`
	EstMarketDiv     float64       `json:"estMarketDiv,omitempty"`
	SavingsDiv       float64       `json:"savingsDiv,omitempty"`
	BreakEvenBuyDiv  float64       `json:"breakEvenBuyDiv,omitempty"`
	MarketBasisRu    string        `json:"marketBasisRu,omitempty"`
	ImageURL         string        `json:"imageUrl,omitempty"`
	DetailRu       string        `json:"detailRu,omitempty"`
	ExpectedModsRu string        `json:"expectedModsRu,omitempty"`
	TradeURL       string        `json:"tradeUrl,omitempty"`
	TradeLabelRu   string        `json:"tradeLabelRu,omitempty"`
	TradeHintRu    string        `json:"tradeHintRu,omitempty"`
	ChancePct      float64       `json:"chancePct,omitempty"`
	OnSuccessRu    string        `json:"onSuccessRu,omitempty"`
	OnFailRu       string        `json:"onFailRu,omitempty"`
	FailKind       string        `json:"failKind,omitempty"` // "" | "loop" | "reset" | "exit" | "restart"
	ResetSteps     []FlowSubStep `json:"resetSteps,omitempty"`
	IsKey          bool          `json:"isKey,omitempty"`
}

type itemQueryMeta struct {
	itemType    string
	category    string
	ilvlMin     int
	socketsMin  int
	equipMetric string // "dps" | "pdps" | "es" | "ev"
	equipMin    float64
	sellStats   []map[string]any
	hasFracBase bool
}

func extractQueryMeta(bp catalog.CraftBlueprint) itemQueryMeta {
	m := itemQueryMeta{ilvlMin: 81}
	inspect := func(spec *catalog.TradeQuerySpec, isSell bool) {
		if spec == nil || len(spec.Query) == 0 {
			return
		}
		if t, ok := spec.Query["type"].(string); ok && t != "" && m.itemType == "" {
			m.itemType = t
		}
		if filters, ok := spec.Query["filters"].(map[string]any); ok {
			if tf, ok := filters["type_filters"].(map[string]any); ok {
				if inner, ok := tf["filters"].(map[string]any); ok {
					if cat, ok := inner["category"].(map[string]any); ok {
						if opt, ok := cat["option"].(string); ok && opt != "" && m.category == "" {
							m.category = opt
						}
					}
					if ilvl, ok := inner["ilvl"].(map[string]any); ok {
						if v := toFloat(ilvl["min"]); v > 0 {
							m.ilvlMin = int(v)
						}
					}
				}
			}
			if ef, ok := filters["equipment_filters"].(map[string]any); ok {
				if inner, ok := ef["filters"].(map[string]any); ok {
					if rs, ok := inner["rune_sockets"].(map[string]any); ok {
						if v := toFloat(rs["min"]); v > 0 {
							m.socketsMin = int(v)
						}
					}
					if isSell {
						for _, metric := range []string{"pdps", "dps", "es", "ev"} {
							if mm, ok := inner[metric].(map[string]any); ok {
								if v := toFloat(mm["min"]); v > 0 {
									m.equipMetric = metric
									m.equipMin = v
									break
								}
							}
						}
					}
				}
			}
		}
		if stats, ok := spec.Query["stats"].([]map[string]any); ok {
			if isSell {
				m.sellStats = stats
			} else {
				for _, grp := range stats {
					if flts, ok := grp["filters"].([]map[string]any); ok {
						for _, f := range flts {
							if id, ok := f["id"].(string); ok && len(id) > 10 && id[:10] == "fractured." {
								m.hasFracBase = true
							}
						}
					}
				}
			}
		}
	}
	inspect(bp.WhiteBaseQuery, false)
	inspect(bp.PrepBaseQuery, false)
	inspect(bp.SellQuery, true)
	return m
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case float64:
		return x
	default:
		return 0
	}
}

func buildStageQuerySpec(
	bp catalog.CraftBlueprint,
	meta itemQueryMeta,
	role string,
	currencyKey string,
	isFracturedSoFar bool,
) (*catalog.TradeQuerySpec, string) {
	// Helper to assemble base type/category/ilvl/sockets filters cleanly.
	makeQuery := func(rarity string, fractured bool, qualityMin int, socketsMin int, metricScale float64, extraStats []map[string]any) map[string]any {
		q := make(map[string]any)
		if meta.itemType != "" {
			q["type"] = meta.itemType
		}
		typeInner := make(map[string]any)
		if meta.itemType == "" && meta.category != "" {
			typeInner["category"] = map[string]any{"option": meta.category}
		}
		if rarity != "" {
			typeInner["rarity"] = map[string]any{"option": rarity}
		}
		if meta.ilvlMin > 0 && rarity != "rare" {
			typeInner["ilvl"] = map[string]any{"min": meta.ilvlMin}
		} else if meta.ilvlMin > 0 && (role == "fracture" || role == "magic_regal" || role == "base_prep" || role == "quality" || role == "sockets") {
			typeInner["ilvl"] = map[string]any{"min": meta.ilvlMin}
		}

		filters := map[string]any{}
		if len(typeInner) > 0 {
			filters["type_filters"] = map[string]any{"filters": typeInner}
		}

		equipInner := make(map[string]any)
		sock := meta.socketsMin
		if socketsMin > sock {
			sock = socketsMin
		}
		if sock > 0 {
			equipInner["rune_sockets"] = map[string]any{"min": sock}
		}
		if qualityMin > 0 {
			equipInner["quality"] = map[string]any{"min": qualityMin}
		}
		if metricScale > 0 && meta.equipMetric != "" && meta.equipMin > 0 {
			scaled := math.Round((meta.equipMin*metricScale)/10.0) * 10.0
			if scaled < 50 {
				scaled = math.Round(meta.equipMin * metricScale)
			}
			equipInner[meta.equipMetric] = map[string]any{"min": scaled}
		}
		if len(equipInner) > 0 {
			filters["equipment_filters"] = map[string]any{"filters": equipInner}
		}
		if fractured {
			filters["misc_filters"] = map[string]any{
				"filters": map[string]any{
					"fractured_item": map[string]any{"option": "true"},
				},
			}
		}
		if len(filters) > 0 {
			q["filters"] = filters
		}
		if len(extraStats) > 0 {
			q["stats"] = extraStats
		}
		return q
	}

	switch role {
	case "base_white":
		if bp.WhiteBaseQuery != nil {
			return bp.WhiteBaseQuery, "База на Trade2 ↗"
		}
		return &catalog.TradeQuerySpec{
			LabelRu:    "Белая база",
			FilterHint: "Мгновенный выкуп | Белая (обычная) база нужного уровня",
			Query:      makeQuery("normal", false, 0, 0, 0, nil),
		}, "База на Trade2 ↗"

	case "base_prep":
		if bp.PrepBaseQuery != nil {
			return bp.PrepBaseQuery, "Заготовка на Trade2 ↗"
		}
		if bp.WhiteBaseQuery != nil && meta.hasFracBase {
			return bp.WhiteBaseQuery, "База на Trade2 ↗"
		}
		return &catalog.TradeQuerySpec{
			LabelRu:    "Готовая заготовка",
			FilterHint: "Мгновенный выкуп | Редкая заготовка нужной базы и уровня",
			Query:      makeQuery("rare", meta.hasFracBase, 0, 0, 0.55, nil),
		}, "Заготовка на Trade2 ↗"

	case "magic_transmute", "magic_aug":
		return &catalog.TradeQuerySpec{
			LabelRu:    "Волшебная база (пропуск проклика)",
			FilterHint: "Мгновенный выкуп | Волшебная (синяя) база нужного уровня — проверка готовых синих баз",
			Query:      makeQuery("magic", false, 0, 0, 0, nil),
		}, "Синяя база ↗"

	case "magic_regal":
		if bp.PrepBaseQuery != nil {
			return bp.PrepBaseQuery, "Купить заготовку ↗"
		}
		return &catalog.TradeQuerySpec{
			LabelRu:    "Редкая заготовка (пропуск проклика)",
			FilterHint: "Мгновенный выкуп | Редкая база нужного уровня — проверка покупки без проклика белых",
			Query:      makeQuery("rare", false, 0, 0, 0.50, nil),
		}, "Купить заготовку ↗"

	case "quality", "sockets":
		if currencyKey == "reaver_catalyst" || currencyKey == "sibilant_catalyst" {
			return bp.SellQuery, "Готовый на Trade2 ↗"
		}
		sockMin := 0
		if role == "sockets" {
			sockMin = 2
		}
		return &catalog.TradeQuerySpec{
			LabelRu:    "База с 20% кач. / гнёздами",
			FilterHint: "Мгновенный выкуп | 20% качества и нужные гнёзда — пропуск подготовки базы",
			Query:      makeQuery("nonunique", isFracturedSoFar, 20, sockMin, 0, nil),
		}, "База 20% на Trade2 ↗"

	case "fracture":
		var fracStats []map[string]any
		if meta.hasFracBase && bp.WhiteBaseQuery != nil {
			if st, ok := bp.WhiteBaseQuery.Query["stats"].([]map[string]any); ok {
				fracStats = st
			}
		}
		return &catalog.TradeQuerySpec{
			LabelRu:    "Готовый раскол (пропуск Раскалывающей)",
			FilterHint: "Мгновенный выкуп | Редкий | Расколотый предмет (fractured) нужной базы и уровня",
			Query:      makeQuery("rare", true, 0, 0, 0, fracStats),
		}, "С расколом на Trade2 ↗"

	case "chaos":
		var stats []map[string]any
		if bp.ID == "solar_amulet_4" {
			stats = []map[string]any{
				{"type": "and", "filters": []map[string]any{
					{"id": "explicit.stat_9187492", "value": map[string]any{"min": 3}},
				}},
			}
		} else if bp.ID == "sceptre_minion_spirit" {
			stats = []map[string]any{
				{"type": "and", "filters": []map[string]any{
					{"id": "explicit.stat_2162097452", "value": map[string]any{"min": 4}},
					{"id": "explicit.stat_3984865854", "value": map[string]any{"min": 45}},
				}},
			}
		}
		return &catalog.TradeQuerySpec{
			LabelRu:    "После хаосов (2 целевых мода)",
			FilterHint: "Мгновенный выкуп | Редкий полуфабрикат после этапа хаосов — сравнить цену покупки готового",
			Query:      makeQuery("rare", isFracturedSoFar, 0, 0, 0.70, stats),
		}, "После хаосов ↗"

	case "forgemark":
		return &catalog.TradeQuerySpec{
			LabelRu:    "После кузнечной метки",
			FilterHint: "Мгновенный выкуп | Редкий с расколом/меткой на этом этапе",
			Query:      makeQuery("rare", true, 0, 0, 0.75, nil),
		}, "С меткой на Trade2 ↗"

	case "essence":
		var stats []map[string]any
		scale := 0.75
		switch currencyKey {
		case "essence_horror":
			scale = 0
			stats = []map[string]any{
				{"type": "and", "filters": []map[string]any{
					{"id": "explicit.stat_2081918629", "value": map[string]any{"min": 50}},
				}},
			}
		case "perf_ess_haste":
			stats = []map[string]any{
				{"type": "and", "filters": []map[string]any{
					{"id": "explicit.stat_681332047", "value": map[string]any{"min": 20}},
				}},
			}
		case "perf_ess_abrasion":
			if bp.ID == "obliterator_bow" {
				stats = []map[string]any{
					{"type": "and", "filters": []map[string]any{
						{"id": "explicit.stat_1202301673", "value": map[string]any{"min": 4}},
					}},
				}
			}
		}
		return &catalog.TradeQuerySpec{
			LabelRu:    "Уже с Сущностью (пропуск шагов)",
			FilterHint: "Мгновенный выкуп | Предмет уже с эффектом Сущности — проверьте, не дешевле ли купить готовым",
			Query:      makeQuery("rare", isFracturedSoFar, 0, 0, scale, stats),
		}, "С сущностью ↗"

	case "alloy":
		return bp.SellQuery, "Уже с +6 на Trade2 ↗"

	case "desecrate":
		if meta.equipMetric != "" && meta.equipMin > 0 {
			return &catalog.TradeQuerySpec{
				LabelRu:    "После Бездны (полуфабрикат / выход)",
				FilterHint: "Мгновенный выкуп | Полуфабрикат после очернения (~85% цели) — проверка цены выхода или покупки",
				Query:      makeQuery("rare", false, 0, 0, 0.85, nil),
			}, "После Бездны ↗"
		}
		return bp.SellQuery, "После Бездны ↗"

	case "whittle", "exalt_finish", "finish":
		return bp.SellQuery, "Готовый на Trade2 ↗"
	}
	return nil, ""
}

func buildCraftFlow(
	league string,
	bp catalog.CraftBlueprint,
	v catalog.StrategyVariant,
	floor market.TradeFloorSnapshot,
	baseCostDiv float64,
	meanNetCostDiv float64,
	prices map[string]float64,
	images map[string]string,
	curDefs map[string]catalog.CurrencyDef,
) []FlowStep {
	sellFloorDiv := floor.SellFloorDiv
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
	nameOf := func(k string) string {
		if d, ok := curDefs[k]; ok && d.RuName != "" {
			return d.RuName
		}
		return k
	}
	noteOf := func(k string) string {
		if d, ok := curDefs[k]; ok {
			return d.NoteRu
		}
		return ""
	}
	imgOf := func(k string) string {
		if images == nil {
			return ""
		}
		return images[k]
	}

	meta := extractQueryMeta(bp)
	fracturedSoFar := meta.hasFracBase
	cumCost := 0.0

	// Remember the highest exit sale value reported in the variant for realistic intermediate valuation.
	bestExitDiv := 0.0
	for _, op := range v.Ops {
		if op.ExitValueDiv > bestExitDiv {
			bestExitDiv = op.ExitValueDiv
		}
	}

	type stepMeta struct {
		role     string
		rawCum   float64
		exitHint float64
	}
	steps := make([]FlowStep, 0, len(v.Ops)*2+2)
	metas := make([]stepMeta, 0, len(v.Ops)*2+2)
	add := func(st FlowStep, opKind catalog.SimRuleKind, role string, addCost float64) {
		cumCost += addCost
		st.StepNum = len(steps) + 1
		if st.Kind != "finish" {
			st.StageCostDiv = round2(cumCost)
		} else {
			st.StageCostDiv = round2(sellFloorDiv)
		}
		if st.ExpectedModsRu == "" {
			st.ExpectedModsRu = catalog.StageExpectedMods(bp.ID, opKind, role, bp.TargetSpecRu)
		}
		if role != "omen" {
			spec, label := buildStageQuerySpec(bp, meta, role, st.CurrencyKey, fracturedSoFar)
			if spec != nil {
				st.TradeURL = market.BuildTrade2URL(league, spec)
				st.TradeLabelRu = label
				st.TradeHintRu = spec.FilterHint
			}
		}
		steps = append(steps, st)
		metas = append(metas, stepMeta{role: role, rawCum: cumCost, exitHint: bestExitDiv})
	}

	for _, op := range v.Ops {
		switch op.Kind {
		case catalog.RuleBuyPreparedBase:
			role := "base_prep"
			if v.BaseQueryKey == "white" {
				role = "base_white"
			}
			add(FlowStep{
				Kind:         "base",
				ActionRu:     "Купить базу",
				CurrencyRu:   v.BaseModeRu,
				QtyLabel:     "1×",
				UnitPriceDiv: round3(baseCostDiv),
				DetailRu:     op.LabelRu,
			}, op.Kind, role, baseCostDiv)

		case catalog.RuleRollMagicBase:
			p := clampProb(op.SuccessProb, 0.15)
			expTries := math.Min(1.0/p, float64(maxInt(op.MaxRetries, 15)))
			add(FlowStep{
				Kind:         "base",
				ActionRu:     "Купить белую базу",
				CurrencyRu:   v.BaseModeRu,
				QtyLabel:     "1×",
				UnitPriceDiv: round3(baseCostDiv),
				DetailRu:     "Обычная (белая) база нужного уровня предмета",
			}, op.Kind, "base_white", baseCostDiv)
			if op.CurrencyKey != "" {
				add(FlowStep{
					Kind:         "orb",
					ActionRu:     "Применить на белую базу",
					CurrencyKey:  op.CurrencyKey,
					CurrencyRu:   nameOf(op.CurrencyKey),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf(op.CurrencyKey)),
					ImageURL:     imgOf(op.CurrencyKey),
					DetailRu:     "Переводим базу в волшебную с высоким минимальным уровнем свойства",
				}, op.Kind, "magic_transmute", priceOf(op.CurrencyKey))
			}
			if op.AuxCurrencyKey != "" {
				rollExtra := (expTries - 1) * (baseCostDiv + priceOf(op.CurrencyKey) + priceOf(op.AuxCurrencyKey))
				add(FlowStep{
					Kind:         "decision",
					ActionRu:     "Докинуть 2-е свойство",
					CurrencyKey:  op.AuxCurrencyKey,
					CurrencyRu:   nameOf(op.AuxCurrencyKey),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf(op.AuxCurrencyKey)),
					ImageURL:     imgOf(op.AuxCurrencyKey),
					DetailRu:     "Проверяем поимку нужного стартового Т1/Т2 свойства",
					ChancePct:    round1(p * 100),
					OnSuccessRu:  "Нужный Т1/Т2 мод пойман",
					OnFailRu:     "Промах → взять новую белую базу",
					FailKind:     "restart",
				}, op.Kind, "magic_aug", priceOf(op.AuxCurrencyKey)+rollExtra)
			}
			if op.OmenKey != "" {
				add(FlowStep{
					Kind:         "orb",
					ActionRu:     "Сделать редкой",
					CurrencyKey:  op.OmenKey,
					CurrencyRu:   nameOf(op.OmenKey),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf(op.OmenKey)),
					ImageURL:     imgOf(op.OmenKey),
					DetailRu:     "Повышаем удачную волшебную заготовку до редкой",
				}, op.Kind, "magic_regal", priceOf(op.OmenKey))
			}

		case catalog.RuleQualityAndCatalyst:
			q := op.Qty
			if q <= 0 {
				q = 1
			}
			if op.CurrencyKey != "" {
				detail := noteOf(op.CurrencyKey)
				if detail == "" {
					detail = op.LabelRu
				}
				add(FlowStep{
					Kind:         "orb",
					ActionRu:     "Поднять качество",
					CurrencyKey:  op.CurrencyKey,
					CurrencyRu:   nameOf(op.CurrencyKey),
					QtyLabel:     fmt.Sprintf("%d×", int(math.Round(q))),
					UnitPriceDiv: round3(priceOf(op.CurrencyKey)),
					ImageURL:     imgOf(op.CurrencyKey),
					DetailRu:     detail,
				}, op.Kind, "quality", priceOf(op.CurrencyKey)*q)
			}
			if op.AuxCurrencyKey != "" {
				add(FlowStep{
					Kind:         "orb",
					ActionRu:     "Добавить гнёзда",
					CurrencyKey:  op.AuxCurrencyKey,
					CurrencyRu:   nameOf(op.AuxCurrencyKey),
					QtyLabel:     "2×",
					UnitPriceDiv: round3(priceOf(op.AuxCurrencyKey)),
					ImageURL:     imgOf(op.AuxCurrencyKey),
					DetailRu:     "Пробиваем 2 гнезда под руны",
				}, op.Kind, "sockets", priceOf(op.AuxCurrencyKey)*2)
			}

		case catalog.RuleFracture:
			p := clampProb(op.SuccessProb, 0.25)
			failKind := "restart"
			failText := "Промах → новая база"
			if op.ExitValueDiv > 0 {
				failKind = "exit"
				failText = fmt.Sprintf("Промах → продать базу (~%.1f Бож.) и повторить", op.ExitValueDiv)
			}
			fracturedSoFar = true
			// Expected cumulative cost to reach a successful fracture (1/p attempts of everything so far + orb).
			prevCum := cumCost
			stepAdd := (prevCum+priceOf(op.CurrencyKey))/p - prevCum
			if op.ExitValueDiv > 0 && op.ExitProb > 0 {
				stepAdd -= ((1.0 / p) - 1.0) * op.ExitValueDiv * op.ExitProb
				if stepAdd < priceOf(op.CurrencyKey) {
					stepAdd = priceOf(op.CurrencyKey)
				}
			}
			add(FlowStep{
				Kind:         "decision",
				ActionRu:     "Зафиксировать мод расколом",
				CurrencyKey:  op.CurrencyKey,
				CurrencyRu:   nameOf(op.CurrencyKey),
				QtyLabel:     "1×",
				UnitPriceDiv: round3(priceOf(op.CurrencyKey)),
				ImageURL:     imgOf(op.CurrencyKey),
				DetailRu:     op.LabelRu,
				ChancePct:    round1(p * 100),
				OnSuccessRu:  "Целевой мод расколот",
				OnFailRu:     failText,
				FailKind:     failKind,
				IsKey:        true,
			}, op.Kind, "fracture", stepAdd)

		case catalog.RuleChaosRollMod:
			p := clampProb(op.SuccessProb, 0.05)
			avgTries := int(math.Max(1, math.Round(1.0/p)))
			add(FlowStep{
				Kind:         "decision",
				ActionRu:     "Крутить до целевого свойства",
				CurrencyKey:  op.CurrencyKey,
				CurrencyRu:   nameOf(op.CurrencyKey),
				QtyLabel:     fmt.Sprintf("~%d×", avgTries),
				UnitPriceDiv: round3(priceOf(op.CurrencyKey)),
				ImageURL:     imgOf(op.CurrencyKey),
				DetailRu:     op.LabelRu,
				ChancePct:    round1(p * 100),
				OnSuccessRu:  "Нужное свойство поймано",
				OnFailRu:     "Повторять клик до попадания",
				FailKind:     "loop",
			}, op.Kind, "chaos", priceOf(op.CurrencyKey)*float64(avgTries))

		case catalog.RuleForgemark:
			p := clampProb(op.SuccessProb, 0.65)
			fracturedSoFar = true
			st := FlowStep{
				Kind:         "orb",
				ActionRu:     "Применить на Станке Варрика",
				CurrencyKey:  op.CurrencyKey,
				CurrencyRu:   nameOf(op.CurrencyKey),
				QtyLabel:     "1×",
				UnitPriceDiv: round3(priceOf(op.CurrencyKey)),
				ImageURL:     imgOf(op.CurrencyKey),
				DetailRu:     op.LabelRu,
			}
			expTries := 1.0
			if p < 0.99 {
				st.Kind = "decision"
				st.ChancePct = round1(p * 100)
				st.OnSuccessRu = "Удачный ролл / фиксация"
				if op.MaxRetries > 1 {
					expTries = math.Min(1.0/p, float64(op.MaxRetries))
					st.OnFailRu = "Повторить кузнечную метку"
					st.FailKind = "loop"
				} else {
					st.OnFailRu = "Промах → сменить базу"
					st.FailKind = "restart"
				}
			}
			add(st, op.Kind, "forgemark", priceOf(op.CurrencyKey)*expTries)

		case catalog.RuleCrystalEssence:
			if op.OmenKey != "" {
				add(FlowStep{
					Kind:         "omen",
					ActionRu:     "Активировать в инвентаре",
					CurrencyKey:  op.OmenKey,
					CurrencyRu:   nameOf(op.OmenKey),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf(op.OmenKey)),
					ImageURL:     imgOf(op.OmenKey),
					DetailRu:     noteOf(op.OmenKey),
				}, op.Kind, "omen", priceOf(op.OmenKey))
			}
			p := clampProb(op.SuccessProb, 1.0)
			st := FlowStep{
				Kind:         "orb",
				ActionRu:     "Применить сущность на предмет",
				CurrencyKey:  op.CurrencyKey,
				CurrencyRu:   nameOf(op.CurrencyKey),
				QtyLabel:     "1×",
				UnitPriceDiv: round3(priceOf(op.CurrencyKey)),
				ImageURL:     imgOf(op.CurrencyKey),
				DetailRu:     op.LabelRu,
				IsKey:        true,
			}
			if p < 0.99 {
				st.Kind = "decision"
				st.ChancePct = round1(p * 100)
				st.OnSuccessRu = "Нужные моды сохранены"
				if op.ExitValueDiv > 0 {
					st.OnFailRu = fmt.Sprintf("Снесло нужный мод → продать (~%.1f Бож.)", op.ExitValueDiv)
					st.FailKind = "exit"
				} else {
					st.OnFailRu = "Снесло нужный мод → новая база"
					st.FailKind = "restart"
				}
			}
			add(st, op.Kind, "essence", priceOf(op.CurrencyKey))

		case catalog.RuleAbyssDesecrate:
			if op.OmenKey != "" {
				add(FlowStep{
					Kind:         "omen",
					ActionRu:     "Активировать в инвентаре",
					CurrencyKey:  op.OmenKey,
					CurrencyRu:   nameOf(op.OmenKey),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf(op.OmenKey)),
					ImageURL:     imgOf(op.OmenKey),
					DetailRu:     noteOf(op.OmenKey),
				}, op.Kind, "omen", priceOf(op.OmenKey))
			}
			if op.AuxCurrencyKey != "" {
				add(FlowStep{
					Kind:         "omen",
					ActionRu:     "Активировать в инвентаре",
					CurrencyKey:  op.AuxCurrencyKey,
					CurrencyRu:   nameOf(op.AuxCurrencyKey),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf(op.AuxCurrencyKey)),
					ImageURL:     imgOf(op.AuxCurrencyKey),
					DetailRu:     noteOf(op.AuxCurrencyKey),
				}, op.Kind, "omen", priceOf(op.AuxCurrencyKey))
			}
			p := clampProb(op.SuccessProb, 0.55)
			st := FlowStep{
				Kind:         "decision",
				ActionRu:     "Очернить и вскрыть в Колодце Душ",
				CurrencyKey:  op.CurrencyKey,
				CurrencyRu:   nameOf(op.CurrencyKey),
				QtyLabel:     "1×",
				UnitPriceDiv: round3(priceOf(op.CurrencyKey)),
				ImageURL:     imgOf(op.CurrencyKey),
				DetailRu:     op.LabelRu,
				ChancePct:    round1(p * 100),
				OnSuccessRu:  "Нужное очернённое свойство поймано",
				IsKey:        true,
			}
			stepCost := priceOf(op.CurrencyKey)
			if op.UseLightReset {
				resetKey := op.ResetOmenKey
				if resetKey == "" {
					resetKey = "omen_light"
				}
				expFails := (1.0 / p) - 1.0
				stepCost += expFails * (priceOf(resetKey) + priceOf("annul") + priceOf(op.OmenKey) + priceOf(op.AuxCurrencyKey) + priceOf(op.CurrencyKey))
				st.FailKind = "reset"
				st.OnFailRu = "Промах → снять очернение и повторить кость"
				st.ResetSteps = []FlowSubStep{
					{
						CurrencyKey:  resetKey,
						CurrencyRu:   nameOf(resetKey),
						ActionRu:     "Активировать в инвентаре",
						UnitPriceDiv: round3(priceOf(resetKey)),
						ImageURL:     imgOf(resetKey),
					},
					{
						CurrencyKey:  "annul",
						CurrencyRu:   nameOf("annul"),
						ActionRu:     "Удалить очернённый мод и вернуться к кости ↺",
						UnitPriceDiv: round3(priceOf("annul")),
						ImageURL:     imgOf("annul"),
					},
				}
			} else if op.ExitValueDiv > 0 {
				st.FailKind = "exit"
				st.OnFailRu = fmt.Sprintf("Промах → не откатывать, продать полуфабрикат (~%.0f Бож.)", op.ExitValueDiv)
			} else {
				st.FailKind = "restart"
				st.OnFailRu = "Промах → сменить базу"
			}
			add(st, op.Kind, "desecrate", stepCost)

		case catalog.RuleCelestialAlloy:
			st := FlowStep{
				Kind:         "orb",
				ActionRu:     "Применить сплав на предмет",
				CurrencyKey:  op.CurrencyKey,
				CurrencyRu:   nameOf(op.CurrencyKey),
				QtyLabel:     "1×",
				UnitPriceDiv: round3(priceOf(op.CurrencyKey)),
				ImageURL:     imgOf(op.CurrencyKey),
				DetailRu:     noteOf(op.CurrencyKey),
				IsKey:        true,
			}
			stepCost := priceOf(op.CurrencyKey)
			if op.IsProtected {
				st.ChancePct = 100
				st.OnSuccessRu = "+5 защищён расколом → 100% +6"
			} else {
				keep := clampProb(op.KeepFraction, 0.80)
				prevCum := cumCost
				stepCost = (prevCum+priceOf(op.CurrencyKey))/keep - prevCum
				st.Kind = "decision"
				st.ChancePct = round1(keep * 100)
				st.OnSuccessRu = "+5 сохранился → получен +6"
				st.OnFailRu = fmt.Sprintf("Промах (%.0f%%, снесло +5) → новая база", (1-keep)*100)
				st.FailKind = "restart"
			}
			add(st, op.Kind, "alloy", stepCost)

		case catalog.RuleWhittlingFinish:
			p := clampProb(op.SuccessProb, 0.75)
			if op.CurrencyKey != "" {
				add(FlowStep{
					Kind:         "omen",
					ActionRu:     "Активировать в инвентаре",
					CurrencyKey:  op.CurrencyKey,
					CurrencyRu:   nameOf(op.CurrencyKey),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf(op.CurrencyKey)),
					ImageURL:     imgOf(op.CurrencyKey),
					DetailRu:     noteOf(op.CurrencyKey),
				}, op.Kind, "omen", priceOf(op.CurrencyKey))
			}
			if op.AuxCurrencyKey != "" {
				add(FlowStep{
					Kind:         "decision",
					ActionRu:     "Срезать слабейший мод",
					CurrencyKey:  op.AuxCurrencyKey,
					CurrencyRu:   nameOf(op.AuxCurrencyKey),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf(op.AuxCurrencyKey)),
					ImageURL:     imgOf(op.AuxCurrencyKey),
					DetailRu:     op.LabelRu,
					ChancePct:    round1(p * 100),
					OnSuccessRu:  "Нужный финальный мод пойман",
					OnFailRu:     "Повторить Срезание + Сферу хаоса",
					FailKind:     "loop",
				}, op.Kind, "whittle", priceOf(op.AuxCurrencyKey))
			}
			if op.OmenKey != "" {
				add(FlowStep{
					Kind:         "omen",
					ActionRu:     "Активировать в инвентаре",
					CurrencyKey:  op.OmenKey,
					CurrencyRu:   nameOf(op.OmenKey),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf(op.OmenKey)),
					ImageURL:     imgOf(op.OmenKey),
					DetailRu:     "Направляем добавление финального свойства в нужную сторону",
				}, op.Kind, "omen", priceOf(op.OmenKey))
				add(FlowStep{
					Kind:         "orb",
					ActionRu:     "Добить финальный слот",
					CurrencyKey:  "greater_exalt",
					CurrencyRu:   nameOf("greater_exalt"),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf("greater_exalt")),
					ImageURL:     imgOf("greater_exalt"),
					DetailRu:     "Закрываем последний свободный слот",
				}, op.Kind, "exalt_finish", priceOf("greater_exalt"))
			}
		}
	}

	add(FlowStep{
		Kind:         "finish",
		ActionRu:     "Готовый предмет",
		CurrencyRu:   fmt.Sprintf("Продажа по МВ от %.1f Бож.", sellFloorDiv),
		UnitPriceDiv: round2(sellFloorDiv),
		DetailRu:     bp.TargetSpecRu,
	}, "", "finish", 0)

	// Normalize cumulative stage costs against the actual Monte Carlo MeanNetCostDiv so
	// StageCostDiv + RemainingCostDiv reconciles cleanly, then compute intermediate market estimates & savings.
	rawTotal := cumCost
	scale := 1.0
	if rawTotal > 0 && meanNetCostDiv > 0 {
		scale = meanNetCostDiv / rawTotal
	}
	for i := range steps {
		role := metas[i].role
		if steps[i].Kind == "finish" {
			steps[i].StageCostDiv = round2(meanNetCostDiv)
			steps[i].RemainingCostDiv = 0
			steps[i].EstMarketDiv = round2(sellFloorDiv)
			steps[i].SavingsDiv = 0
			steps[i].BreakEvenBuyDiv = 0
			continue
		}
		stageCost := metas[i].rawCum * scale
		if i == 0 {
			stageCost = baseCostDiv
		}
		if stageCost > meanNetCostDiv && meanNetCostDiv > 0 {
			stageCost = meanNetCostDiv
		}
		rem := meanNetCostDiv - stageCost
		if rem < 0 {
			rem = 0
		}
		steps[i].StageCostDiv = round2(stageCost)
		steps[i].RemainingCostDiv = round2(rem)

		if role == "omen" {
			continue
		}
		est, basis := estimateStageMarketDiv(role, floor, baseCostDiv, stageCost, sellFloorDiv, bestExitDiv, i == 0)
		steps[i].EstMarketDiv = round2(est)
		steps[i].BreakEvenBuyDiv = round2(stageCost)
		steps[i].MarketBasisRu = basis
		if i > 0 && est > 0 {
			steps[i].SavingsDiv = round2(stageCost - est)
		}
	}

	return steps
}

// estimateStageMarketDiv estimates the realistic Trade2 Instant Buyout floor for an intermediate base at a given craft stage.
func estimateStageMarketDiv(
	role string,
	floor market.TradeFloorSnapshot,
	baseCostDiv float64,
	stageCostDiv float64,
	sellFloorDiv float64,
	exitHintDiv float64,
	isFirst bool,
) (float64, string) {
	if isFirst {
		if role == "base_white" {
			return baseCostDiv, "Текущая цена белой базы"
		}
		return baseCostDiv, "Текущая цена заготовки"
	}
	clampSell := func(v float64) float64 {
		if sellFloorDiv > 0 && v > sellFloorDiv*0.95 {
			return sellFloorDiv * 0.92
		}
		if v < baseCostDiv {
			return baseCostDiv
		}
		return v
	}

	switch role {
	case "magic_transmute", "magic_aug":
		// Magic starter base with 1 target T1/T2 mod typically trades around 35-65% of rare prep base or 75% of rolling EV.
		est := stageCostDiv * 0.85
		if floor.PrepBaseDiv > baseCostDiv*2 {
			est = math.Min(est, floor.PrepBaseDiv*0.65)
		}
		return clampSell(est), "Оценка синей базы с 1× Т1 модом"

	case "magic_regal":
		if floor.PrepBaseDiv > 0 && floor.PrepBaseDiv > baseCostDiv {
			return clampSell(floor.PrepBaseDiv), "Цена готовой редкой заготовки (МВ)"
		}
		return clampSell(stageCostDiv * 0.82), "Оценка редкой заготовки с Т1 модом"

	case "quality", "sockets":
		return clampSell(stageCostDiv * 0.95), "База с 20% качества / гнёздами"

	case "fracture":
		// Already-fractured bases on Trade2 often trade at ~70–80% of self-fracturing EV due to natural drops & off-meta hits.
		est := stageCostDiv * 0.76
		if floor.PrepBaseDiv > 0 && est < floor.PrepBaseDiv*1.25 {
			est = math.Min(stageCostDiv*0.85, floor.PrepBaseDiv*1.6)
		}
		return clampSell(est), "Оценка готового раскола на Trade2"

	case "chaos":
		// 2-mod intermediate base (fractured + 2nd T1/T2): high variance step, market listings trade ~78% of average Chaos EV.
		est := stageCostDiv * 0.78
		if exitHintDiv > 0 && exitHintDiv < sellFloorDiv*0.7 {
			est = math.Min(est, exitHintDiv*0.85)
		}
		return clampSell(est), "Оценка 2-модного полуфабриката"

	case "forgemark":
		return clampSell(stageCostDiv * 0.85), "Оценка базы с кузнечной меткой"

	case "essence":
		est := stageCostDiv * 0.82
		if exitHintDiv > 0 && exitHintDiv < sellFloorDiv*0.65 {
			est = math.Min(est, exitHintDiv*0.75)
		}
		return clampSell(est), "Оценка базы уже с Сущностью"

	case "alloy":
		// +6 wand after Celestial Alloy trades right near the sell floor (before Desecration).
		if exitHintDiv > 0 {
			return clampSell(exitHintDiv), "Рыночное дно базового +6 жезла"
		}
		return clampSell(sellFloorDiv * 0.85), "Оценка базы уже с +6"

	case "desecrate":
		// Pre-finish desecrated item trades near intermediate exit value or ~82% of sell floor.
		if exitHintDiv > 0 && exitHintDiv < sellFloorDiv*0.9 {
			return clampSell(math.Max(exitHintDiv, stageCostDiv*0.80)), "По рынку полуфабрикатов после Бездны"
		}
		return clampSell(math.Min(stageCostDiv*0.88, sellFloorDiv*0.84)), "Оценка полуфабриката после Бездны"

	case "whittle", "exalt_finish":
		return clampSell(sellFloorDiv * 0.94), "Почти готовый предмет (до финиша)"
	}
	return clampSell(stageCostDiv * 0.85), "Расчётная оценка этапа"
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
