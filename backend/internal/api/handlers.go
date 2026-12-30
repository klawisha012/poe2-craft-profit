package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/klawisha012/poe2-craft-profit/backend/internal/market"
	"github.com/klawisha012/poe2-craft-profit/backend/internal/sim"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	market *market.Service
}

func NewHandler(m *market.Service) *Handler {
	return &Handler{market: m}
}

type DashboardResponse struct {
	League          string                  `json:"league"`
	Leagues         []string                `json:"leagues"`
	DivineToChaos   float64                 `json:"divineToChaos"`
	DivineToExalted float64                 `json:"divineToExalted"`
	ChaosToExalted  float64                 `json:"chaosToExalted"`
	UpdatedAt       time.Time               `json:"updatedAt"`
	LiveConnected   bool                    `json:"liveConnected"`
	SourceNoteRu    string                  `json:"sourceNoteRu"`
	HasPOESESSID    bool                    `json:"hasPoeSessId"`
	Trials          int                     `json:"trials"`
	BankrollDiv     float64                 `json:"bankrollDiv"`
	SimDurationMs   int64                   `json:"simDurationMs"`
	ScanStatus      market.ScanStatus       `json:"scanStatus"`
	Crafts          []sim.CraftEvaluation   `json:"crafts"`
	MarketTraps     []sim.MarketTrap        `json:"marketTraps"`
	Currencies      []market.CurrencyQuote  `json:"currencies"`
}

func (h *Handler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

func (h *Handler) Dashboard(c echo.Context) error {
	league := c.QueryParam("league")
	trials, _ := strconv.Atoi(c.QueryParam("trials"))
	if trials <= 0 {
		trials = 4000
	}
	bankroll, _ := strconv.ParseFloat(c.QueryParam("bankroll"), 64)
	force := c.QueryParam("refresh") == "1"

	snap := h.market.GetSnapshot(c.Request().Context(), league, force)
	start := time.Now()
	crafts := sim.EvaluateAll(snap, trials, bankroll, 20261230)
	traps := sim.DeriveTraps(crafts, snap.DivineToChaos, snap.DivineToExalted)
	elapsed := time.Since(start).Milliseconds()

	return c.JSON(http.StatusOK, DashboardResponse{
		League:          snap.League,
		Leagues:         snap.Leagues,
		DivineToChaos:   snap.DivineToChaos,
		DivineToExalted: snap.DivineToExalted,
		ChaosToExalted:  snap.ChaosToExalted,
		UpdatedAt:       snap.UpdatedAt,
		LiveConnected:   snap.LiveConnected,
		SourceNoteRu:    snap.SourceNoteRu,
		HasPOESESSID:    h.market.HasPOESESSID(),
		Trials:          trials,
		BankrollDiv:     bankroll,
		SimDurationMs:   elapsed,
		ScanStatus:      h.market.GetScanStatus(),
		Crafts:          crafts,
		MarketTraps:     traps,
		Currencies:      snap.Currencies,
	})
}

type SimulateRequest struct {
	League            string             `json:"league"`
	Trials            int                `json:"trials"`
	BankrollDiv       float64            `json:"bankrollDiv"`
	Seed              uint64             `json:"seed"`
	CurrencyOverrides map[string]float64 `json:"currencyOverrides"`
	FloorOverrides    map[string]struct {
		WhiteBaseDiv *float64 `json:"whiteBaseDiv"`
		PrepBaseDiv  *float64 `json:"prepBaseDiv"`
		SellFloorDiv *float64 `json:"sellFloorDiv"`
		SellHighDiv  *float64 `json:"sellHighDiv"`
	} `json:"floorOverrides"`
	PersistFloors bool `json:"persistFloors"`
}

func (h *Handler) Simulate(c echo.Context) error {
	var req SimulateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "неверный формат JSON"})
	}
	if req.Trials <= 0 {
		req.Trials = 4000
	}
	if req.Seed == 0 {
		req.Seed = 20261230
	}

	snap := h.market.GetSnapshot(c.Request().Context(), req.League, false)
	// Clone price map & trade floors so request-scoped overrides never mutate cache unless PersistFloors=true.
	priceCopy := make(map[string]float64, len(snap.PriceMapDiv))
	for k, v := range snap.PriceMapDiv {
		priceCopy[k] = v
	}
	for k, v := range req.CurrencyOverrides {
		if v > 0 {
			priceCopy[k] = v
		}
	}
	floorCopy := make(map[string]market.TradeFloorSnapshot, len(snap.TradeFloors))
	for k, v := range snap.TradeFloors {
		floorCopy[k] = v
	}
	for id, ov := range req.FloorOverrides {
		if req.PersistFloors {
			h.market.SetManualFloor(id, ov.WhiteBaseDiv, ov.PrepBaseDiv, ov.SellFloorDiv, ov.SellHighDiv)
		}
		if fl, ok := floorCopy[id]; ok {
			if ov.WhiteBaseDiv != nil && *ov.WhiteBaseDiv >= 0 {
				fl.WhiteBaseDiv = *ov.WhiteBaseDiv
			}
			if ov.PrepBaseDiv != nil && *ov.PrepBaseDiv >= 0 {
				fl.PrepBaseDiv = *ov.PrepBaseDiv
			}
			if ov.SellFloorDiv != nil && *ov.SellFloorDiv > 0 {
				fl.SellFloorDiv = *ov.SellFloorDiv
			}
			if ov.SellHighDiv != nil && *ov.SellHighDiv > 0 {
				fl.SellHighDiv = *ov.SellHighDiv
			}
			fl.Source = "Ручная правка пользователя"
			fl.UpdatedAt = time.Now()
			floorCopy[id] = fl
		}
	}

	localSnap := *snap
	localSnap.PriceMapDiv = priceCopy
	localSnap.TradeFloors = floorCopy

	start := time.Now()
	crafts := sim.EvaluateAll(&localSnap, req.Trials, req.BankrollDiv, req.Seed)
	traps := sim.DeriveTraps(crafts, localSnap.DivineToChaos, localSnap.DivineToExalted)
	elapsed := time.Since(start).Milliseconds()

	return c.JSON(http.StatusOK, DashboardResponse{
		League:          localSnap.League,
		Leagues:         localSnap.Leagues,
		DivineToChaos:   localSnap.DivineToChaos,
		DivineToExalted: localSnap.DivineToExalted,
		ChaosToExalted:  localSnap.ChaosToExalted,
		UpdatedAt:       localSnap.UpdatedAt,
		LiveConnected:   localSnap.LiveConnected,
		SourceNoteRu:    localSnap.SourceNoteRu,
		HasPOESESSID:    h.market.HasPOESESSID(),
		Trials:          req.Trials,
		BankrollDiv:     req.BankrollDiv,
		SimDurationMs:   elapsed,
		ScanStatus:      h.market.GetScanStatus(),
		Crafts:          crafts,
		MarketTraps:     traps,
		Currencies:      localSnap.Currencies,
	})
}

func (h *Handler) RefreshMarket(c echo.Context) error {
	league := c.QueryParam("league")
	snap := h.market.GetSnapshot(c.Request().Context(), league, true)
	return c.JSON(http.StatusOK, map[string]any{
		"league":          snap.League,
		"liveConnected":   snap.LiveConnected,
		"sourceNoteRu":    snap.SourceNoteRu,
		"divineToChaos":   snap.DivineToChaos,
		"divineToExalted": snap.DivineToExalted,
		"updatedAt":       snap.UpdatedAt,
		"currencyCount":   len(snap.Currencies),
	})
}

type TradeRefreshRequest struct {
	League    string `json:"league"`
	CraftID   string `json:"craftId"`
	PoeSessID string `json:"poesessid"`
}

func (h *Handler) RefreshTrade(c echo.Context) error {
	var req TradeRefreshRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "неверный формат запроса"})
	}
	if req.PoeSessID != "" {
		h.market.SetPOESESSID(req.PoeSessID)
	}
	snap := h.market.GetSnapshot(c.Request().Context(), req.League, false)
	fl, err := h.market.RefreshTrade2Floor(c.Request().Context(), snap.League, req.CraftID, snap)
	if err != nil {
		return c.JSON(http.StatusBadGateway, map[string]any{
			"error": err.Error(),
			"floor": fl,
		})
	}
	return c.JSON(http.StatusOK, map[string]any{
		"floor": fl,
	})
}

type ConfigRequest struct {
	PoeSessID string `json:"poesessid"`
}

func (h *Handler) SaveConfig(c echo.Context) error {
	var req ConfigRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "неверный формат"})
	}
	h.market.SetPOESESSID(req.PoeSessID)
	return c.JSON(http.StatusOK, map[string]any{
		"hasPoeSessId": h.market.HasPOESESSID(),
	})
}

type ScanRequest struct {
	League string `json:"league"`
	Force  bool   `json:"force"`
}

func (h *Handler) StartScan(c echo.Context) error {
	var req ScanRequest
	_ = c.Bind(&req)
	if req.League == "" {
		req.League = c.QueryParam("league")
	}
	st := h.market.StartFullScan(req.League, req.Force)
	return c.JSON(http.StatusOK, st)
}

func (h *Handler) StopScan(c echo.Context) error {
	return c.JSON(http.StatusOK, h.market.StopScan())
}

func (h *Handler) ScanStatus(c echo.Context) error {
	return c.JSON(http.StatusOK, h.market.GetScanStatus())
}
