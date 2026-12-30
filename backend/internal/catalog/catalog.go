package catalog

// CurrencyDef describes a PoE 2 crafting currency with its exact Russian localization.
type CurrencyDef struct {
	Key          string  `json:"key"`
	NinjaName    string  `json:"ninjaName"`
	RuName       string  `json:"ruName"`
	CategoryRu   string  `json:"categoryRu"`
	NinjaCat     string  `json:"ninjaCat"`
	MinModLevel  int     `json:"minModLevel,omitempty"`
	TierLabel    string  `json:"tierLabel,omitempty"`
	FallbackDiv  float64 `json:"fallbackDiv"`
	NoteRu       string  `json:"noteRu,omitempty"`
}

// TradeQuerySpec holds an exact PoE 2 trade2 search spec (always executed with securable + collapse=true).
type TradeQuerySpec struct {
	LabelRu    string         `json:"labelRu"`
	FilterHint string         `json:"filterHint"`
	Query      map[string]any `json:"query"`
}

// StrategyStepDesc is a human-readable Russian orb-by-orb instruction step.
type StrategyStepDesc struct {
	TitleRu  string   `json:"titleRu"`
	DetailRu string   `json:"detailRu"`
	OrbsRu   []string `json:"orbsRu"`
	KeyStep  bool     `json:"keyStep,omitempty"`
}

// SimRuleKind identifies an executable PoE 2 crafting operation inside the Monte Carlo engine.
type SimRuleKind string

const (
	RuleRollMagicBase      SimRuleKind = "roll_magic_base"      // Transmute (T2/T3) + conditional Aug (T2/T3) + Regal
	RuleBuyPreparedBase    SimRuleKind = "buy_prepared_base"    // Buy ready base (fractured/rare/normal) directly
	RuleFracture           SimRuleKind = "fracture"             // 1/4 Fracturing Orb attempt
	RuleChaosRollMod       SimRuleKind = "chaos_roll_mod"       // Chaos/Greater Chaos spam until target hit
	RuleForgemark          SimRuleKind = "forgemark"            // Varric Reforging Bench Forgemark (locks fractured)
	RuleCrystalEssence     SimRuleKind = "crystal_essence"      // Omen of Crystallisation + Perfect/Corrupted Essence
	RuleAbyssDesecrate     SimRuleKind = "abyss_desecrate"      // Necromancy + Abyssal Echoes + Ancient Bone (+ optional Omen of Light loop)
	RuleCelestialAlloy     SimRuleKind = "celestial_alloy"      // Random 1/N non-fractured removal -> +1 All Spell
	RuleWhittlingFinish    SimRuleKind = "whittling_finish"     // Omen of Whittling + Chaos + Exaltation finish
	RuleQualityAndCatalyst SimRuleKind = "quality_and_catalyst" // Whetstone/Scrap/Etcher/Catalysts/Sockets
)

// SimOp is one deterministic/stochastic operation executed per trial in Go.
type SimOp struct {
	Kind           SimRuleKind `json:"kind"`
	LabelRu        string      `json:"labelRu"`
	CurrencyKey    string      `json:"currencyKey,omitempty"`
	AuxCurrencyKey string      `json:"auxCurrencyKey,omitempty"`
	OmenKey        string      `json:"omenKey,omitempty"`
	ResetOmenKey   string      `json:"resetOmenKey,omitempty"`
	Qty            float64     `json:"qty,omitempty"`
	SuccessProb    float64     `json:"successProb,omitempty"`    // Probability per attempt
	MaxRetries     int         `json:"maxRetries,omitempty"`     // Max retries on same base before restart/exit
	UseLightReset  bool        `json:"useLightReset,omitempty"`  // If true, annul desecrated mod with Omen of Light instead of exiting
	ExitValueDiv   float64     `json:"exitValueDiv,omitempty"`   // Intermediate sale recovery (Exit Liquidity)
	ExitProb       float64     `json:"exitProb,omitempty"`       // Chance an aborted/partial craft still sells as mid-tier
	IsProtected    bool        `json:"isProtected,omitempty"`    // e.g., +5 already fractured before Celestial Alloy
	KeepFraction   float64     `json:"keepFraction,omitempty"`   // e.g., 4/5 safe when 1 of 5 non-fractured mods is target
}

// StrategyVariant is one complete crafting strategy that the engine simulates & compares automatically.
type StrategyVariant struct {
	ID            string             `json:"id"`
	NameRu        string             `json:"nameRu"`
	SummaryRu     string             `json:"summaryRu"`
	BaseModeRu    string             `json:"baseModeRu"` // e.g. "Белая база (Обычная)" vs "Редкая заготовка"
	BaseCostDiv   float64            `json:"baseCostDiv"`
	Ops           []SimOp            `json:"ops"`
	StepsRu       []StrategyStepDesc `json:"stepsRu"`
	BaseQueryKey  string             `json:"baseQueryKey"` // "white" or "prepared"
}

// CraftBlueprint defines a market craft niche with live Instant Buyout queries & competing strategies.
type CraftBlueprint struct {
	ID                  string            `json:"id"`
	SlotRu              string            `json:"slotRu"`
	NameRu              string            `json:"nameRu"`
	BasesRu             string            `json:"basesRu"`
	MetaArchetypesRu    string            `json:"metaArchetypesRu"`
	MetaDemandPct       float64           `json:"metaDemandPct"`
	TargetSpecRu        string            `json:"targetSpecRu"`
	ExitRuleRu          string            `json:"exitRuleRu"`
	BreakEvenHintRu     string            `json:"breakEvenHintRu,omitempty"`
	DefaultWhiteBaseDiv float64           `json:"defaultWhiteBaseDiv"`
	DefaultPrepBaseDiv  float64           `json:"defaultPrepBaseDiv"`
	WhiteBaseLabelRu    string            `json:"whiteBaseLabelRu"`
	PrepBaseLabelRu     string            `json:"prepBaseLabelRu"`
	DefaultSellFloorDiv float64           `json:"defaultSellFloorDiv"`
	DefaultSellHighDiv  float64           `json:"defaultSellHighDiv"`
	DefaultListingsIB   int               `json:"defaultListingsIB"`
	WhiteBaseQuery      *TradeQuerySpec   `json:"whiteBaseQuery,omitempty"`
	PrepBaseQuery       *TradeQuerySpec   `json:"prepBaseQuery,omitempty"`
	SellQuery           *TradeQuerySpec   `json:"sellQuery,omitempty"`
	Variants            []StrategyVariant `json:"variants"`
}

// ExchangeCategory describes one live poe.ninja PoE 2 exchange category.
type ExchangeCategory struct {
	NinjaCat   string
	CategoryRu string
}

// AllExchangeCategories lists every active PoE 2 exchange category on poe.ninja so the full currency/material market is tracked.
var AllExchangeCategories = []ExchangeCategory{
	{NinjaCat: "Currency", CategoryRu: "Основные сферы"},
	{NinjaCat: "Ritual", CategoryRu: "Предзнаменования"},
	{NinjaCat: "Essences", CategoryRu: "Сущности"},
	{NinjaCat: "Abyss", CategoryRu: "Кости Бездны"},
	{NinjaCat: "Forgemarks", CategoryRu: "Кузнечные метки"},
	{NinjaCat: "Verisium", CategoryRu: "Сплавы Веризиума"},
	{NinjaCat: "Breach", CategoryRu: "Катализаторы Разлома"},
	{NinjaCat: "Runes", CategoryRu: "Руны и вставки"},
	{NinjaCat: "SoulCores", CategoryRu: "Ядра душ"},
	{NinjaCat: "Delirium", CategoryRu: "Дистилляты Делириума"},
	{NinjaCat: "Fragments", CategoryRu: "Фрагменты и ключи"},
	{NinjaCat: "Expedition", CategoryRu: "Экспедиция"},
	{NinjaCat: "Idols", CategoryRu: "Идолы"},
	{NinjaCat: "UncutGems", CategoryRu: "Неогранённые камни"},
	{NinjaCat: "LineageSupportGems", CategoryRu: "Камни поддержки наследия"},
}

// Currencies holds the complete localized PoE 2 crafting currency catalog (100% official Russian names).
// FallbackDiv values come from our verified 30.12.2026 05:30 MSK snapshot (1 Div = 14.0-14.45 Chaos = 380 Ex).
var Currencies = []CurrencyDef{
	// Core & Tiered Orbs
	{Key: "divine", NinjaName: "Divine Orb", RuName: "Божественная сфера", CategoryRu: "Основные сферы", NinjaCat: "Currency", FallbackDiv: 1.0},
	{Key: "chaos", NinjaName: "Chaos Orb", RuName: "Сфера хаоса", CategoryRu: "Основные сферы", NinjaCat: "Currency", FallbackDiv: 0.0714},
	{Key: "exalted", NinjaName: "Exalted Orb", RuName: "Сфера возвышения", CategoryRu: "Основные сферы", NinjaCat: "Currency", FallbackDiv: 0.00264},
	{Key: "annul", NinjaName: "Orb of Annulment", RuName: "Сфера отмены", CategoryRu: "Основные сферы", NinjaCat: "Currency", FallbackDiv: 0.55},
	{Key: "fracture", NinjaName: "Fracturing Orb", RuName: "Раскалывающая сфера", CategoryRu: "Основные сферы", NinjaCat: "Currency", FallbackDiv: 3.75},
	{Key: "greater_transmute", NinjaName: "Greater Orb of Transmutation", RuName: "Большая сфера превращения", CategoryRu: "Тирные сферы", NinjaCat: "Currency", MinModLevel: 44, TierLabel: "Т2", FallbackDiv: 0.00118},
	{Key: "perfect_transmute", NinjaName: "Perfect Orb of Transmutation", RuName: "Совершенная сфера превращения", CategoryRu: "Тирные сферы", NinjaCat: "Currency", MinModLevel: 70, TierLabel: "Т3", FallbackDiv: 0.0435},
	{Key: "greater_aug", NinjaName: "Greater Orb of Augmentation", RuName: "Большая сфера усиления", CategoryRu: "Тирные сферы", NinjaCat: "Currency", MinModLevel: 44, TierLabel: "Т2", FallbackDiv: 0.00137},
	{Key: "perfect_aug", NinjaName: "Perfect Orb of Augmentation", RuName: "Совершенная сфера усиления", CategoryRu: "Тирные сферы", NinjaCat: "Currency", MinModLevel: 70, TierLabel: "Т3", FallbackDiv: 0.18},
	{Key: "greater_regal", NinjaName: "Greater Regal Orb", RuName: "Большая сфера царей", CategoryRu: "Тирные сферы", NinjaCat: "Currency", MinModLevel: 35, TierLabel: "Т2", FallbackDiv: 0.0074},
	{Key: "perfect_regal", NinjaName: "Perfect Regal Orb", RuName: "Совершенная сфера царей", CategoryRu: "Тирные сферы", NinjaCat: "Currency", MinModLevel: 50, TierLabel: "Т3", FallbackDiv: 0.0625},
	{Key: "greater_chaos", NinjaName: "Greater Chaos Orb", RuName: "Большая сфера хаоса", CategoryRu: "Тирные сферы", NinjaCat: "Currency", FallbackDiv: 0.21},
	{Key: "perfect_chaos", NinjaName: "Perfect Chaos Orb", RuName: "Совершенная сфера хаоса", CategoryRu: "Тирные сферы", NinjaCat: "Currency", FallbackDiv: 4.20},
	{Key: "greater_exalt", NinjaName: "Greater Exalted Orb", RuName: "Большая сфера возвышения", CategoryRu: "Тирные сферы", NinjaCat: "Currency", FallbackDiv: 0.015},
	{Key: "perfect_exalt", NinjaName: "Perfect Exalted Orb", RuName: "Совершенная сфера возвышения", CategoryRu: "Тирные сферы", NinjaCat: "Currency", FallbackDiv: 2.55},
	{Key: "whetstone", NinjaName: "Blacksmith's Whetstone", RuName: "Точильный камень кузнеца", CategoryRu: "Качество и гнёзда", NinjaCat: "Currency", FallbackDiv: 0.005},
	{Key: "scrap", NinjaName: "Armourer's Scrap", RuName: "Деталь доспеха", CategoryRu: "Качество и гнёзда", NinjaCat: "Currency", FallbackDiv: 0.006},
	{Key: "etcher", NinjaName: "Arcanist's Etcher", RuName: "Резец арканиста", CategoryRu: "Качество и гнёзда", NinjaCat: "Currency", FallbackDiv: 0.0057},
	{Key: "artificer", NinjaName: "Artificer's Orb", RuName: "Сфера мастерового", CategoryRu: "Качество и гнёзда", NinjaCat: "Currency", FallbackDiv: 0.0029},

	// Omens (Ritual)
	{Key: "omen_light", NinjaName: "Omen of Light", RuName: "Предзнаменование света", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 19.2, NoteRu: "Сфера отмены удаляет только очернённое свойство"},
	{Key: "omen_whittling", NinjaName: "Omen of Whittling", RuName: "Предзнаменование срезания", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 5.85, NoteRu: "Сфера хаоса удаляет свойство с наименьшим уровнем"},
	{Key: "omen_echoes", NinjaName: "Omen of Abyssal Echoes", RuName: "Предзнаменование отголосков Бездны", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 2.65, NoteRu: "+1 бесплатный переролл в Колодце Душ"},
	{Key: "omen_sin_annul", NinjaName: "Omen of Sinistral Annulment", RuName: "Предзнаменование очищения левши", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 8.7},
	{Key: "omen_dex_annul", NinjaName: "Omen of Dextral Annulment", RuName: "Предзнаменование очищения правши", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 7.75},
	{Key: "omen_sin_erasure", NinjaName: "Omen of Sinistral Erasure", RuName: "Предзнаменование истирания левши", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 6.95},
	{Key: "omen_dex_erasure", NinjaName: "Omen of Dextral Erasure", RuName: "Предзнаменование истирания правши", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 6.8},
	{Key: "omen_sin_crystal", NinjaName: "Omen of Sinistral Crystallisation", RuName: "Предзнаменование кристаллизации левши", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 0.19, NoteRu: "Сущность удаляет только префикс"},
	{Key: "omen_dex_crystal", NinjaName: "Omen of Dextral Crystallisation", RuName: "Предзнаменование кристаллизации правши", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 0.39, NoteRu: "Сущность удаляет только суффикс"},
	{Key: "omen_sin_necro", NinjaName: "Omen of Sinistral Necromancy", RuName: "Предзнаменование некромантии левши", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 0.33, NoteRu: "Очернение строго в префикс"},
	{Key: "omen_dex_necro", NinjaName: "Omen of Dextral Necromancy", RuName: "Предзнаменование некромантии правши", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 0.25, NoteRu: "Очернение строго в суффикс"},
	{Key: "omen_sin_exalt", NinjaName: "Omen of Sinistral Exaltation", RuName: "Предзнаменование возвышения левши", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 0.06},
	{Key: "omen_dex_exalt", NinjaName: "Omen of Dextral Exaltation", RuName: "Предзнаменование возвышения правши", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 0.034},
	{Key: "omen_cat_exalt", NinjaName: "Omen of Catalysing Exaltation", RuName: "Предзнаменование катализирующего возвышения", CategoryRu: "Предзнаменования", NinjaCat: "Ritual", FallbackDiv: 0.13},

	// Forgemarks (Conquerors of Wraeclast 1.0)
	{Key: "sovereign_iron", NinjaName: "Sovereign Iron", RuName: "Царское железо", CategoryRu: "Кузнечные метки", NinjaCat: "Forgemarks", MinModLevel: 50, FallbackDiv: 6.7, NoteRu: "Оружие/колчан: переролл + раскол (ур. 50+)"},
	{Key: "sanguine_iron", NinjaName: "Sanguine Iron", RuName: "Багровое железо", CategoryRu: "Кузнечные метки", NinjaCat: "Forgemarks", MinModLevel: 35, FallbackDiv: 0.86},
	{Key: "eternal_gold", NinjaName: "Eternal Gold", RuName: "Вечное золото", CategoryRu: "Кузнечные метки", NinjaCat: "Forgemarks", MinModLevel: 50, FallbackDiv: 6.6, NoteRu: "Бижутерия: переролл + раскол (ур. 50+)"},
	{Key: "auric_gold", NinjaName: "Auric Gold", RuName: "Янтарное золото", CategoryRu: "Кузнечные метки", NinjaCat: "Forgemarks", MinModLevel: 35, FallbackDiv: 1.9},
	{Key: "undying_hide", NinjaName: "Undying Hide", RuName: "Бессмертная шкура", CategoryRu: "Кузнечные метки", NinjaCat: "Forgemarks", MinModLevel: 50, FallbackDiv: 6.7},
	{Key: "incurable_hide", NinjaName: "Incurable Hide", RuName: "Неизлечимая шкура", CategoryRu: "Кузнечные метки", NinjaCat: "Forgemarks", MinModLevel: 35, FallbackDiv: 0.36, NoteRu: "Броня/пояс: дешёвый переролл + раскол (ур. 35+)"},

	// Abyssal Bones
	{Key: "ancient_jawbone", NinjaName: "Ancient Jawbone", RuName: "Древняя челюсть", CategoryRu: "Кости Бездны", NinjaCat: "Abyss", MinModLevel: 40, FallbackDiv: 7.6},
	{Key: "ancient_rib", NinjaName: "Ancient Rib", RuName: "Древнее ребро", CategoryRu: "Кости Бездны", NinjaCat: "Abyss", MinModLevel: 40, FallbackDiv: 2.45},
	{Key: "ancient_collarbone", NinjaName: "Ancient Collarbone", RuName: "Древняя ключица", CategoryRu: "Кости Бездны", NinjaCat: "Abyss", MinModLevel: 40, FallbackDiv: 2.55},
	{Key: "preserved_rib", NinjaName: "Preserved Rib", RuName: "Консервированное ребро", CategoryRu: "Кости Бездны", NinjaCat: "Abyss", FallbackDiv: 0.019},

	// Essences
	{Key: "essence_horror", NinjaName: "Essence of Horror", RuName: "Сущность ужаса", CategoryRu: "Сущности", NinjaCat: "Essences", FallbackDiv: 1.30, NoteRu: "60% усиления эффекта размещённых предметов"},
	{Key: "essence_hysteria", NinjaName: "Essence of Hysteria", RuName: "Сущность истерии", CategoryRu: "Сущности", NinjaCat: "Essences", FallbackDiv: 0.60},
	{Key: "essence_breach", NinjaName: "Essence of the Breach", RuName: "Сущность Разлома", CategoryRu: "Сущности", NinjaCat: "Essences", FallbackDiv: 0.14},
	{Key: "perf_ess_battle", NinjaName: "Perfect Essence of Battle", RuName: "Совершенная сущность битвы", CategoryRu: "Сущности", NinjaCat: "Essences", FallbackDiv: 0.12},
	{Key: "perf_ess_haste", NinjaName: "Perfect Essence of Haste", RuName: "Совершенная сущность спешки", CategoryRu: "Сущности", NinjaCat: "Essences", FallbackDiv: 0.115},
	{Key: "perf_ess_abrasion", NinjaName: "Perfect Essence of Abrasion", RuName: "Совершенная сущность износа", CategoryRu: "Сущности", NinjaCat: "Essences", FallbackDiv: 0.015},

	// Alloys, Catalysts, Runes
	{Key: "celestial_alloy", NinjaName: "Celestial Alloy", RuName: "Небесный сплав", CategoryRu: "Сплавы и катализаторы", NinjaCat: "Verisium", FallbackDiv: 0.78, NoteRu: "+1 ко всем умениям чар + мана (удаляет 1 нераскол. мод)"},
	{Key: "transcendent_alloy", NinjaName: "Transcendent Alloy", RuName: "Возвышенный сплав", CategoryRu: "Сплавы и катализаторы", NinjaCat: "Verisium", FallbackDiv: 0.29},
	{Key: "reaver_catalyst", NinjaName: "Reaver Catalyst", RuName: "Катализатор потрошителя", CategoryRu: "Сплавы и катализаторы", NinjaCat: "Breach", FallbackDiv: 0.34, NoteRu: "Нужно +34% качества для скачка +3 → +4"},
	{Key: "sibilant_catalyst", NinjaName: "Sibilant Catalyst", RuName: "Свистящий катализатор", CategoryRu: "Сплавы и катализаторы", NinjaCat: "Breach", FallbackDiv: 0.17},
	{Key: "astrid_creativity", NinjaName: "Astrid's Creativity", RuName: "Творчество Астрид", CategoryRu: "Сплавы и катализаторы", NinjaCat: "Runes", FallbackDiv: 2.45},
}

// CurrencyByKey returns a lookup map by internal key.
func CurrencyByKey() map[string]CurrencyDef {
	m := make(map[string]CurrencyDef, len(Currencies))
	for _, c := range Currencies {
		m[c.Key] = c
	}
	return m
}

// Blueprints returns all full-market PoE 2 craft niches across every equipment slot for live Trade2 + Monte Carlo analysis.
func Blueprints() []CraftBlueprint {
	core := []CraftBlueprint{
		{
			ID:                  "dagger_800",
			SlotRu:              "Оружие",
			NameRu:              "Заточенный кинжал / Кинжал бури (800+ УВС)",
			BreakEvenHintRu:     "При падении цены ниже себестоимости целить в 900+ УВС с критом или переключиться на белые базы без Света.",
			BasesRu:             "Заточенный кинжал (1.90 атак/сек), Кинжал бури — ур. 81–82+",
			MetaArchetypesRu:    "Адепт Чаюлы (10.7%) + Убийца (5.3%) • Покров / Шёпот проклятых (носят по 2 кинжала)",
			MetaDemandPct:       16.0,
			TargetSpecRu:        "3× Т1/Т2 префикса урона (% физ. + плоский физ./стих. + очернённый урон) + 23–25% скорости атаки (2.36–2.38 атак/сек)",
			ExitRuleRu:          "Промежуточные 650–760 УВС продавать за 14–28 Бож. без траты Предзнаменования света; откат за 19 Бож. делать только при двух Т1 префиксах.",
			DefaultWhiteBaseDiv: 0.071, // 1 Chaos IB
			DefaultPrepBaseDiv:  5.5,   // 3-8 Div 1x T1 base
			WhiteBaseLabelRu:    "Белый Заточенный кинжал ур.82+ (1 Хаос МВ)",
			PrepBaseLabelRu:     "Заготовка с 1× Т1 уроном ур.81+ (~5.5 Бож.)",
			DefaultSellFloorDiv: 105.0,
			DefaultSellHighDiv:  128.0,
			DefaultListingsIB:   462,
			WhiteBaseQuery: &TradeQuerySpec{
				LabelRu:    "Белый Заточенный кинжал ур.82+",
				FilterHint: "Мгновенный выкуп | Заточенный кинжал | Обычный | Ур. 82+",
				Query: map[string]any{
					"type": "Honed Dagger",
					"filters": map[string]any{
						"type_filters": map[string]any{"filters": map[string]any{"ilvl": map[string]any{"min": 82}, "rarity": map[string]any{"option": "normal"}}},
					},
				},
			},
			SellQuery: &TradeQuerySpec{
				LabelRu:    "Готовый Кинжал 800+ УВС",
				FilterHint: "Мгновенный выкуп | Кинжал | Редкий | Осквернён = Нет | УВС от 800",
				Query: map[string]any{
					"filters": map[string]any{
						"type_filters":      map[string]any{"filters": map[string]any{"category": map[string]any{"option": "weapon.dagger"}, "rarity": map[string]any{"option": "rare"}}},
						"equipment_filters": map[string]any{"filters": map[string]any{"dps": map[string]any{"min": 800}}},
					},
				},
			},
			Variants: []StrategyVariant{
				{
					ID:           "dagger_prep_light",
					NameRu:       "Заготовка Т1 + Раскол + Древняя челюсть (с откатом Светом)",
					SummaryRu:    "Оптимально для банка 120+ Бож.: раскалываем Т1, ловим 2-й Т1 хаосами, добиваем 3-й префикс Челюстью с откатом Предзнаменованием света.",
					BaseModeRu:   "Готовая заготовка с Т1",
					BaseQueryKey: "prepared",
					Ops: []SimOp{
						{Kind: RuleBuyPreparedBase, LabelRu: "Покупка заготовки с Т1 уроном"},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20% качества + 2 гнезда", CurrencyKey: "whetstone", Qty: 20, AuxCurrencyKey: "artificer"},
						{Kind: RuleFracture, LabelRu: "Раскалывающая сфера (1/4 в Т1)", CurrencyKey: "fracture", SuccessProb: 0.25, MaxRetries: 8, ExitValueDiv: 1.5, ExitProb: 0.35},
						{Kind: RuleChaosRollMod, LabelRu: "Большая сфера хаоса до 2-го Т1/Т2 префикса", CurrencyKey: "greater_chaos", SuccessProb: 0.045, MaxRetries: 45},
						{Kind: RuleCrystalEssence, LabelRu: "Кристаллизация правши + Соверш. сущность спешки (23–25% ск. атаки)", CurrencyKey: "perf_ess_haste", OmenKey: "omen_dex_crystal", Qty: 1, SuccessProb: 1.0},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия левши + Отголоски + Древняя челюсть (3-й префикс)", CurrencyKey: "ancient_jawbone", OmenKey: "omen_sin_necro", AuxCurrencyKey: "omen_echoes", ResetOmenKey: "omen_light", SuccessProb: 0.38, MaxRetries: 4, UseLightReset: true, ExitValueDiv: 20.0, ExitProb: 0.45},
						{Kind: RuleWhittlingFinish, LabelRu: "Точечная чистка суффикса Срезанием + Возвышение", CurrencyKey: "omen_whittling", AuxCurrencyKey: "chaos", OmenKey: "omen_dex_exalt", Qty: 1, SuccessProb: 0.72},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0. Покупка базы (1 Хаос белая или 3–8 Бож. с Т1)", DetailRu: "Берём Заточенный кинжал ур. 81–82+ (1.90 базовых атак/сек). Точим 20× Точильным камнем кузнеца.", OrbsRu: []string{"Точильный камень кузнеца"}},
						{TitleRu: "Шаг 1. Раскол первого Т1 префикса", DetailRu: "На 4-модном кинжале применяем Раскалывающую сферу (1/4) или Царское железо на Станке Варрика.", OrbsRu: []string{"Раскалывающая сфера", "Царское железо"}},
						{TitleRu: "Шаг 2. Второй Т1/Т2 префикс + 23–25% ск. атаки", DetailRu: "Крутим Большой сферой хаоса до 2-го префикса урона, затем Предзнаменование кристаллизации правши + Совершенная сущность спешки.", OrbsRu: []string{"Большая сфера хаоса", "Предзнаменование кристаллизации правши", "Совершенная сущность спешки"}, KeyStep: true},
						{TitleRu: "Шаг 3. Третий префикс через Древнюю челюсть", DetailRu: "Активируем Предзнаменование некромантии левши + Предзнаменование отголосков Бездны → Древняя челюсть. Промах откатываем Предзнаменованием света + Сферой отмены.", OrbsRu: []string{"Предзнаменование некромантии левши", "Предзнаменование отголосков Бездны", "Древняя челюсть", "Предзнаменование света"}, KeyStep: true},
						{TitleRu: "Шаг 4. Финал суффиксов", DetailRu: "Чистим слабый суффикс Предзнаменованием срезания + Сферой хаоса, добиваем Предзнаменованием возвышения правши.", OrbsRu: []string{"Предзнаменование срезания", "Предзнаменование возвышения правши"}},
					},
				},
				{
					ID:           "dagger_white_t3_exit",
					NameRu:       "Белые базы за 1 Хаос + Т3 Превращение + продажа полуфабрикатов (без Света)",
					SummaryRu:    "Снижает риск-просадку (P90): стартуем с белых баз за 1 Хаос, не тратим 19 Бож. на Свет — при промахе Челюсти продаём 650+ УВС за 15–22 Бож.",
					BaseModeRu:   "Белая база (1 Хаос МВ)",
					BaseQueryKey: "white",
					Ops: []SimOp{
						{Kind: RuleRollMagicBase, LabelRu: "Белый кинжал (1 Хаос) + Т3 Превращение + Т2 Усиление + Т2 Царей", CurrencyKey: "perfect_transmute", AuxCurrencyKey: "greater_aug", OmenKey: "greater_regal", SuccessProb: 0.14, MaxRetries: 35},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20% качества + 2 гнезда", CurrencyKey: "whetstone", Qty: 20, AuxCurrencyKey: "artificer"},
						{Kind: RuleFracture, LabelRu: "Раскалывающая сфера (1/4 в Т1)", CurrencyKey: "fracture", SuccessProb: 0.25, MaxRetries: 8},
						{Kind: RuleChaosRollMod, LabelRu: "Большая сфера хаоса до 2-го Т1/Т2 префикса", CurrencyKey: "greater_chaos", SuccessProb: 0.045, MaxRetries: 45},
						{Kind: RuleCrystalEssence, LabelRu: "Кристаллизация правши + Соверш. сущность спешки", CurrencyKey: "perf_ess_haste", OmenKey: "omen_dex_crystal", Qty: 1, SuccessProb: 1.0},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия левши + Отголоски + Древняя челюсть (выход при промахе)", CurrencyKey: "ancient_jawbone", OmenKey: "omen_sin_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.38, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 22.0, ExitProb: 0.72},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0. Белые Заточенные кинжалы ур.82+ по 1 Хаосу", DetailRu: "Пробиваем Т3 Совершенной сферой превращения (12–16 Возв.); Т3 усиление жмём только при Т1 на первом шаге.", OrbsRu: []string{"Совершенная сфера превращения", "Большая сфера усиления", "Большая сфера царей"}},
						{TitleRu: "Шаг 1–3. Раскол, Хаосы, Спешка, Челюсть (без Света)", DetailRu: "При промахе Древней челюсти не тратим 19 Бож. на Предзнаменование света, а продаём 650–760 УВС за 15–28 Бож.", OrbsRu: []string{"Раскалывающая сфера", "Древняя челюсть", "Предзнаменование отголосков Бездны"}, KeyStep: true},
					},
				},
			},
		},
		{
			ID:                  "solar_amulet_4",
			SlotRu:              "Бижутерия",
			NameRu:              "Солнечный амулет: +4 ближ. боя + 45+ Духа + Рез./Жизнь",
			BreakEvenHintRu:     "Искать дешёвую базу с готовым расколом +20% макс. качества и пробивать +4 Катализатором потрошителя.",
			BasesRu:             "Солнечный амулет ур. 75–82+ (готовый раскол +20% к макс. качеству)",
			MetaArchetypesRu:    "Мастер клинка (22.9%) + Рыцарь (8.7%) • 84–89% игроков носят редкий амулет",
			MetaDemandPct:       31.6,
			TargetSpecRu:        "+4 к умениям ближнего боя (через 34%+ Катализатора потрошителя) + 45–50 Духа + 45%+ Резистов или 100+ Жизни",
			ExitRuleRu:          "Грязный +3 ближ. боя + 40–44 Духа всё равно залейте 34% Катализатором потрошителя и продайте за 45–58 Бож.",
			DefaultWhiteBaseDiv: 0.071, // Ready [FRAC] +20% Max Qual = 4 Ex - 1 Chaos!
			DefaultPrepBaseDiv:  48.0,  // Ready [FRAC] +3 Melee Solar = 44-55 Div
			WhiteBaseLabelRu:    "Солнечный амулет [Раскол +20% кач.] (1 Хаос МВ!)",
			PrepBaseLabelRu:     "Солнечный амулет [Раскол +3 ближ. боя] (~48 Бож.)",
			DefaultSellFloorDiv: 90.0,
			DefaultSellHighDiv:  105.0,
			DefaultListingsIB:   271,
			WhiteBaseQuery: &TradeQuerySpec{
				LabelRu:    "Солнечный амулет [Раскол +20% макс. качества]",
				FilterHint: "Мгновенный выкуп | Солнечный амулет | Ур. 75+ | Расколотое: +20% к макс. качеству",
				Query: map[string]any{
					"type": "Solar Amulet",
					"filters": map[string]any{
						"type_filters": map[string]any{"filters": map[string]any{"ilvl": map[string]any{"min": 75}}},
					},
					"stats": []map[string]any{
						{"type": "and", "filters": []map[string]any{{"id": "fractured.stat_2039822488", "value": map[string]any{"min": 20}}}},
					},
				},
			},
			SellQuery: &TradeQuerySpec{
				LabelRu:    "Готовый Солнечный амулет +4 ближ. боя + 45 Духа + Рез./Жизнь",
				FilterHint: "Мгновенный выкуп | Солнечный амулет | +4 ближ. боя | Дух от 45 | Рез. от 45 или Жизнь от 100",
				Query: map[string]any{
					"type": "Solar Amulet",
					"filters": map[string]any{
						"type_filters": map[string]any{"filters": map[string]any{"rarity": map[string]any{"option": "rare"}}},
					},
					"stats": []map[string]any{
						{"type": "and", "filters": []map[string]any{
							{"id": "explicit.stat_9187492", "value": map[string]any{"min": 4}},
							{"id": "explicit.stat_3981240776", "value": map[string]any{"min": 45}},
						}},
						{"type": "count", "value": map[string]any{"min": 1}, "filters": []map[string]any{
							{"id": "pseudo.pseudo_total_elemental_resistance", "value": map[string]any{"min": 45}},
							{"id": "pseudo.pseudo_total_life", "value": map[string]any{"min": 100}},
						}},
					},
				},
			},
			Variants: []StrategyVariant{
				{
					ID:           "solar_prep_melee3",
					NameRu:       "Заготовка +3 ближ. боя (~48 Бож.) + Древняя ключица (Дух) + 34% Катализаторы",
					SummaryRu:    "Сверено с Craft of Exile 1.0: вес +3 ближ. боя всего 100/54900 (0.18% на Большой хаос!), поэтому покупка заготовки +3 и очернение Духа (14.4% на Ключицу+Отголоски) с выходом через 45–58 Бож. намного надёжнее спама хаосов.",
					BaseModeRu:   "Заготовка [Раскол +3 ближ. боя] (~48 Бож.)",
					BaseQueryKey: "prepared",
					Ops: []SimOp{
						{Kind: RuleBuyPreparedBase, LabelRu: "Покупка Солнечного амулета с расколом +3 ближ. боя (~48 Бож.)"},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия левши + Отголоски + Древняя ключица (45+ Духа, шанс 14.4% по CoE)", CurrencyKey: "ancient_collarbone", OmenKey: "omen_sin_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.15, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 52.0, ExitProb: 0.85},
						{Kind: RuleWhittlingFinish, LabelRu: "Срезание мусора + Возвышение до Рез./Жизни", CurrencyKey: "omen_whittling", AuxCurrencyKey: "chaos", OmenKey: "omen_dex_exalt", Qty: 1, SuccessProb: 0.65},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20× Катализатор потрошителя (до 34–40% → пробивка +3 в +4!)", CurrencyKey: "reaver_catalyst", Qty: 20},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0. Покупка заготовки с +3 ближ. боя", DetailRu: "По Craft of Exile вес +3 ближ. боя всего 100/54 900 (0.18% на Большой хаос), поэтому проще купить готовую базу с +3 (или расколом +3).", OrbsRu: []string{"Божественная сфера"}, KeyStep: true},
						{TitleRu: "Шаг 1. Очернение Духа Древней ключицей (14.4% с Отголосками)", DetailRu: "Некромантия левши + Отголоски + Древняя ключица. При промахе Духа (поймали Жизнь/ЭЩ) продаём амулет +3/+4 за 48–58 Бож.", OrbsRu: []string{"Предзнаменование некромантии левши", "Предзнаменование отголосков Бездны", "Древняя ключица"}, KeyStep: true},
						{TitleRu: "Шаг 2. Добивка суффиксов и 34%+ Катализатора потрошителя", DetailRu: "Срезаем слабый суффикс и заливаем 20× Катализатор потрошителя (пробивает +3 в +4!).", OrbsRu: []string{"Предзнаменование срезания", "Катализатор потрошителя"}, KeyStep: true},
					},
				},
				{
					ID:           "solar_frac_qual_chaos",
					NameRu:       "Раскол +20% кач. (1 Хаос) + спам Большим хаосом (CoE вес 0.18%!) + Ключица",
					SummaryRu:    "Честная сверка с Craft of Exile 1.0: поймать +3 ближ. боя Большим хаосом стоит в среднем ~550–800 сфер (вес 100 из 54 900 суффиксов), даже с выходом на +3 чар/приспешников это экстремально дорого.",
					BaseModeRu:   "Готовый раскол +20% кач. (1 Хаос)",
					BaseQueryKey: "white",
					Ops: []SimOp{
						{Kind: RuleBuyPreparedBase, LabelRu: "Покупка Солнечного амулета с расколом +20% кач. (1 Хаос)"},
						{Kind: RuleChaosRollMod, LabelRu: "Большая сфера хаоса до +3 ближ. боя (CoE: 0.18% суффикс, ~0.35% с учётом пивотов +3)", CurrencyKey: "greater_chaos", SuccessProb: 0.0035, MaxRetries: 450},
						{Kind: RuleForgemark, LabelRu: "Вечное золото на Станке Варрика (2-й раскол)", CurrencyKey: "eternal_gold", SuccessProb: 0.50, MaxRetries: 2},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия левши + Отголоски + Древняя ключица (45+ Духа, CoE 14.4%)", CurrencyKey: "ancient_collarbone", OmenKey: "omen_sin_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.15, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 48.0, ExitProb: 0.75},
						{Kind: RuleWhittlingFinish, LabelRu: "Срезание мусора + Возвышение до Рез./Жизни", CurrencyKey: "omen_whittling", AuxCurrencyKey: "chaos", OmenKey: "omen_dex_exalt", Qty: 1, SuccessProb: 0.65},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20× Катализатор потрошителя (до 34–40% → пробивка +3 в +4!)", CurrencyKey: "reaver_catalyst", Qty: 20},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0–1. База с расколом +20% кач. + реальная цена спама Хаосов", DetailRu: "По весам Craft of Exile (100 из 54 900) шанс поймать +3 ближ. боя Большим хаосом ~0.18% за суффикс — симулятор честно считает реальную стоимость спама.", OrbsRu: []string{"Большая сфера хаоса", "Вечное золото"}, KeyStep: true},
						{TitleRu: "Шаг 2–3. Древняя ключица + Катализатор потрошителя", DetailRu: "Очернение префикса на 45+ Духа (14.4% с Отголосками) и заливка 34%+ Катализатора потрошителя.", OrbsRu: []string{"Древняя ключица", "Катализатор потрошителя"}},
					},
				},
			},
		},
		{
			ID:                  "obliterator_bow",
			SlotRu:              "Оружие",
			NameRu:              "Лук изничтожителя: +4 к снарядам + 500+ УВС + Ск. атаки",
			BreakEvenHintRu:     "Целиться в 580+ УВС с 14%+ скорости атаки или использовать более дешёвую заготовку +4.",
			BasesRu:             "Лук изничтожителя ур. 81–82+ (всего 59 готовых лотов на сервере!)",
			MetaArchetypesRu:    "Пылающий вихрь (75% редкий лук) + Вестник льда (36%) • Диверсант (6.6%) + Снайпер (5.0%)",
			MetaDemandPct:       18.0,
			TargetSpecRu:        "+4 к умениям снарядов + 500–650 УВС (высокий физ./стих. урон + 14–18% скорости атаки)",
			ExitRuleRu:          "Луки 500–540 УВС уходят за 49–65 Бож., 580–650+ УВС со скоростью атаки — за 85–105 Бож.",
			DefaultWhiteBaseDiv: 0.05, // 1-5 Ex for +4 base / 1 Chaos white
			DefaultPrepBaseDiv:  1.2,  // +4 Proj + 1x T1 damage base
			WhiteBaseLabelRu:    "Лук изничтожителя с +4 ур.81+ (1–5 Возв. МВ)",
			PrepBaseLabelRu:     "Заготовка +4 + 1× Т1 урон (~1.2 Бож.)",
			DefaultSellFloorDiv: 49.0,
			DefaultSellHighDiv:  95.0,
			DefaultListingsIB:   59,
			WhiteBaseQuery: &TradeQuerySpec{
				LabelRu:    "Заготовка Лук изничтожителя +4 к снарядам",
				FilterHint: "Мгновенный выкуп | Лук изничтожителя | Ур. 81+ | +4 к умениям снарядов",
				Query: map[string]any{
					"type": "Obliterator Bow",
					"filters": map[string]any{
						"type_filters": map[string]any{"filters": map[string]any{"ilvl": map[string]any{"min": 81}, "rarity": map[string]any{"option": "nonunique"}}},
					},
					"stats": []map[string]any{
						{"type": "and", "filters": []map[string]any{{"id": "explicit.stat_1202301673", "value": map[string]any{"min": 4}}}},
					},
				},
			},
			SellQuery: &TradeQuerySpec{
				LabelRu:    "Готовый Лук изничтожителя +4 и 500+ УВС",
				FilterHint: "Мгновенный выкуп | Лук изничтожителя | Редкий | +4 к умениям снарядов | УВС от 500",
				Query: map[string]any{
					"type": "Obliterator Bow",
					"filters": map[string]any{
						"type_filters":      map[string]any{"filters": map[string]any{"rarity": map[string]any{"option": "rare"}}},
						"equipment_filters": map[string]any{"filters": map[string]any{"dps": map[string]any{"min": 500}}},
					},
					"stats": []map[string]any{
						{"type": "and", "filters": []map[string]any{{"id": "explicit.stat_1202301673", "value": map[string]any{"min": 4}}}},
					},
				},
			},
			Variants: []StrategyVariant{
				{
					ID:           "bow_prep_jawbone",
					NameRu:       "Заготовка +4 + Т1 урон → Сущность износа → Древняя челюсть (без Света)",
					SummaryRu:    "Лучший баланс ROI (165–215%): дешёвая заготовка с +4 и Т1 уроном, добивка 3-го урона/скорости атаки Древней челюстью.",
					BaseModeRu:   "Заготовка +4 + Т1 урон (~1.2 Бож.)",
					BaseQueryKey: "prepared",
					Ops: []SimOp{
						{Kind: RuleBuyPreparedBase, LabelRu: "Покупка Лука изничтожителя +4 + 1× Т1 урон"},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20% качества + 2 гнезда", CurrencyKey: "whetstone", Qty: 20, AuxCurrencyKey: "artificer"},
						{Kind: RuleFracture, LabelRu: "Раскалывающая сфера (фиксация +4 или Т1 урона)", CurrencyKey: "fracture", SuccessProb: 0.50, MaxRetries: 4},
						{Kind: RuleCrystalEssence, LabelRu: "Кристаллизация правши + Соверш. сущность износа", CurrencyKey: "perf_ess_abrasion", OmenKey: "omen_dex_crystal", Qty: 1, SuccessProb: 0.85},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия + Отголоски + Древняя челюсть (3-й урон/ск. атаки, CoE ~26%)", CurrencyKey: "ancient_jawbone", OmenKey: "omen_dex_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.28, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 18.0, ExitProb: 0.65},
						{Kind: RuleWhittlingFinish, LabelRu: "Срезание слабого тира + Большое возвышение", CurrencyKey: "omen_whittling", AuxCurrencyKey: "chaos", OmenKey: "omen_dex_exalt", Qty: 1, SuccessProb: 0.72},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0. Покупка заготовки с +4 к снарядам", DetailRu: "Скупаем по Мгновенному выкупу Лук изничтожителя ур.81–82 с +4 к снарядам и 1× Т1 префиксом урона (5 Возв. – 2 Бож.). Точим 20× Точильным камнем.", OrbsRu: []string{"Точильный камень кузнеца"}},
						{TitleRu: "Шаг 1. Фиксация +4 и 2-го префикса урона", DetailRu: "Раскалываем +4 или Т1 урон (Раскалывающая сфера), затем Кристаллизация правши + Совершенная сущность износа.", OrbsRu: []string{"Раскалывающая сфера", "Предзнаменование кристаллизации правши", "Совершенная сущность износа"}, KeyStep: true},
						{TitleRu: "Шаг 2. Добивка урона или 14–18% ск. атаки Древней челюстью", DetailRu: "Некромантия левши (на % физ.) или правши (на 14–18% ск. атаки + спутники) + Отголоски Бездны + Древняя челюсть.", OrbsRu: []string{"Предзнаменование некромантии правши", "Предзнаменование отголосков Бездны", "Древняя челюсть"}, KeyStep: true},
						{TitleRu: "Шаг 3. Финиш и 2 гнезда", DetailRu: "Точечное Предзнаменование срезания при необходимости, 2 гнезда Сферой мастерового — продаём чистым.", OrbsRu: []string{"Предзнаменование срезания", "Сфера мастерового"}},
					},
				},
			},
		},
		{
			ID:                  "sword_950",
			SlotRu:              "Оружие",
			NameRu:              "Двуручный меч 950+ физ. УВС (Святой / Сбалансированный длинный меч)",
			BreakEvenHintRu:     "Промежуточные 800–900 физ. УВС продавать сразу; Свет тратить только при двух Т1 физ-префиксах.",
			BasesRu:             "Сбалансированный длинный меч (бел. 5–6 Возв.), Святой длинный меч — ур. 81–82+",
			MetaArchetypesRu:    "Мастер клинка (22.9%) + Рыцарь (8.7%) = 31.6% ладдера • в пару к Зеленозубу",
			MetaDemandPct:       31.6,
			TargetSpecRu:        "3 физ-префикса (% физ. + гибрид % физ./меткость + плоский физ.) + 23–25% скорости атаки → 950–1050+ физ. УВС",
			ExitRuleRu:          "Промежуточные 800–900 физ. УВС продавать за 25–45 Бож. (мгновенный сбыт), Свет тратить только при двух Т1 физ-префиксах.",
			DefaultWhiteBaseDiv: 0.015, // 5-6 Ex IB
			DefaultPrepBaseDiv:  2.5,   // T1 %Phys base
			WhiteBaseLabelRu:    "Белый Сбалансированный меч ур.82+ (5–6 Возв. МВ)",
			PrepBaseLabelRu:     "Заготовка с Т1 % физ. урона (~2.5 Бож.)",
			DefaultSellFloorDiv: 70.0,
			DefaultSellHighDiv:  95.0,
			DefaultListingsIB:   732,
			WhiteBaseQuery: &TradeQuerySpec{
				LabelRu:    "Белый Сбалансированный длинный меч ур.82+",
				FilterHint: "Мгновенный выкуп | Сбалансированный длинный меч | Обычный | Ур. 82+",
				Query: map[string]any{
					"type": "Balanced Longsword",
					"filters": map[string]any{
						"type_filters": map[string]any{"filters": map[string]any{"ilvl": map[string]any{"min": 82}, "rarity": map[string]any{"option": "normal"}}},
					},
				},
			},
			SellQuery: &TradeQuerySpec{
				LabelRu:    "Готовый Двуручный меч 950+ физ. УВС",
				FilterHint: "Мгновенный выкуп | Двуручный меч | Редкий | Физ. УВС от 950",
				Query: map[string]any{
					"filters": map[string]any{
						"type_filters":      map[string]any{"filters": map[string]any{"category": map[string]any{"option": "weapon.twosword"}, "rarity": map[string]any{"option": "rare"}}},
						"equipment_filters": map[string]any{"filters": map[string]any{"pdps": map[string]any{"min": 950}}},
					},
				},
			},
			Variants: []StrategyVariant{
				{
					ID:           "sword_frac_jawbone_haste",
					NameRu:       "Заготовка Т1 % физ. + Раскол + Древняя челюсть + Сущность спешки",
					SummaryRu:    "Классический высоколиквидный крафт 950+ физ. УВС с гарантированной 23–25% скоростью атаки за 7 Хаосов.",
					BaseModeRu:   "Заготовка с Т1 % физ. (~2.5 Бож.)",
					BaseQueryKey: "prepared",
					Ops: []SimOp{
						{Kind: RuleBuyPreparedBase, LabelRu: "Покупка Святого / Сбалансированного меча с Т1 физ."},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20% качества + 2 гнезда", CurrencyKey: "whetstone", Qty: 20, AuxCurrencyKey: "artificer"},
						{Kind: RuleFracture, LabelRu: "Раскалывающая сфера (1/4 в Т1 % физ.)", CurrencyKey: "fracture", SuccessProb: 0.25, MaxRetries: 8},
						{Kind: RuleChaosRollMod, LabelRu: "Большая сфера хаоса до 2-го физ-префикса (CoE физ-пул ~2.2%)", CurrencyKey: "greater_chaos", SuccessProb: 0.025, MaxRetries: 75},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия левши + Отголоски + Древняя челюсть (3-й физ-префикс, CoE ~24%)", CurrencyKey: "ancient_jawbone", OmenKey: "omen_sin_necro", AuxCurrencyKey: "omen_echoes", ResetOmenKey: "omen_light", SuccessProb: 0.25, MaxRetries: 3, UseLightReset: true, ExitValueDiv: 32.0, ExitProb: 0.6},
						{Kind: RuleCrystalEssence, LabelRu: "Кристаллизация правши + Соверш. сущность спешки (23–25% ск. атаки)", CurrencyKey: "perf_ess_haste", OmenKey: "omen_dex_crystal", Qty: 1, SuccessProb: 1.0},
						{Kind: RuleWhittlingFinish, LabelRu: "Срезание мусора + Соверш. возвышение суффикса", CurrencyKey: "omen_whittling", AuxCurrencyKey: "chaos", OmenKey: "omen_dex_exalt", Qty: 1, SuccessProb: 0.70},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0. База Святой / Сбалансированный длинный меч ур.81–82+", DetailRu: "Ханджа медленнее (1.20 атак/сек). Заливаем 20× Точильным камнем кузнеца до +20% качества.", OrbsRu: []string{"Точильный камень кузнеца"}},
						{TitleRu: "Шаг 1. Раскол Т1 % физ. + 2-й физ-префикс", DetailRu: "Раскалывающая сфера → Большая сфера хаоса до гибрида % физ./меткость или плоского физ. Бонус для Песчаного вихря: Царское железо в мусорный суффикс.", OrbsRu: []string{"Раскалывающая сфера", "Большая сфера хаоса", "Царское железо"}},
						{TitleRu: "Шаг 2. 3-й физ-префикс через Древнюю челюсть", DetailRu: "Некромантия левши + Отголоски Бездны + Древняя челюсть. Откат только через Предзнаменование света + Сфера отмены.", OrbsRu: []string{"Предзнаменование некромантии левши", "Предзнаменование отголосков Бездны", "Древняя челюсть", "Предзнаменование света"}, KeyStep: true},
						{TitleRu: "Шаг 3. Гарантированные 23–25% ск. атаки за 7 Хаосов", DetailRu: "Предзнаменование кристаллизации правши + Совершенная сущность спешки → 950–1050+ физ. УВС!", OrbsRu: []string{"Предзнаменование кристаллизации правши", "Совершенная сущность спешки"}, KeyStep: true},
					},
				},
				{
					ID:           "sword_white_no_light_exit",
					NameRu:       "Белые мечи (5–6 Возв.) + Т3 Превращение + продажа 800–900 УВС (без Света)",
					SummaryRu:    "Без переплаты 19 Бож. за Предзнаменование света: при промахе Древней челюсти продаём 800–900 физ. УВС за 28–38 Бож.",
					BaseModeRu:   "Белая база (5–6 Возв. МВ)",
					BaseQueryKey: "white",
					Ops: []SimOp{
						{Kind: RuleRollMagicBase, LabelRu: "Белый меч (5–6 Возв.) + Т3 Превращение + Т2 Усиление + Т2 Царей", CurrencyKey: "perfect_transmute", AuxCurrencyKey: "greater_aug", OmenKey: "greater_regal", SuccessProb: 0.14, MaxRetries: 30},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20% качества + 2 гнезда", CurrencyKey: "whetstone", Qty: 20, AuxCurrencyKey: "artificer"},
						{Kind: RuleFracture, LabelRu: "Раскалывающая сфера (1/4 в Т1 % физ.)", CurrencyKey: "fracture", SuccessProb: 0.25, MaxRetries: 8},
						{Kind: RuleChaosRollMod, LabelRu: "Большая сфера хаоса до 2-го физ-префикса (CoE физ-пул ~2.2%)", CurrencyKey: "greater_chaos", SuccessProb: 0.025, MaxRetries: 75},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия левши + Отголоски + Древняя челюсть (выход при промахе, CoE ~24%)", CurrencyKey: "ancient_jawbone", OmenKey: "omen_sin_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.25, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 32.0, ExitProb: 0.72},
						{Kind: RuleCrystalEssence, LabelRu: "Кристаллизация правши + Соверш. сущность спешки (23–25% ск. атаки)", CurrencyKey: "perf_ess_haste", OmenKey: "omen_dex_crystal", Qty: 1, SuccessProb: 1.0},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0. Белые Сбалансированные мечи ур.82+ по 5–6 Возв.", DetailRu: "Пробиваем Т3 Совершенной сферой превращения (12–16 Возв.) → Т2 усиление + Т2 сфера царей.", OrbsRu: []string{"Совершенная сфера превращения", "Большая сфера усиления", "Большая сфера царей"}},
						{TitleRu: "Шаг 1–3. Раскол, Хаосы, Челюсть без Света → Сущность спешки", DetailRu: "При промахе Древней челюсти продаём 800–900 физ. УВС за 28–38 Бож. вместо траты 19 Бож. на Свет.", OrbsRu: []string{"Раскалывающая сфера", "Древняя челюсть", "Совершенная сущность спешки"}, KeyStep: true},
					},
				},
			},
		},
		{
			ID:                  "wand_6_spell",
			SlotRu:              "Оружие",
			NameRu:              "+6 Жезл (+5 Стих. + +1 ко всем чарам через Небесный сплав)",
			BreakEvenHintRu:     "Следить за спредом между базой +5 и готовым +6; при узком спреде докручивать доп. стих. урон.",
			BasesRu:             "Электризующий, Хладный, Переливающий, Дуэльный жезл ур. 80–82+",
			MetaArchetypesRu:    "Морозная бомба (12%) / Искра / Ткач бурь • Редкий жезл у 10% ладдера",
			MetaDemandPct:       12.0,
			TargetSpecRu:        "+5 к чарам холода/молнии/огня + Небесный сплав (+1 ко всем чарам + 140–170 маны) + очернённый доп. стих. урон / скорость чар",
			ExitRuleRu:          "НЕ тратьте Предзнаменование света (19 Бож.) на рядовой +6 жезл: даже базовый +6 по Мгновенному выкупу стартует от 40 Бож.",
			DefaultWhiteBaseDiv: 0.0026, // 1 Ex IB
			DefaultPrepBaseDiv:  17.0,   // 15-25 Div IB (+5 Ele Spell)
			WhiteBaseLabelRu:    "Белый Жезл ур.81+ (1 Возв. МВ)",
			PrepBaseLabelRu:     "Готовый +5 Стих. Жезл ур.80+ (15–25 Бож. МВ)",
			DefaultSellFloorDiv: 40.0,
			DefaultSellHighDiv:  59.0,
			DefaultListingsIB:   145,
			PrepBaseQuery: &TradeQuerySpec{
				LabelRu:    "Заготовка +5 стихийных чар Жезл ур.80+",
				FilterHint: "Мгновенный выкуп | Жезл | Ур. 80+ | +5 к чарам холода/огня/молнии",
				Query: map[string]any{
					"filters": map[string]any{
						"type_filters": map[string]any{"filters": map[string]any{"category": map[string]any{"option": "weapon.wand"}, "ilvl": map[string]any{"min": 80}, "rarity": map[string]any{"option": "nonunique"}}},
					},
					"stats": []map[string]any{
						{"type": "count", "value": map[string]any{"min": 1}, "filters": []map[string]any{
							{"id": "explicit.stat_1545858329", "value": map[string]any{"min": 5}},
							{"id": "explicit.stat_591105508", "value": map[string]any{"min": 5}},
							{"id": "explicit.stat_2254480358", "value": map[string]any{"min": 5}},
						}},
					},
				},
			},
			SellQuery: &TradeQuerySpec{
				LabelRu:    "Готовый +6 Жезл (+5 Стих. + +1 Все чары)",
				FilterHint: "Мгновенный выкуп | Жезл | Редкий | +1 ко всем чарам И +5 к стих. чарам",
				Query: map[string]any{
					"filters": map[string]any{
						"type_filters": map[string]any{"filters": map[string]any{"category": map[string]any{"option": "weapon.wand"}, "rarity": map[string]any{"option": "rare"}}},
					},
					"stats": []map[string]any{
						{"type": "and", "filters": []map[string]any{{"id": "explicit.stat_124131830", "value": map[string]any{"min": 1}}}},
						{"type": "count", "value": map[string]any{"min": 1}, "filters": []map[string]any{
							{"id": "explicit.stat_1545858329", "value": map[string]any{"min": 5}},
							{"id": "explicit.stat_591105508", "value": map[string]any{"min": 5}},
							{"id": "explicit.stat_2254480358", "value": map[string]any{"min": 5}},
							{"id": "explicit.stat_4226189338", "value": map[string]any{"min": 5}},
						}},
					},
				},
			},
			Variants: []StrategyVariant{
				{
					ID:           "wand_sanguine_alloy",
					NameRu:       "База +5 (17 Бож.) + Багровое железо (12 Хаос.) + Небесный сплав (10 Хаос.) + Челюсть",
					SummaryRu:    "Риск 1/5 потерять незафрактуренный +5 на Сплаве, но избегаем 4-кратных трат на Раскол — проверяется автоматически в симуляторе!",
					BaseModeRu:   "База +5 стихийных (15–22 Бож. МВ)",
					BaseQueryKey: "prepared",
					Ops: []SimOp{
						{Kind: RuleBuyPreparedBase, LabelRu: "Покупка базы +5 к чарам холода/молнии/огня"},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20× Резец арканиста (+20% кач.)", CurrencyKey: "etcher", Qty: 20},
						{Kind: RuleForgemark, LabelRu: "Багровое железо на мусорный мод (Станок Варрика)", CurrencyKey: "sanguine_iron", SuccessProb: 1.0, MaxRetries: 1},
						{Kind: RuleCelestialAlloy, LabelRu: "Небесный сплав (+1 ко всем чарам, шанс сохранить +5 = 4/5)", CurrencyKey: "celestial_alloy", KeepFraction: 0.80, IsProtected: false},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия левши + Отголоски + Древняя челюсть (доп. стих. урон)", CurrencyKey: "ancient_jawbone", OmenKey: "omen_sin_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.72, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 40.0, ExitProb: 0.90},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0. База +5 стихийных чар (15–22 Бож. МВ)", DetailRu: "Хладный / Электризующий / Переливающий / Дуэльный жезл ур. 80–82+. 20× Резец арканиста.", OrbsRu: []string{"Резец арканиста"}},
						{TitleRu: "Шаг 1. Багровое железо → Небесный сплав (10–11 Хаос.)", DetailRu: "На 5–6-модном жезле вешаем Багровое железо на мусор (Станок Варрика), затем кликаем Небесный сплав (80% шанс сохранить +5 и получить +6!).", OrbsRu: []string{"Багровое железо", "Небесный сплав"}, KeyStep: true},
						{TitleRu: "Шаг 2. Докрутка очернения Древней челюстью", DetailRu: "Некромантия левши + Отголоски Бездны + Древняя челюсть → 18–26% доп. стих. урона (поднимает цену с 40 до 55–59 Бож.).", OrbsRu: []string{"Предзнаменование некромантии левши", "Предзнаменование отголосков Бездны", "Древняя челюсть"}, KeyStep: true},
					},
				},
				{
					ID:           "wand_fracture_alloy",
					NameRu:       "База +5 → Раскалывающая сфера (100% защита +5) → Небесный сплав → Челюсть",
					SummaryRu:    "Безопасный Сплав после раскола +5, но риск 3/4 не попасть расколом на базе за 17 Бож. Симулятор сравнивает обе стратегии по EV!",
					BaseModeRu:   "База +5 стихийных (15–22 Бож. МВ)",
					BaseQueryKey: "prepared",
					Ops: []SimOp{
						{Kind: RuleBuyPreparedBase, LabelRu: "Покупка базы +5 к чарам"},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20× Резец арканиста", CurrencyKey: "etcher", Qty: 20},
						{Kind: RuleFracture, LabelRu: "Раскалывающая сфера (1/4 в +5; промах всё равно продаётся за ~14 Бож.)", CurrencyKey: "fracture", SuccessProb: 0.25, MaxRetries: 4, ExitValueDiv: 14.0, ExitProb: 0.85},
						{Kind: RuleCelestialAlloy, LabelRu: "Небесный сплав (100% безопасно!)", CurrencyKey: "celestial_alloy", KeepFraction: 1.0, IsProtected: true},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия + Отголоски + Древняя челюсть", CurrencyKey: "ancient_jawbone", OmenKey: "omen_sin_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.72, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 40.0, ExitProb: 0.90},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 1. Попытка раскола +5 (1/4)", DetailRu: "Если раскол промахнулся — базу с +5 всё равно можно продать за ~14 Бож. При попадании Небесный сплав безопасен на 100%.", OrbsRu: []string{"Раскалывающая сфера", "Небесный сплав"}, KeyStep: true},
					},
				},
			},
		},
		{
			ID:                  "gloves_horror_2sock",
			SlotRu:              "Броня",
			NameRu:              "Образцовые 2-сокет Перчатки (Ужас): +2 ближ. боя + Физ. урон 12+",
			BreakEvenHintRu:     "Ловить двойной плоский урон + +2 ближ. боя и не переплачивать за белые базы дороже 3 Хаосов.",
			BasesRu:             "Образцовые Стальные/Узорчатые/Командирские рукавицы, Изысканные перчатки, Наручи ур.82+",
			MetaArchetypesRu:    "92–94% всех Мастеров клинка и Рыцарей • Мгновенная ликвидность",
			MetaDemandPct:       31.6,
			TargetSpecRu:        "2 гнезда + 60% усиления гнёзд (Сущность ужаса) + +2 к умениям ближ. боя + плоский физ. урон 12+ (+ 2-й плоский стих.)",
			ExitRuleRu:          "1× плоский физ. + +2 ближ. боя + 60% Ужас = 20–25 Бож.; с 2× плоским уроном = 35–42 Бож.; слабые траи уходят за 2–5 Бож.",
			DefaultWhiteBaseDiv: 0.18,  // 2-3 Chaos IB (matches user screenshot!)
			DefaultPrepBaseDiv:  0.071, // 1 Chaos rare 2-sock base
			WhiteBaseLabelRu:    "Белые Образцовые 2-сокет Перчатки ур.82+ (2–3 Хаоса МВ)",
			PrepBaseLabelRu:     "Редкие 2-сокет Перчатки ур.82+ (1 Хаос МВ)",
			DefaultSellFloorDiv: 20.0,
			DefaultSellHighDiv:  40.0,
			DefaultListingsIB:   281,
			WhiteBaseQuery: &TradeQuerySpec{
				LabelRu:    "Белые Образцовые 2-сокет Перчатки ур.82+",
				FilterHint: "Мгновенный выкуп | Перчатки | Обычные | Ур. 82+ | Гнёзд от 2",
				Query: map[string]any{
					"filters": map[string]any{
						"type_filters":      map[string]any{"filters": map[string]any{"category": map[string]any{"option": "armour.gloves"}, "ilvl": map[string]any{"min": 82}, "rarity": map[string]any{"option": "normal"}}},
						"equipment_filters": map[string]any{"filters": map[string]any{"rune_sockets": map[string]any{"min": 2}}},
					},
				},
			},
			SellQuery: &TradeQuerySpec{
				LabelRu:    "Готовые 2-сокет Перчатки +2 ближ. боя + Физ 12+ + Ужас",
				FilterHint: "Мгновенный выкуп | Перчатки | 2 гнезда | +2 ближ. боя | Физ. к атакам от 12 | Усиление гнёзд от 50%",
				Query: map[string]any{
					"filters": map[string]any{
						"type_filters":      map[string]any{"filters": map[string]any{"category": map[string]any{"option": "armour.gloves"}, "rarity": map[string]any{"option": "rare"}}},
						"equipment_filters": map[string]any{"filters": map[string]any{"rune_sockets": map[string]any{"min": 2}}},
					},
					"stats": []map[string]any{
						{"type": "and", "filters": []map[string]any{
							{"id": "explicit.stat_9187492", "value": map[string]any{"min": 2}},
							{"id": "explicit.stat_3032590688", "value": map[string]any{"min": 12}},
							{"id": "explicit.stat_2081918629", "value": map[string]any{"min": 50}},
						}},
					},
				},
			},
			Variants: []StrategyVariant{
				{
					ID:           "gloves_white_t3",
					NameRu:       "Белые Образцовые базы (2–3 Хаоса) + Т3 Превращение → Сущность ужаса → Древнее ребро",
					SummaryRu:    "Учитывает реальную цену белой 2-сокет базы (2–3 Хаоса): Т3 превращение (12–16 Возв.), затем Сущность ужаса под Кристаллизацией правши и очернение Ребром.",
					BaseModeRu:   "Белая Образцовая база (2–3 Хаоса МВ)",
					BaseQueryKey: "white",
					Ops: []SimOp{
						{Kind: RuleRollMagicBase, LabelRu: "Белая база (2–3 Хаоса) + Т3 Превращение до Т1 Физ. 12+ (CoE: 18.2% префиксов; +2 ближ. боя ур.41 — не падает с Т3!)", CurrencyKey: "perfect_transmute", AuxCurrencyKey: "greater_aug", OmenKey: "greater_regal", SuccessProb: 0.18, MaxRetries: 18},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20× Деталь доспеха (+20% кач.)", CurrencyKey: "scrap", Qty: 20},
						{Kind: RuleCrystalEssence, LabelRu: "Кристаллизация правши + Сущность ужаса (60% эффект гнёзд)", CurrencyKey: "essence_horror", OmenKey: "omen_dex_crystal", Qty: 1, SuccessProb: 0.90},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия + Отголоски + Древнее ребро (Физ 12+ CoE 21.2% / +2 ближ. боя)", CurrencyKey: "ancient_rib", OmenKey: "omen_dex_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.24, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 4.5, ExitProb: 0.75},
						{Kind: RuleForgemark, LabelRu: "Неизлечимая шкура (5 Хаос.) для подчистки мусорного слота", CurrencyKey: "incurable_hide", SuccessProb: 0.85, MaxRetries: 1},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0. Покупка белых Образцовых 2-сокет перчаток (2–3 Хаоса)", DetailRu: "Стальные/Узорчатые/Командирские рукавицы, Изысканные перчатки, Наручи ур.82+. Точим 20× Деталью доспеха после Шага 1.", OrbsRu: []string{"Деталь доспеха"}},
						{TitleRu: "Шаг 1. Экономный проклик Т3 Превращением", DetailRu: "Жмём Т3 Совершенную сферу превращения (12–16 Возв.); при попадании в Т1 физ. или +2 ближ. боя — Т3 усиление, иначе Т2 (0.3 Возв.) + Т2 Сфера царей.", OrbsRu: []string{"Совершенная сфера превращения", "Большая сфера усиления", "Большая сфера царей"}, KeyStep: true},
						{TitleRu: "Шаг 2. Гарантированные 60% Ужаса без сноса префиксов", DetailRu: "Предзнаменование кристаллизации правши (5.5 Хаос.) + Сущность ужаса (1.3 Бож.) — сносит только суффикс-заглушку.", OrbsRu: []string{"Предзнаменование кристаллизации правши", "Сущность ужаса"}, KeyStep: true},
						{TitleRu: "Шаг 3. Древнее ребро + Неизлечимая шкура", DetailRu: "Некромантия + Отголоски + Древнее ребро (ловим +2 ближ. боя или 12–29 физ.), мусор правим Неизлечимой шкурой (5 Хаос.).", OrbsRu: []string{"Древнее ребро", "Предзнаменование отголосков Бездны", "Неизлечимая шкура"}},
					},
				},
			},
		},
		{
			ID:                  "boots_horror_2sock",
			SlotRu:              "Броня",
			NameRu:              "Образцовые 2-сокет Сапоги (Ужас): 35% Бега + 60%+ Резистов + Жизнь",
			BreakEvenHintRu:     "Стартовать с редких 2-сокет сапог с резистами (1–5 Хаосов) и доводить до 60%+ Рез. + Жизнь.",
			BasesRu:             "Сапоги верного, Клинковые ботинки, Тотемные/Монументальные/Загадочные поножи ур.82+",
			MetaArchetypesRu:    "84–95% всего ладдера • Всего 147 чистых лотов по Мгновенному выкупу",
			MetaDemandPct:       88.0,
			TargetSpecRu:        "2 гнезда + 35% скорости бега + 60% усиления гнёзд (Ужас) + 60%+ стих. резистов + Т1 Жизнь / Антифриз / 600+ Брони",
			ExitRuleRu:          "Без Жизни/Антифриза уходят за 10–18 Бож.; с Т1 Жизнью (+100+) или Невозможно заморозить — за 22–30 Бож.",
			DefaultWhiteBaseDiv: 0.55, // 7-8 Chaos IB!
			DefaultPrepBaseDiv:  0.22, // 1-5 Chaos rare 2-sock boots with 60%+ Res!
			WhiteBaseLabelRu:    "Белые Образцовые 2-сокет Сапоги ур.82+ (7–8 Хаосов МВ!)",
			PrepBaseLabelRu:     "Редкие 2-сокет Сапоги ур.82+ с 60%+ Рез. (1–5 Хаосов МВ)",
			DefaultSellFloorDiv: 13.0,
			DefaultSellHighDiv:  30.0,
			DefaultListingsIB:   147,
			WhiteBaseQuery: &TradeQuerySpec{
				LabelRu:    "Белые Образцовые 2-сокет Сапоги ур.82+",
				FilterHint: "Мгновенный выкуп | Сапоги | Обычные | Ур. 82+ | Гнёзд от 2",
				Query: map[string]any{
					"filters": map[string]any{
						"type_filters":      map[string]any{"filters": map[string]any{"category": map[string]any{"option": "armour.boots"}, "ilvl": map[string]any{"min": 82}, "rarity": map[string]any{"option": "normal"}}},
						"equipment_filters": map[string]any{"filters": map[string]any{"rune_sockets": map[string]any{"min": 2}}},
					},
				},
			},
			SellQuery: &TradeQuerySpec{
				LabelRu:    "Готовые 2-сокет Сапоги 35% Бега + Ужас + 60%+ Рез.",
				FilterHint: "Мгновенный выкуп | Сапоги | 2 гнезда | 35% бега | Усиление гнёзд от 50% | Сумм. стих. рез. от 60%",
				Query: map[string]any{
					"filters": map[string]any{
						"type_filters":      map[string]any{"filters": map[string]any{"category": map[string]any{"option": "armour.boots"}, "rarity": map[string]any{"option": "rare"}}},
						"equipment_filters": map[string]any{"filters": map[string]any{"rune_sockets": map[string]any{"min": 2}}},
					},
					"stats": []map[string]any{
						{"type": "and", "filters": []map[string]any{
							{"id": "explicit.stat_2250533757", "value": map[string]any{"min": 35}},
							{"id": "explicit.stat_2081918629", "value": map[string]any{"min": 50}},
							{"id": "pseudo.pseudo_total_elemental_resistance", "value": map[string]any{"min": 60}},
						}},
					},
				},
			},
			Variants: []StrategyVariant{
				{
					ID:           "boots_rare_res_base",
					NameRu:       "Редкие 2-сокет сапоги с 60%+ Рез. (1–5 Хаосов) → Истерия/Ребро → Ужас",
					SummaryRu:    "Обходит дорогие белые базы (7–8 Хаосов): стартуем с готовых редких 2-сокет сапог с резистами за 1–5 Хаосов!",
					BaseModeRu:   "Редкая 2-сокет база с 60%+ Рез. (1–5 Хаосов)",
					BaseQueryKey: "prepared",
					Ops: []SimOp{
						{Kind: RuleBuyPreparedBase, LabelRu: "Покупка редких 2-сокет сапог с 60%+ резистов (1–5 Хаосов)"},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20× Деталь доспеха", CurrencyKey: "scrap", Qty: 20},
						{Kind: RuleCrystalEssence, LabelRu: "Кристаллизация правши + Сущность ужаса (60% гнёзд)", CurrencyKey: "essence_horror", OmenKey: "omen_dex_crystal", Qty: 1, SuccessProb: 0.72, ExitValueDiv: 2.5, ExitProb: 0.5},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия левши + Отголоски + Древнее ребро (35% бега, CoE 30.5% за 6 вариантов)", CurrencyKey: "ancient_rib", OmenKey: "omen_sin_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.31, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 4.0, ExitProb: 0.65},
						{Kind: RuleForgemark, LabelRu: "Неизлечимая шкура (5 Хаос. — шанс на Невозможно заморозить!)", CurrencyKey: "incurable_hide", SuccessProb: 0.85, MaxRetries: 1},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0. Покупка редких 2-сокет сапог с 60%+ Рез. (1–5 Хаосов)", DetailRu: "Вместо белой базы за 7–8 Хаосов берём редкие 2-сокет сапоги ур.82+ уже с двумя Т1/Т2 резистами или расколотым Невозможно заморозить.", OrbsRu: []string{"Деталь доспеха"}, KeyStep: true},
						{TitleRu: "Шаг 1. Сущность ужаса под Кристаллизацией правши", DetailRu: "Держим 1 мусорный суффикс (или раскалываем резист Неизлечимой шкурой) → Кристаллизация правши + Сущность ужаса.", OrbsRu: []string{"Предзнаменование кристаллизации правши", "Сущность ужаса"}, KeyStep: true},
						{TitleRu: "Шаг 2. Добивка 35% бега или Т1 Жизни Древним ребром", DetailRu: "Предзнаменование некромантии левши + Отголоски Бездны + Древнее ребро → ловим 35% бега или +105..135 Жизни.", OrbsRu: []string{"Предзнаменование некромантии левши", "Предзнаменование отголосков Бездны", "Древнее ребро"}},
					},
				},
				{
					ID:           "boots_white_t3",
					NameRu:       "Белые Образцовые 2-сокет сапоги (7–8 Хаосов) + Т3 Превращение/Усиление",
					SummaryRu:    "Сравнение в симуляторе: белая база за 7–8 Хаосов резко повышает стоимость неудачных попыток на Шаге 1.",
					BaseModeRu:   "Белая Образцовая база (7–8 Хаосов МВ)",
					BaseQueryKey: "white",
					Ops: []SimOp{
						{Kind: RuleRollMagicBase, LabelRu: "Белая база (7–8 Хаосов) + Т3 Превращение/Усиление (CoE: 35% бега = 50% префиксов ур.70+!)", CurrencyKey: "perfect_transmute", AuxCurrencyKey: "perfect_aug", OmenKey: "greater_regal", SuccessProb: 0.35, MaxRetries: 12},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20× Деталь доспеха", CurrencyKey: "scrap", Qty: 20},
						{Kind: RuleCrystalEssence, LabelRu: "Кристаллизация правши + Сущность ужаса", CurrencyKey: "essence_horror", OmenKey: "omen_dex_crystal", Qty: 1, SuccessProb: 0.85},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия правши + Отголоски + Древнее ребро (резисты 60%+)", CurrencyKey: "ancient_rib", OmenKey: "omen_dex_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.45, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 4.0, ExitProb: 0.65},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Сравнение с белой базой за 7–8 Хаосов", DetailRu: "На белой базе за 0.55 Бож. обязательно жать Т3 Превращение + Т3 Усиление, но редкие базы с резистами за 1–5 Хаосов почти всегда выигрывают по EV.", OrbsRu: []string{"Совершенная сфера превращения", "Совершенная сфера усиления"}},
					},
				},
			},
		},
		{
			ID:                  "slipstrike_vest",
			SlotRu:              "Броня",
			NameRu:              "Нагрудник ловкача: 2800+ Уклонения + 21% Отражения",
			BreakEvenHintRu:     "Целиться в 3000+ Уклонения с 21%+ Отражения и Т1 резистом.",
			BasesRu:             "Нагрудник ловкача ур. 82+ (белая база 6–7 Возв. МВ)",
			MetaArchetypesRu:    "Диверсант / Снайпер / Мастер клинка через уклонение • Старт для банка 10–20 Бож.",
			MetaDemandPct:       15.0,
			TargetSpecRu:        "3 префикса уклонения (2830–3100+ Уклонения) + суффикс Отражение (21–25% от Уклонения) + резист",
			ExitRuleRu:          "Чистый 2800+ Уклонения + 21% Отражения продаётся по Мгновенному выкупу за 10–15 Бож. (418 лотов).",
			DefaultWhiteBaseDiv: 0.018, // 6-7 Ex IB!
			DefaultPrepBaseDiv:  0.5,
			WhiteBaseLabelRu:    "Белый Нагрудник ловкача ур.82+ (6–7 Возв. МВ)",
			PrepBaseLabelRu:     "Заготовка с Т1 уклонением (~0.5 Бож.)",
			DefaultSellFloorDiv: 10.0,
			DefaultSellHighDiv:  15.0,
			DefaultListingsIB:   418,
			WhiteBaseQuery: &TradeQuerySpec{
				LabelRu:    "Белый Нагрудник ловкача ур.82+",
				FilterHint: "Мгновенный выкуп | Нагрудник ловкача | Обычный | Ур. 82+",
				Query: map[string]any{
					"type": "Slipstrike Vest",
					"filters": map[string]any{
						"type_filters": map[string]any{"filters": map[string]any{"ilvl": map[string]any{"min": 82}, "rarity": map[string]any{"option": "normal"}}},
					},
				},
			},
			SellQuery: &TradeQuerySpec{
				LabelRu:    "Готовый Нагрудник ловкача 2800+ Уклонения + Отражение",
				FilterHint: "Мгновенный выкуп | Нагрудник ловкача | Редкий | Уклонение от 2800 | Отражение от 20%",
				Query: map[string]any{
					"type": "Slipstrike Vest",
					"filters": map[string]any{
						"type_filters":      map[string]any{"filters": map[string]any{"rarity": map[string]any{"option": "rare"}}},
						"equipment_filters": map[string]any{"filters": map[string]any{"ev": map[string]any{"min": 2800}}},
					},
					"stats": []map[string]any{
						{"type": "and", "filters": []map[string]any{{"id": "explicit.stat_3033371881", "value": map[string]any{"min": 20}}}},
					},
				},
			},
			Variants: []StrategyVariant{
				{
					ID:           "slipstrike_white_rib",
					NameRu:       "Белая база (6–7 Возв.) + Т3 Превращение + Древнее ребро + Неизлечимая шкура",
					SummaryRu:    "Минимальный порог входа (банк 10–15 Бож.): дешёвая белая база, очернение 3-го префикса уклонения и Неизлечимая шкура.",
					BaseModeRu:   "Белая база (6–7 Возв. МВ)",
					BaseQueryKey: "white",
					Ops: []SimOp{
						{Kind: RuleRollMagicBase, LabelRu: "Белая база (6–7 Возв.) + Т3 Превращение (CoE: 54.9% префиксов — Т1 уклонение!)", CurrencyKey: "perfect_transmute", AuxCurrencyKey: "greater_aug", OmenKey: "greater_regal", SuccessProb: 0.38, MaxRetries: 15},
						{Kind: RuleQualityAndCatalyst, LabelRu: "20× Деталь доспеха", CurrencyKey: "scrap", Qty: 20},
						{Kind: RuleAbyssDesecrate, LabelRu: "Некромантия левши + Отголоски + Древнее ребро (3-й префикс уклонения, CoE ~62%)", CurrencyKey: "ancient_rib", OmenKey: "omen_sin_necro", AuxCurrencyKey: "omen_echoes", SuccessProb: 0.62, MaxRetries: 1, UseLightReset: false, ExitValueDiv: 3.0, ExitProb: 0.55},
						{Kind: RuleForgemark, LabelRu: "Неизлечимая шкура (5 Хаос.) на суффиксы (Отражение / Рез.)", CurrencyKey: "incurable_hide", SuccessProb: 0.75, MaxRetries: 2},
					},
					StepsRu: []StrategyStepDesc{
						{TitleRu: "Шаг 0–1. Белый Нагрудник ловкача ур.82+ (6–7 Возв.)", DetailRu: "Пробиваем Т3 Совершенной сферой превращения (12–16 Возв.) до Т1 плоского или % уклонения → Т2 усиление + Т2 сфера царей.", OrbsRu: []string{"Совершенная сфера превращения", "Большая сфера усиления", "Большая сфера царей"}},
						{TitleRu: "Шаг 2. 3-й префикс уклонения Древним ребром", DetailRu: "Некромантия левши + Отголоски Бездны + Древнее ребро → добиваем 2830–3100+ Уклонения.", OrbsRu: []string{"Предзнаменование некромантии левши", "Предзнаменование отголосков Бездны", "Древнее ребро"}, KeyStep: true},
						{TitleRu: "Шаг 3. Отражение и резист Неизлечимой шкурой", DetailRu: "Ловим 21–25% Отражения через Возвышение правши + Большую сферу возвышения или Неизлечимую шкуру (5 Хаос.).", OrbsRu: []string{"Неизлечимая шкура", "Предзнаменование возвышения правши", "Большая сфера возвышения"}},
					},
				},
			},
		},
	}
	return append(core, extraMarketBlueprints()...)
}
