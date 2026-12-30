package market

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/klawisha012/poe2-craft-profit/backend/internal/catalog"
)

// CurrencyQuote is a live price quote for one currency in Divine, Chaos, and Exalted Orbs.
type CurrencyQuote struct {
	Key          string    `json:"key"`
	RuName       string    `json:"ruName"`
	NinjaName    string    `json:"ninjaName"`
	CategoryRu   string    `json:"categoryRu"`
	TierLabel    string    `json:"tierLabel,omitempty"`
	MinModLevel  int       `json:"minModLevel,omitempty"`
	NoteRu       string    `json:"noteRu,omitempty"`
	DivinePrice  float64   `json:"divinePrice"`
	ChaosPrice   float64   `json:"chaosPrice"`
	ExaltedPrice float64   `json:"exaltedPrice"`
	VolumeDivHr  float64   `json:"volumeDivHr"`
	Change7dPct  float64   `json:"change7dPct"`
	Sparkline    []float64 `json:"sparkline,omitempty"`
	ImageURL     string    `json:"imageUrl,omitempty"`
	Source       string    `json:"source"` // "poe.ninja (live)" or "fallback"
}

// TradeFloorSnapshot holds verified Instant Buyout (securable + collapse=true) prices for one craft.
type TradeFloorSnapshot struct {
	CraftID       string    `json:"craftId"`
	WhiteBaseDiv  float64   `json:"whiteBaseDiv"`
	PrepBaseDiv   float64   `json:"prepBaseDiv"`
	SellFloorDiv  float64   `json:"sellFloorDiv"`
	SellHighDiv   float64   `json:"sellHighDiv"`
	ListingsIB    int       `json:"listingsIB"`
	Source        string    `json:"source"` // "trade2 (live IB)" | "snapshot (verified IB 30.12.2026)" | "manual"
	UpdatedAt     time.Time `json:"updatedAt"`
	LastError     string    `json:"lastError,omitempty"`
}

// MarketSnapshot aggregates live currency quotes, core ratios, leagues, and trade floors.
type MarketSnapshot struct {
	League          string                        `json:"league"`
	Leagues         []string                      `json:"leagues"`
	DivineToChaos   float64                       `json:"divineToChaos"`
	DivineToExalted float64                       `json:"divineToExalted"`
	ChaosToExalted  float64                       `json:"chaosToExalted"`
	UpdatedAt       time.Time                     `json:"updatedAt"`
	LiveConnected   bool                          `json:"liveConnected"`
	SourceNoteRu    string                        `json:"sourceNoteRu"`
	Currencies      []CurrencyQuote               `json:"currencies"`
	PriceMapDiv     map[string]float64            `json:"-"`
	TradeFloors     map[string]TradeFloorSnapshot `json:"tradeFloors"`
}

// Service manages cached live fetches from poe.ninja and optional Instant Buyout queries on pathofexile.com/api/trade2.
type Service struct {
	mu            sync.RWMutex
	httpClient    *http.Client
	defaultLeague string
	poesessid     string
	cache         map[string]*MarketSnapshot
	cacheTTL      time.Duration
	floors        map[string]TradeFloorSnapshot
}

func NewService(defaultLeague, poesessid string) *Service {
	if defaultLeague == "" {
		defaultLeague = "Conquerors of Wraeclast"
	}
	floors := make(map[string]TradeFloorSnapshot)
	now := time.Now()
	for _, bp := range catalog.Blueprints() {
		floors[bp.ID] = TradeFloorSnapshot{
			CraftID:      bp.ID,
			WhiteBaseDiv: bp.DefaultWhiteBaseDiv,
			PrepBaseDiv:  bp.DefaultPrepBaseDiv,
			SellFloorDiv: bp.DefaultSellFloorDiv,
			SellHighDiv:  bp.DefaultSellHighDiv,
			ListingsIB:   bp.DefaultListingsIB,
			Source:       "Верифицированный срез МВ (30.12.2026)",
			UpdatedAt:    now,
		}
	}
	return &Service{
		httpClient:    &http.Client{Timeout: 12 * time.Second},
		defaultLeague: defaultLeague,
		poesessid:     poesessid,
		cache:         make(map[string]*MarketSnapshot),
		cacheTTL:      5 * time.Minute,
		floors:        floors,
	}
}

func (s *Service) SetPOESESSID(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.poesessid = strings.TrimSpace(id)
}

func (s *Service) HasPOESESSID() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.poesessid != ""
}

func (s *Service) SetManualFloor(craftID string, whiteDiv, prepDiv, sellFloorDiv, sellHighDiv *float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fl, ok := s.floors[craftID]
	if !ok {
		return
	}
	if whiteDiv != nil && *whiteDiv >= 0 {
		fl.WhiteBaseDiv = *whiteDiv
	}
	if prepDiv != nil && *prepDiv >= 0 {
		fl.PrepBaseDiv = *prepDiv
	}
	if sellFloorDiv != nil && *sellFloorDiv > 0 {
		fl.SellFloorDiv = *sellFloorDiv
	}
	if sellHighDiv != nil && *sellHighDiv > 0 {
		fl.SellHighDiv = *sellHighDiv
	}
	fl.Source = "Ручная правка пользователя"
	fl.UpdatedAt = time.Now()
	s.floors[craftID] = fl
}

// GetSnapshot returns a cached or freshly fetched live market snapshot for the league.
func (s *Service) GetSnapshot(ctx context.Context, league string, forceRefresh bool) *MarketSnapshot {
	if strings.TrimSpace(league) == "" {
		league = s.defaultLeague
	}
	s.mu.RLock()
	cached, ok := s.cache[league]
	floorsCopy := s.copyFloorsLocked()
	s.mu.RUnlock()

	if ok && !forceRefresh && time.Since(cached.UpdatedAt) < s.cacheTTL {
		cp := *cached
		cp.TradeFloors = floorsCopy
		return &cp
	}

	snap := s.fetchFromPoeNinja(ctx, league)
	s.mu.Lock()
	snap.TradeFloors = s.copyFloorsLocked()
	s.cache[league] = snap
	s.mu.Unlock()
	return snap
}

func (s *Service) copyFloorsLocked() map[string]TradeFloorSnapshot {
	out := make(map[string]TradeFloorSnapshot, len(s.floors))
	for k, v := range s.floors {
		out[k] = v
	}
	return out
}

type ninjaIndexState struct {
	EconomyLeagues []struct {
		Name        string `json:"name"`
		DisplayName string `json:"displayName"`
		Indexed     bool   `json:"indexed"`
	} `json:"economyLeagues"`
}

type ninjaExchangeOverview struct {
	Core struct {
		Rates map[string]float64 `json:"rates"`
	} `json:"core"`
	Lines []struct {
		ID                 string  `json:"id"`
		PrimaryValue       float64 `json:"primaryValue"`
		VolumePrimaryValue float64 `json:"volumePrimaryValue"`
		Sparkline          struct {
			TotalChange float64   `json:"totalChange"`
			Data        []float64 `json:"data"`
		} `json:"sparkline"`
	} `json:"lines"`
	Items []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Image string `json:"image"`
	} `json:"items"`
}

func (s *Service) fetchFromPoeNinja(ctx context.Context, league string) *MarketSnapshot {
	leagues := []string{league}
	if idx, err := s.fetchLeagues(ctx); err == nil && len(idx) > 0 {
		leagues = idx
	}

	categories := []string{"Currency", "Ritual", "Essences", "Abyss", "Forgemarks", "Verisium", "Breach", "Runes"}

	type catResult struct {
		cat  string
		data *ninjaExchangeOverview
		err  error
	}
	resCh := make(chan catResult, len(categories))
	var wg sync.WaitGroup
	for _, cat := range categories {
		wg.Add(1)
		go func(c string) {
			defer wg.Done()
			d, err := s.fetchNinjaCategory(ctx, league, c)
			resCh <- catResult{cat: c, data: d, err: err}
		}(cat)
	}
	wg.Wait()
	close(resCh)

	type liveRec struct {
		divPrice  float64
		volDivHr  float64
		change7d  float64
		sparkline []float64
		image     string
	}
	byName := make(map[string]liveRec)
	divToChaos := 14.2
	divToEx := 380.0
	liveOK := 0

	for r := range resCh {
		if r.err != nil || r.data == nil {
			continue
		}
		liveOK++
		if r.cat == "Currency" {
			if c, ok := r.data.Core.Rates["chaos"]; ok && c > 0 {
				divToChaos = c
			}
			if e, ok := r.data.Core.Rates["exalted"]; ok && e > 0 {
				divToEx = e
			}
		}
		idToItem := make(map[string]struct{ name, img string }, len(r.data.Items))
		for _, it := range r.data.Items {
			idToItem[it.ID] = struct{ name, img string }{name: it.Name, img: it.Image}
		}
		for _, ln := range r.data.Lines {
			meta, ok := idToItem[ln.ID]
			if !ok {
				continue
			}
			byName[strings.ToLower(meta.name)] = liveRec{
				divPrice:  ln.PrimaryValue,
				volDivHr:  ln.VolumePrimaryValue,
				change7d:  ln.Sparkline.TotalChange,
				sparkline: ln.Sparkline.Data,
				image:     meta.img,
			}
		}
	}

	chaosToEx := divToEx / divToChaos
	priceMap := make(map[string]float64, len(catalog.Currencies))
	quotes := make([]CurrencyQuote, 0, len(catalog.Currencies))

	for _, def := range catalog.Currencies {
		divPrice := def.FallbackDiv
		src := "резервный срез"
		var vol, chg float64
		var spark []float64
		var img string

		if def.Key == "divine" {
			divPrice = 1.0
			if liveOK > 0 {
				src = "poe.ninja (онлайн)"
			}
		} else if def.Key == "chaos" && liveOK > 0 {
			divPrice = 1.0 / divToChaos
			src = "poe.ninja (онлайн)"
			if lr, ok := byName[strings.ToLower(def.NinjaName)]; ok {
				vol, chg, spark, img = lr.volDivHr, lr.change7d, lr.sparkline, lr.image
			}
		} else if def.Key == "exalted" && liveOK > 0 {
			divPrice = 1.0 / divToEx
			src = "poe.ninja (онлайн)"
			if lr, ok := byName[strings.ToLower(def.NinjaName)]; ok {
				vol, chg, spark, img = lr.volDivHr, lr.change7d, lr.sparkline, lr.image
			}
		} else if lr, ok := byName[strings.ToLower(def.NinjaName)]; ok && lr.divPrice > 0 {
			divPrice = lr.divPrice
			vol, chg, spark, img = lr.volDivHr, lr.change7d, lr.sparkline, lr.image
			src = "poe.ninja (онлайн)"
		}

		priceMap[def.Key] = divPrice
		quotes = append(quotes, CurrencyQuote{
			Key:          def.Key,
			RuName:       def.RuName,
			NinjaName:    def.NinjaName,
			CategoryRu:   def.CategoryRu,
			TierLabel:    def.TierLabel,
			MinModLevel:  def.MinModLevel,
			NoteRu:       def.NoteRu,
			DivinePrice:  divPrice,
			ChaosPrice:   divPrice * divToChaos,
			ExaltedPrice: divPrice * divToEx,
			VolumeDivHr:  vol,
			Change7dPct:  chg,
			Sparkline:    spark,
			ImageURL:     img,
			Source:       src,
		})
	}

	note := fmt.Sprintf("Живые курсы poe.ninja (%d/%d категорий биржи)", liveOK, len(categories))
	if liveOK == 0 {
		note = "Нет связи с poe.ninja — используется верифицированный срез от 30.12.2026"
	}

	return &MarketSnapshot{
		League:          league,
		Leagues:         leagues,
		DivineToChaos:   divToChaos,
		DivineToExalted: divToEx,
		ChaosToExalted:  chaosToEx,
		UpdatedAt:       time.Now(),
		LiveConnected:   liveOK > 0,
		SourceNoteRu:    note,
		Currencies:      quotes,
		PriceMapDiv:     priceMap,
	}
}

func (s *Service) fetchLeagues(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://poe.ninja/poe2/api/data/index-state", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "poe2-craft-profit/1.0")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("index-state status %d", resp.StatusCode)
	}
	var st ninjaIndexState
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		return nil, err
	}
	var out []string
	for _, l := range st.EconomyLeagues {
		if l.Indexed && l.Name != "" {
			out = append(out, l.Name)
		}
	}
	return out, nil
}

func (s *Service) fetchNinjaCategory(ctx context.Context, league, category string) (*ninjaExchangeOverview, error) {
	endpoint := fmt.Sprintf(
		"https://poe.ninja/poe2/api/economy/exchange/current/overview?league=%s&type=%s",
		url.QueryEscape(league),
		url.QueryEscape(category),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "poe2-craft-profit/1.0")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("poe.ninja %s status %d", category, resp.StatusCode)
	}
	var ov ninjaExchangeOverview
	if err := json.NewDecoder(resp.Body).Decode(&ov); err != nil {
		return nil, err
	}
	return &ov, nil
}

// RefreshTrade2Floor fetches live Instant Buyout (securable + collapse=true) floor prices for one craft from pathofexile.com/api/trade2.
func (s *Service) RefreshTrade2Floor(ctx context.Context, league, craftID string, snap *MarketSnapshot) (TradeFloorSnapshot, error) {
	var bp *catalog.CraftBlueprint
	for _, item := range catalog.Blueprints() {
		if item.ID == craftID {
			c := item
			bp = &c
			break
		}
	}
	if bp == nil {
		return TradeFloorSnapshot{}, fmt.Errorf("крафт %q не найден", craftID)
	}

	s.mu.RLock()
	cur := s.floors[craftID]
	sess := s.poesessid
	s.mu.RUnlock()

	if bp.SellQuery != nil {
		prices, total, err := s.queryTrade2Securable(ctx, league, bp.SellQuery.Query, sess, snap)
		if err != nil {
			cur.LastError = err.Error()
			return cur, err
		}
		if len(prices) > 0 {
			cur.SellFloorDiv = prices[0]
			if len(prices) >= 4 {
				cur.SellHighDiv = prices[len(prices)-1]
			}
			cur.ListingsIB = total
			cur.Source = "trade2 (живой Мгновенный выкуп)"
			cur.UpdatedAt = time.Now()
			cur.LastError = ""
		}
	}
	if bp.WhiteBaseQuery != nil {
		time.Sleep(1200 * time.Millisecond)
		if prices, _, err := s.queryTrade2Securable(ctx, league, bp.WhiteBaseQuery.Query, sess, snap); err == nil && len(prices) > 0 {
			cur.WhiteBaseDiv = prices[0]
		}
	}
	if bp.PrepBaseQuery != nil {
		time.Sleep(1200 * time.Millisecond)
		if prices, _, err := s.queryTrade2Securable(ctx, league, bp.PrepBaseQuery.Query, sess, snap); err == nil && len(prices) > 0 {
			cur.PrepBaseDiv = prices[0]
		}
	}

	s.mu.Lock()
	s.floors[craftID] = cur
	s.mu.Unlock()
	return cur, nil
}

func (s *Service) queryTrade2Securable(ctx context.Context, league string, queryObj map[string]any, sess string, snap *MarketSnapshot) ([]float64, int, error) {
	// Always enforce Instant Buyout ONLY (securable), Collapse by Account (true), and Corrupted=false.
	qCopy := make(map[string]any, len(queryObj)+2)
	for k, v := range queryObj {
		qCopy[k] = v
	}
	qCopy["status"] = map[string]any{"option": "securable"}

	filters := make(map[string]any)
	if existing, ok := queryObj["filters"].(map[string]any); ok {
		for k, v := range existing {
			filters[k] = v
		}
	}
	filters["misc_filters"] = map[string]any{"filters": map[string]any{"corrupted": map[string]any{"option": "false"}}}
	filters["trade_filters"] = map[string]any{"filters": map[string]any{"collapse": map[string]any{"option": "true"}}}
	qCopy["filters"] = filters

	payload := map[string]any{
		"query": qCopy,
		"sort":  map[string]any{"price": "asc"},
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, err
	}

	endpoint := "https://www.pathofexile.com/api/trade2/search/poe2/" + url.PathEscape(league)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "poe2-craft-profit/1.0 (+https://github.com/klawisha012/poe2-craft-profit)")
	if sess != "" {
		req.Header.Set("Cookie", "POESESSID="+sess)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("сеть trade2 недоступна: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
		return nil, 0, fmt.Errorf("trade2 требует авторизацию/Cloudflare (код %d) — укажите POESESSID в настройках или правьте минимум цены вручную", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		ra := resp.Header.Get("Retry-After")
		return nil, 0, fmt.Errorf("лимит запросов trade2 (429), повторите через %s сек", ra)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}
	var sr struct {
		ID     string   `json:"id"`
		Result []string `json:"result"`
		Total  int      `json:"total"`
	}
	if err := json.Unmarshal(raw, &sr); err != nil {
		return nil, 0, fmt.Errorf("не удалось разобрать ответ trade2 (вероятно Cloudflare-страница)")
	}
	if len(sr.Result) == 0 {
		return nil, sr.Total, nil
	}
	take := len(sr.Result)
	if take > 6 {
		take = 6
	}
	time.Sleep(850 * time.Millisecond)

	fetchURL := fmt.Sprintf("https://www.pathofexile.com/api/trade2/fetch/%s?query=%s&realm=poe2", strings.Join(sr.Result[:take], ","), url.QueryEscape(sr.ID))
	fReq, err := http.NewRequestWithContext(ctx, http.MethodGet, fetchURL, nil)
	if err != nil {
		return nil, sr.Total, err
	}
	fReq.Header.Set("Accept", "application/json")
	fReq.Header.Set("User-Agent", "poe2-craft-profit/1.0")
	if sess != "" {
		fReq.Header.Set("Cookie", "POESESSID="+sess)
	}
	fResp, err := s.httpClient.Do(fReq)
	if err != nil {
		return nil, sr.Total, err
	}
	defer fResp.Body.Close()

	var fr struct {
		Result []struct {
			Listing struct {
				Price *struct {
					Amount   float64 `json:"amount"`
					Currency string  `json:"currency"`
				} `json:"price"`
			} `json:"listing"`
		} `json:"result"`
	}
	if err := json.NewDecoder(fResp.Body).Decode(&fr); err != nil {
		return nil, sr.Total, err
	}

	prices := make([]float64, 0, len(fr.Result))
	for _, item := range fr.Result {
		if item.Listing.Price == nil {
			continue
		}
		divVal := convertPriceToDiv(item.Listing.Price.Amount, item.Listing.Price.Currency, snap)
		if divVal > 0 {
			prices = append(prices, divVal)
		}
	}
	return prices, sr.Total, nil
}

func convertPriceToDiv(amount float64, cur string, snap *MarketSnapshot) float64 {
	switch strings.ToLower(cur) {
	case "divine":
		return amount
	case "chaos":
		if snap != nil && snap.DivineToChaos > 0 {
			return amount / snap.DivineToChaos
		}
		return amount / 14.2
	case "exalted":
		if snap != nil && snap.DivineToExalted > 0 {
			return amount / snap.DivineToExalted
		}
		return amount / 380.0
	default:
		if v, err := strconv.ParseFloat(cur, 64); err == nil {
			return v
		}
		return 0
	}
}
