package market

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/klawisha012/poe2-craft-profit/backend/internal/catalog"
)

// CurrencyQuote is a live price quote for one currency/exchange item in Divine, Chaos, and Exalted Orbs.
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
	Source       string    `json:"source"`
	IsCoreCraft  bool      `json:"isCoreCraft,omitempty"`
}

// TradeFloorSnapshot holds Instant Buyout (securable + collapse=true) prices for one craft niche.
type TradeFloorSnapshot struct {
	CraftID      string    `json:"craftId"`
	League       string    `json:"league,omitempty"`
	WhiteBaseDiv float64   `json:"whiteBaseDiv"`
	PrepBaseDiv  float64   `json:"prepBaseDiv"`
	SellFloorDiv float64   `json:"sellFloorDiv"`
	SellHighDiv  float64   `json:"sellHighDiv"`
	ListingsIB   int       `json:"listingsIB"`
	IsLive       bool      `json:"isLive"`
	Source       string    `json:"source"`
	UpdatedAt    time.Time `json:"updatedAt"`
	LastError    string    `json:"lastError,omitempty"`
}

// ScanStatus reports live progress of the full-market Trade2 Instant Buyout scanner.
type ScanStatus struct {
	Running        bool       `json:"running"`
	League         string     `json:"league"`
	Total          int        `json:"total"`
	Scanned        int        `json:"scanned"`
	LiveCount      int        `json:"liveCount"`
	CurrentCraftID string     `json:"currentCraftId,omitempty"`
	CurrentCraftRu string     `json:"currentCraftRu,omitempty"`
	CooldownUntil  *time.Time `json:"cooldownUntil,omitempty"`
	LastError      string     `json:"lastError,omitempty"`
	StartedAt      *time.Time `json:"startedAt,omitempty"`
	UpdatedAt      time.Time  `json:"updatedAt"`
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

type rateRule struct {
	maxHits int
	period  time.Duration
	penalty time.Duration
	curHits int
	stateAt time.Time
}

type tradeLimiter struct {
	mu            sync.Mutex
	searchRules   []rateRule
	fetchRules    []rateRule
	searchHistory []time.Time
	fetchHistory  []time.Time
	lastSearch    time.Time
	lastFetch     time.Time
	cooldownUntil time.Time
}

func newTradeLimiter() *tradeLimiter {
	// Default conservative PoE 2 trade2 IP limits (updated dynamically from X-Rate-Limit-* headers).
	return &tradeLimiter{
		searchRules: []rateRule{
			{maxHits: 5, period: 10 * time.Second},
			{maxHits: 15, period: 60 * time.Second},
			{maxHits: 30, period: 300 * time.Second},
		},
		fetchRules: []rateRule{
			{maxHits: 12, period: 4 * time.Second},
			{maxHits: 16, period: 12 * time.Second},
			{maxHits: 50, period: 300 * time.Second},
		},
	}
}

func (l *tradeLimiter) wait(ctx context.Context, isSearch bool) error {
	for {
		l.mu.Lock()
		now := time.Now()
		var delay time.Duration

		if now.Before(l.cooldownUntil) {
			l.mu.Unlock()
			return fmt.Errorf("лимит GGG Trade2 активен до %s (осталось %d сек)",
				l.cooldownUntil.Format("15:04:05"), int(time.Until(l.cooldownUntil).Seconds())+1)
		}

		minGap := 1100 * time.Millisecond
		last := l.lastFetch
		rules := l.fetchRules
		hist := l.fetchHistory
		if isSearch {
			minGap = 2400 * time.Millisecond
			last = l.lastSearch
			rules = l.searchRules
			hist = l.searchHistory
		}

		if !last.IsZero() {
			if rem := minGap - now.Sub(last); rem > delay {
				delay = rem
			}
		}

		// Prune old history beyond 5 minutes and check every sliding window with a 1-hit safety margin.
		cutoff := now.Add(-6 * time.Minute)
		pruned := hist[:0]
		for _, ts := range hist {
			if ts.After(cutoff) {
				pruned = append(pruned, ts)
			}
		}
		if isSearch {
			l.searchHistory = pruned
		} else {
			l.fetchHistory = pruned
		}

		for _, r := range rules {
			if r.maxHits <= 1 || r.period <= 0 {
				continue
			}
			safeCap := r.maxHits - 1
			winStart := now.Add(-r.period)
			count := 0
			var oldest time.Time
			for _, ts := range pruned {
				if ts.After(winStart) {
					if count == 0 {
						oldest = ts
					}
					count++
				}
			}
			// Also factor server-reported state if recent.
			if !r.stateAt.IsZero() && now.Sub(r.stateAt) < r.period && r.curHits > count {
				count = r.curHits
				if oldest.IsZero() {
					oldest = r.stateAt
				}
			}
			if count >= safeCap {
				waitFor := r.period - now.Sub(oldest) + 500*time.Millisecond
				if waitFor > delay {
					delay = waitFor
				}
			}
		}

		if delay <= 0 {
			if isSearch {
				l.lastSearch = now
				l.searchHistory = append(l.searchHistory, now)
			} else {
				l.lastFetch = now
				l.fetchHistory = append(l.fetchHistory, now)
			}
			l.mu.Unlock()
			return nil
		}
		l.mu.Unlock()

		// Don't block single requests for multi-minute cooldowns; let scan loop pause gracefully.
		if delay > 90*time.Second {
			return fmt.Errorf("достигнут мягкий лимит окна Trade2, пауза ~%d сек", int(delay.Seconds()))
		}

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (l *tradeLimiter) updateFromHeaders(h http.Header, isSearch bool) {
	// Parse X-Rate-Limit-Ip / X-Rate-Limit-Account rules and current state.
	policy := h.Get("X-Rate-Limit-Ip")
	state := h.Get("X-Rate-Limit-Ip-State")
	if acct := h.Get("X-Rate-Limit-Account"); acct != "" {
		policy = acct
		state = h.Get("X-Rate-Limit-Account-State")
	}
	if policy == "" {
		return
	}
	parsed := parseRateLimit(policy, state)
	if len(parsed) == 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if isSearch {
		l.searchRules = parsed
	} else {
		l.fetchRules = parsed
	}
}

func (l *tradeLimiter) setCooldown(d time.Duration) time.Time {
	if d < 10*time.Second {
		d = 60 * time.Second
	}
	until := time.Now().Add(d)
	l.mu.Lock()
	if until.After(l.cooldownUntil) {
		l.cooldownUntil = until
	}
	out := l.cooldownUntil
	l.mu.Unlock()
	return out
}

func (l *tradeLimiter) getCooldown() *time.Time {
	l.mu.Lock()
	defer l.mu.Unlock()
	if time.Now().Before(l.cooldownUntil) {
		t := l.cooldownUntil
		return &t
	}
	return nil
}

func parseRateLimit(policy, state string) []rateRule {
	pParts := strings.Split(policy, ",")
	sParts := strings.Split(state, ",")
	now := time.Now()
	out := make([]rateRule, 0, len(pParts))
	for i, p := range pParts {
		f := strings.Split(strings.TrimSpace(p), ":")
		if len(f) < 2 {
			continue
		}
		maxH, err1 := strconv.Atoi(f[0])
		perS, err2 := strconv.Atoi(f[1])
		if err1 != nil || err2 != nil || maxH <= 0 || perS <= 0 {
			continue
		}
		var penS int
		if len(f) >= 3 {
			penS, _ = strconv.Atoi(f[2])
		}
		r := rateRule{
			maxHits: maxH,
			period:  time.Duration(perS) * time.Second,
			penalty: time.Duration(penS) * time.Second,
		}
		if i < len(sParts) {
			sf := strings.Split(strings.TrimSpace(sParts[i]), ":")
			if len(sf) >= 1 {
				if cur, err := strconv.Atoi(sf[0]); err == nil {
					r.curHits = cur
					r.stateAt = now
				}
			}
		}
		out = append(out, r)
	}
	return out
}

var waitSecRe = regexp.MustCompile(`wait\s+(\d+)\s+seconds`)

// Service manages cached live fetches from poe.ninja and rate-limit-safe Instant Buyout scans on pathofexile.com/api/trade2.
type Service struct {
	mu            sync.RWMutex
	httpClient    *http.Client
	defaultLeague string
	poesessid     string
	cache         map[string]*MarketSnapshot
	cacheTTL      time.Duration
	floors        map[string]TradeFloorSnapshot
	cachePath     string
	limiter       *tradeLimiter

	scanMu     sync.Mutex
	scanStatus ScanStatus
	scanCancel context.CancelFunc
}

func NewService(defaultLeague, poesessid string) *Service {
	if defaultLeague == "" {
		defaultLeague = "Conquerors of Wraeclast"
	}
	floors := make(map[string]TradeFloorSnapshot)
	now := time.Now()
	bps := catalog.Blueprints()
	for _, bp := range bps {
		floors[bp.ID] = TradeFloorSnapshot{
			CraftID:      bp.ID,
			League:       defaultLeague,
			WhiteBaseDiv: bp.DefaultWhiteBaseDiv,
			PrepBaseDiv:  bp.DefaultPrepBaseDiv,
			SellFloorDiv: bp.DefaultSellFloorDiv,
			SellHighDiv:  bp.DefaultSellHighDiv,
			ListingsIB:   bp.DefaultListingsIB,
			IsLive:       false,
			Source:       "Стартовая оценка (нажмите скан Trade2)",
			UpdatedAt:    now,
		}
	}

	s := &Service{
		httpClient:    &http.Client{Timeout: 15 * time.Second},
		defaultLeague: defaultLeague,
		poesessid:     strings.TrimSpace(poesessid),
		cache:         make(map[string]*MarketSnapshot),
		cacheTTL:      5 * time.Minute,
		floors:        floors,
		cachePath:     filepath.Join("data", "trade_cache.json"),
		limiter:       newTradeLimiter(),
		scanStatus: ScanStatus{
			League:    defaultLeague,
			Total:     len(bps),
			UpdatedAt: now,
		},
	}
	s.loadDiskCache()
	s.scanStatus.LiveCount = s.countLiveFloorsLocked()
	return s
}

func (s *Service) loadDiskCache() {
	raw, err := os.ReadFile(s.cachePath)
	if err != nil {
		return
	}
	var saved map[string]TradeFloorSnapshot
	if err := json.Unmarshal(raw, &saved); err != nil {
		return
	}
	for id, fl := range saved {
		if _, exists := s.floors[id]; !exists {
			continue
		}
		if fl.SellFloorDiv > 0 {
			s.floors[id] = fl
		}
	}
}

func (s *Service) saveDiskCacheLocked() {
	if err := os.MkdirAll(filepath.Dir(s.cachePath), 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(s.floors, "", "  ")
	if err != nil {
		return
	}
	tmp := s.cachePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err == nil {
		_ = os.Rename(tmp, s.cachePath)
	}
}

func (s *Service) countLiveFloorsLocked() int {
	n := 0
	for _, fl := range s.floors {
		if fl.IsLive {
			n++
		}
	}
	return n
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
	fl.IsLive = true
	fl.Source = "Ручная правка пользователя"
	fl.UpdatedAt = time.Now()
	s.floors[craftID] = fl
	s.saveDiskCacheLocked()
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

// GetScanStatus returns the current full-market Trade2 scan status.
func (s *Service) GetScanStatus() ScanStatus {
	s.scanMu.Lock()
	st := s.scanStatus
	s.scanMu.Unlock()

	s.mu.RLock()
	st.LiveCount = s.countLiveFloorsLocked()
	st.Total = len(s.floors)
	s.mu.RUnlock()
	st.CooldownUntil = s.limiter.getCooldown()
	return st
}

// StopScan cancels an in-progress full-market Trade2 scan if one is running.
func (s *Service) StopScan() ScanStatus {
	s.scanMu.Lock()
	if s.scanCancel != nil {
		s.scanCancel()
		s.scanCancel = nil
	}
	s.scanStatus.Running = false
	s.scanStatus.CurrentCraftID = ""
	s.scanStatus.CurrentCraftRu = ""
	s.scanStatus.UpdatedAt = time.Now()
	s.scanMu.Unlock()
	return s.GetScanStatus()
}

// StartFullScan launches an asynchronous rate-limit-safe Trade2 scan across all market niches.
// When force is false, niches already scanned live within 30 minutes are skipped to preserve GGG rate limits.
func (s *Service) StartFullScan(league string, force bool) ScanStatus {
	if strings.TrimSpace(league) == "" {
		league = s.defaultLeague
	}

	s.scanMu.Lock()
	if s.scanStatus.Running {
		s.scanMu.Unlock()
		return s.GetScanStatus()
	}

	if cd := s.limiter.getCooldown(); cd != nil {
		s.scanStatus.LastError = fmt.Sprintf("Лимит GGG Trade2 активен до %s", cd.Format("15:04:05"))
		s.scanStatus.UpdatedAt = time.Now()
		s.scanMu.Unlock()
		return s.GetScanStatus()
	}

	ctx, cancel := context.WithCancel(context.Background())
	now := time.Now()
	bps := catalog.Blueprints()
	s.scanCancel = cancel
	s.scanStatus = ScanStatus{
		Running:   true,
		League:    league,
		Total:     len(bps),
		Scanned:   0,
		StartedAt: &now,
		UpdatedAt: now,
	}
	s.scanMu.Unlock()

	go s.runFullScan(ctx, league, force, bps)
	return s.GetScanStatus()
}

func (s *Service) runFullScan(ctx context.Context, league string, force bool, bps []catalog.CraftBlueprint) {
	defer func() {
		s.scanMu.Lock()
		s.scanStatus.Running = false
		s.scanStatus.CurrentCraftID = ""
		s.scanStatus.CurrentCraftRu = ""
		s.scanStatus.UpdatedAt = time.Now()
		s.scanCancel = nil
		s.scanMu.Unlock()
	}()

	snap := s.GetSnapshot(ctx, league, false)
	freshTTL := 30 * time.Minute

	for i, bp := range bps {
		if ctx.Err() != nil {
			return
		}
		if bp.SellQuery == nil {
			continue
		}

		s.mu.RLock()
		cur := s.floors[bp.ID]
		sess := s.poesessid
		s.mu.RUnlock()

		// Skip fresh live entries on non-forced scans so we don't waste GGG's 30/5min quota.
		if !force && cur.IsLive && cur.League == league && time.Since(cur.UpdatedAt) < freshTTL {
			s.scanMu.Lock()
			s.scanStatus.Scanned = i + 1
			s.scanStatus.UpdatedAt = time.Now()
			s.scanMu.Unlock()
			continue
		}

		s.scanMu.Lock()
		s.scanStatus.CurrentCraftID = bp.ID
		s.scanStatus.CurrentCraftRu = bp.NameRu
		s.scanStatus.UpdatedAt = time.Now()
		s.scanMu.Unlock()

		prices, total, err := s.queryTrade2Securable(ctx, league, bp.SellQuery.Query, sess, snap)
		if err != nil {
			s.mu.Lock()
			cur.LastError = err.Error()
			s.floors[bp.ID] = cur
			s.mu.Unlock()

			s.scanMu.Lock()
			s.scanStatus.LastError = err.Error()
			s.scanStatus.UpdatedAt = time.Now()
			s.scanMu.Unlock()

			// Stop immediately on 429 cooldown or cancellation instead of hammering GGG API.
			if s.limiter.getCooldown() != nil || ctx.Err() != nil {
				return
			}
			continue
		}

		floorDiv, highDiv := extractFloorAndHigh(prices)
		if floorDiv > 0 {
			cur.SellFloorDiv = floorDiv
			cur.SellHighDiv = highDiv
		}
		cur.ListingsIB = total
		cur.League = league
		cur.IsLive = true
		cur.Source = "trade2 (живой МВ)"
		cur.UpdatedAt = time.Now()
		cur.LastError = ""

		s.mu.Lock()
		s.floors[bp.ID] = cur
		s.saveDiskCacheLocked()
		s.mu.Unlock()

		s.scanMu.Lock()
		s.scanStatus.Scanned = i + 1
		s.scanStatus.LastError = ""
		s.scanStatus.UpdatedAt = time.Now()
		s.scanMu.Unlock()
	}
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

	cats := catalog.AllExchangeCategories

	type catResult struct {
		cat  catalog.ExchangeCategory
		data *ninjaExchangeOverview
		err  error
	}
	resCh := make(chan catResult, len(cats))
	var wg sync.WaitGroup
	for _, cat := range cats {
		wg.Add(1)
		go func(c catalog.ExchangeCategory) {
			defer wg.Done()
			d, err := s.fetchNinjaCategory(ctx, league, c.NinjaCat)
			resCh <- catResult{cat: c, data: d, err: err}
		}(cat)
	}
	wg.Wait()
	close(resCh)

	type liveRec struct {
		id         string
		name       string
		categoryRu string
		divPrice   float64
		volDivHr   float64
		change7d   float64
		sparkline  []float64
		image      string
	}
	byName := make(map[string]liveRec, 700)
	divToChaos := 14.2
	divToEx := 380.0
	liveOK := 0

	for r := range resCh {
		if r.err != nil || r.data == nil {
			continue
		}
		liveOK++
		if r.cat.NinjaCat == "Currency" {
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
			if !ok || meta.name == "" {
				continue
			}
			byName[strings.ToLower(meta.name)] = liveRec{
				id:         ln.ID,
				name:       meta.name,
				categoryRu: r.cat.CategoryRu,
				divPrice:   ln.PrimaryValue,
				volDivHr:   ln.VolumePrimaryValue,
				change7d:   ln.Sparkline.TotalChange,
				sparkline:  ln.Sparkline.Data,
				image:      meta.img,
			}
		}
	}

	chaosToEx := divToEx / divToChaos
	priceMap := make(map[string]float64, len(catalog.Currencies))
	quotes := make([]CurrencyQuote, 0, len(byName)+len(catalog.Currencies))
	seenNames := make(map[string]bool, len(catalog.Currencies))

	// 1. Core localized crafting currencies (used by Monte Carlo simulator)
	for _, def := range catalog.Currencies {
		lowerName := strings.ToLower(def.NinjaName)
		seenNames[lowerName] = true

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
			if lr, ok := byName[lowerName]; ok {
				vol, chg, spark, img = lr.volDivHr, lr.change7d, lr.sparkline, lr.image
			}
		} else if def.Key == "exalted" && liveOK > 0 {
			divPrice = 1.0 / divToEx
			src = "poe.ninja (онлайн)"
			if lr, ok := byName[lowerName]; ok {
				vol, chg, spark, img = lr.volDivHr, lr.change7d, lr.sparkline, lr.image
			}
		} else if lr, ok := byName[lowerName]; ok && lr.divPrice > 0 {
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
			IsCoreCraft:  true,
		})
	}

	// 2. Append ALL remaining live PoE 2 exchange market items from poe.ninja (~600+ items total)
	extra := make([]CurrencyQuote, 0, len(byName))
	for lowerName, lr := range byName {
		if seenNames[lowerName] || lr.divPrice <= 0 {
			continue
		}
		extra = append(extra, CurrencyQuote{
			Key:          "ninja:" + lr.id,
			RuName:       lr.name,
			NinjaName:    lr.name,
			CategoryRu:   lr.categoryRu,
			DivinePrice:  lr.divPrice,
			ChaosPrice:   lr.divPrice * divToChaos,
			ExaltedPrice: lr.divPrice * divToEx,
			VolumeDivHr:  lr.volDivHr,
			Change7dPct:  lr.change7d,
			Sparkline:    lr.sparkline,
			ImageURL:     lr.image,
			Source:       "poe.ninja (онлайн)",
		})
	}
	sort.Slice(extra, func(i, j int) bool {
		return extra[i].DivinePrice > extra[j].DivinePrice
	})
	quotes = append(quotes, extra...)

	note := fmt.Sprintf("Живые курсы poe.ninja (%d/%d категорий, %d позиций биржи)", liveOK, len(cats), len(quotes))
	if liveOK == 0 {
		note = "Нет связи с poe.ninja — используется резервный срез валют"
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
		floorDiv, highDiv := extractFloorAndHigh(prices)
		if floorDiv > 0 {
			cur.SellFloorDiv = floorDiv
			cur.SellHighDiv = highDiv
		}
		cur.ListingsIB = total
		cur.League = league
		cur.IsLive = true
		cur.Source = "trade2 (живой МВ)"
		cur.UpdatedAt = time.Now()
		cur.LastError = ""
	}
	if bp.WhiteBaseQuery != nil {
		if prices, _, err := s.queryTrade2Securable(ctx, league, bp.WhiteBaseQuery.Query, sess, snap); err == nil && len(prices) > 0 {
			floorDiv, _ := extractFloorAndHigh(prices)
			if floorDiv > 0 {
				cur.WhiteBaseDiv = floorDiv
			}
		}
	}
	if bp.PrepBaseQuery != nil {
		if prices, _, err := s.queryTrade2Securable(ctx, league, bp.PrepBaseQuery.Query, sess, snap); err == nil && len(prices) > 0 {
			floorDiv, _ := extractFloorAndHigh(prices)
			if floorDiv > 0 {
				cur.PrepBaseDiv = floorDiv
			}
		}
	}

	s.mu.Lock()
	s.floors[craftID] = cur
	s.saveDiskCacheLocked()
	s.mu.Unlock()
	return cur, nil
}

// extractFloorAndHigh trims a single outlier listing when >=3 prices exist (guards against 1-item misprices).
func extractFloorAndHigh(prices []float64) (floorDiv, highDiv float64) {
	if len(prices) == 0 {
		return 0, 0
	}
	sorted := make([]float64, len(prices))
	copy(sorted, prices)
	sort.Float64s(sorted)
	floorDiv = sorted[0]
	if len(sorted) >= 3 {
		floorDiv = sorted[1]
	}
	highDiv = sorted[len(sorted)-1]
	if highDiv < floorDiv {
		highDiv = floorDiv
	}
	return floorDiv, highDiv
}

// BuildTrade2Payload wraps a catalog query with Instant Buyout (securable), Collapse by Account, Corrupted=false, and price ascending sort.
func BuildTrade2Payload(queryObj map[string]any) map[string]any {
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

	return map[string]any{
		"query": qCopy,
		"sort":  map[string]any{"price": "asc"},
	}
}

// BuildTrade2URL returns a direct pathofexile.com/trade2 search URL with all filters pre-enabled via ?q=.
func BuildTrade2URL(league string, spec *catalog.TradeQuerySpec) string {
	if spec == nil || len(spec.Query) == 0 {
		return ""
	}
	if strings.TrimSpace(league) == "" {
		league = "Conquerors of Wraeclast"
	}
	raw, err := json.Marshal(BuildTrade2Payload(spec.Query))
	if err != nil {
		return ""
	}
	return "https://www.pathofexile.com/trade2/search/poe2/" + url.PathEscape(league) + "?q=" + url.QueryEscape(string(raw))
}

func (s *Service) queryTrade2Securable(ctx context.Context, league string, queryObj map[string]any, sess string, snap *MarketSnapshot) ([]float64, int, error) {
	if err := s.limiter.wait(ctx, true); err != nil {
		return nil, 0, err
	}

	bodyBytes, err := json.Marshal(BuildTrade2Payload(queryObj))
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
	s.limiter.updateFromHeaders(resp.Header, true)

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
		return nil, 0, fmt.Errorf("trade2 требует авторизацию/Cloudflare (код %d) — укажите POESESSID в настройках", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		waitSec := parseRetryAfterSeconds(resp.Header.Get("Retry-After"), raw)
		until := s.limiter.setCooldown(time.Duration(waitSec) * time.Second)
		return nil, 0, fmt.Errorf("лимит GGG Trade2 (429): пауза %d сек (до %s)", waitSec, until.Format("15:04:05"))
	}
	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("trade2 вернул код %d", resp.StatusCode)
	}

	var sr struct {
		ID     string   `json:"id"`
		Result []string `json:"result"`
		Total  int      `json:"total"`
	}
	if err := json.Unmarshal(raw, &sr); err != nil {
		return nil, 0, fmt.Errorf("не удалось разобрать ответ trade2")
	}
	if len(sr.Result) == 0 {
		return nil, sr.Total, nil
	}

	if err := s.limiter.wait(ctx, false); err != nil {
		return nil, sr.Total, err
	}

	take := len(sr.Result)
	if take > 6 {
		take = 6
	}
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
	s.limiter.updateFromHeaders(fResp.Header, false)

	fRaw, err := io.ReadAll(fResp.Body)
	if err != nil {
		return nil, sr.Total, err
	}
	if fResp.StatusCode == http.StatusTooManyRequests {
		waitSec := parseRetryAfterSeconds(fResp.Header.Get("Retry-After"), fRaw)
		until := s.limiter.setCooldown(time.Duration(waitSec) * time.Second)
		return nil, sr.Total, fmt.Errorf("лимит GGG Trade2 fetch (429): пауза %d сек (до %s)", waitSec, until.Format("15:04:05"))
	}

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
	if err := json.Unmarshal(fRaw, &fr); err != nil {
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

func parseRetryAfterSeconds(header string, body []byte) int {
	if n, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && n > 0 {
		return n
	}
	if m := waitSecRe.FindSubmatch(body); len(m) == 2 {
		if n, err := strconv.Atoi(string(m[1])); err == nil && n > 0 {
			return n
		}
	}
	return 60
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
