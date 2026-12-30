package sim

import (
	"fmt"
	"math"

	"github.com/klawisha012/poe2-craft-profit/backend/internal/catalog"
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
	StepNum      int           `json:"stepNum"`
	Kind         string        `json:"kind"` // "base" | "omen" | "orb" | "decision" | "finish"
	ActionRu     string        `json:"actionRu"`
	CurrencyKey  string        `json:"currencyKey,omitempty"`
	CurrencyRu   string        `json:"currencyRu"`
	QtyLabel     string        `json:"qtyLabel,omitempty"`
	UnitPriceDiv float64       `json:"unitPriceDiv,omitempty"`
	ImageURL     string        `json:"imageUrl,omitempty"`
	DetailRu     string        `json:"detailRu,omitempty"`
	ChancePct    float64       `json:"chancePct,omitempty"`
	OnSuccessRu  string        `json:"onSuccessRu,omitempty"`
	OnFailRu     string        `json:"onFailRu,omitempty"`
	FailKind     string        `json:"failKind,omitempty"` // "" | "loop" | "reset" | "exit" | "restart"
	ResetSteps   []FlowSubStep `json:"resetSteps,omitempty"`
	IsKey        bool          `json:"isKey,omitempty"`
}

func buildCraftFlow(
	v catalog.StrategyVariant,
	baseCostDiv float64,
	sellFloorDiv float64,
	targetSpecRu string,
	prices map[string]float64,
	images map[string]string,
	curDefs map[string]catalog.CurrencyDef,
) []FlowStep {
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

	steps := make([]FlowStep, 0, len(v.Ops)*2+2)
	add := func(st FlowStep) {
		st.StepNum = len(steps) + 1
		steps = append(steps, st)
	}

	for _, op := range v.Ops {
		switch op.Kind {
		case catalog.RuleBuyPreparedBase:
			add(FlowStep{
				Kind:         "base",
				ActionRu:     "Купить базу",
				CurrencyRu:   v.BaseModeRu,
				QtyLabel:     "1×",
				UnitPriceDiv: round3(baseCostDiv),
				DetailRu:     op.LabelRu,
			})

		case catalog.RuleRollMagicBase:
			p := clampProb(op.SuccessProb, 0.15)
			add(FlowStep{
				Kind:         "base",
				ActionRu:     "Купить белую базу",
				CurrencyRu:   v.BaseModeRu,
				QtyLabel:     "1×",
				UnitPriceDiv: round3(baseCostDiv),
				DetailRu:     "Обычная (белая) база нужного уровня предмета",
			})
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
				})
			}
			if op.AuxCurrencyKey != "" {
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
				})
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
				})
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
				})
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
				})
			}

		case catalog.RuleFracture:
			p := clampProb(op.SuccessProb, 0.25)
			failKind := "restart"
			failText := "Промах → новая база"
			if op.ExitValueDiv > 0 {
				failKind = "exit"
				failText = fmt.Sprintf("Промах → продать базу (~%.1f Бож.) и повторить", op.ExitValueDiv)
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
			})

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
			})

		case catalog.RuleForgemark:
			p := clampProb(op.SuccessProb, 0.65)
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
			if p < 0.99 {
				st.Kind = "decision"
				st.ChancePct = round1(p * 100)
				st.OnSuccessRu = "Удачный ролл / фиксация"
				if op.MaxRetries > 1 {
					st.OnFailRu = "Повторить кузнечную метку"
					st.FailKind = "loop"
				} else {
					st.OnFailRu = "Промах → сменить базу"
					st.FailKind = "restart"
				}
			}
			add(st)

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
				})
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
			add(st)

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
				})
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
				})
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
			if op.UseLightReset {
				resetKey := op.ResetOmenKey
				if resetKey == "" {
					resetKey = "omen_light"
				}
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
			add(st)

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
			if op.IsProtected {
				st.ChancePct = 100
				st.OnSuccessRu = "+5 защищён расколом → 100% +6"
			} else {
				keep := clampProb(op.KeepFraction, 0.80)
				st.Kind = "decision"
				st.ChancePct = round1(keep * 100)
				st.OnSuccessRu = "+5 сохранился → получен +6"
				st.OnFailRu = fmt.Sprintf("Промах (%.0f%%, снесло +5) → новая база", (1-keep)*100)
				st.FailKind = "restart"
			}
			add(st)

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
				})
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
				})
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
				})
				add(FlowStep{
					Kind:         "orb",
					ActionRu:     "Добить финальный слот",
					CurrencyKey:  "greater_exalt",
					CurrencyRu:   nameOf("greater_exalt"),
					QtyLabel:     "1×",
					UnitPriceDiv: round3(priceOf("greater_exalt")),
					ImageURL:     imgOf("greater_exalt"),
					DetailRu:     "Закрываем последний свободный слот",
				})
			}
		}
	}

	add(FlowStep{
		Kind:         "finish",
		ActionRu:     "Готовый предмет",
		CurrencyRu:   fmt.Sprintf("Продажа по МВ от %.1f Бож.", sellFloorDiv),
		UnitPriceDiv: round2(sellFloorDiv),
		DetailRu:     targetSpecRu,
	})

	return steps
}
