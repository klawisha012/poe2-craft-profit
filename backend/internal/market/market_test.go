package market

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/klawisha012/poe2-craft-profit/backend/internal/catalog"
)

func TestExtractFloorAndHighTrimsSingleOutlier(t *testing.T) {
	floor, high := extractFloorAndHigh([]float64{12.0, 1.0, 14.0, 20.0})
	if floor != 12.0 || high != 20.0 {
		t.Fatalf("expected trimmed floor=12 high=20, got floor=%v high=%v", floor, high)
	}
	floor2, high2 := extractFloorAndHigh([]float64{5.0, 8.0})
	if floor2 != 5.0 || high2 != 8.0 {
		t.Fatalf("expected untrimmed floor=5 high=8 for <3 prices, got %v %v", floor2, high2)
	}
}

func TestParseRateLimitMultiRuleAndActivePenalty(t *testing.T) {
	rules, pen := parseRateLimit("Ip", "5:10:60,15:60:300,30:300:1800", "3:10:0,9:60:0,30:300:1797")
	if len(rules) != 3 || rules[0].MaxHits != 5 || rules[0].CurHits != 3 || rules[2].MaxHits != 30 {
		t.Fatalf("unexpected parsed rules: %+v", rules)
	}
	if pen != 1797*time.Second {
		t.Fatalf("expected 1797s active penalty from 3rd state field, got %v", pen)
	}
	if sec := parseRetryAfterSeconds("", []byte(`{"error":{"message":"Rate limit exceeded; Please wait 1797 seconds before trying again."}}`)); sec != 1797 {
		t.Fatalf("expected 1797s from body, got %d", sec)
	}
	if sec := parseRetryAfterSeconds("42", nil); sec != 42 {
		t.Fatalf("expected 42s from header, got %d", sec)
	}
}

func TestBrowserSafeLimiterReservesHalfAndPersists(t *testing.T) {
	if got := browserSafeCap(5); got != 3 {
		t.Fatalf("expected safe cap 3 for max 5 (reserve 2 for browser), got %d", got)
	}
	if got := browserSafeCap(15); got != 10 {
		t.Fatalf("expected safe cap 10 for max 15, got %d", got)
	}
	if got := browserSafeCap(30); got != 20 {
		t.Fatalf("expected safe cap 20 for max 30, got %d", got)
	}

	stateFile := filepath.Join(t.TempDir(), "trade_ratelimit.json")
	lim := newTradeLimiter(stateFile)

	// Simulate GGG returning BOTH Account and Ip rules where browser already used 20/30 on Ip.
	hdr := http.Header{}
	hdr.Set("X-Rate-Limit-Rules", "Account,Ip")
	hdr.Set("X-Rate-Limit-Account", "10:10:60")
	hdr.Set("X-Rate-Limit-Account-State", "1:10:0")
	hdr.Set("X-Rate-Limit-Ip", "5:10:60,15:60:300,30:300:1800")
	hdr.Set("X-Rate-Limit-Ip-State", "1:10:0,2:60:0,20:300:0")
	lim.updateFromHeaders(hdr, true)

	if len(lim.searchRules) != 4 {
		t.Fatalf("expected both Account (1) and Ip (3) rules tracked together, got %d", len(lim.searchRules))
	}
	// Must fail fast (not burn user's browser quota) when maxWait is small.
	if err := lim.wait(context.Background(), true, 2*time.Second, nil); err == nil {
		t.Fatal("expected limiter to yield to browser when Ip state reached safe cap (20/30)")
	}

	// Verify external browser hits decay smoothly instead of freezing the scanner for the whole 300s window.
	r := lim.searchRules[3] // 30:300 with ExtraHits=20
	if rem := remainingExtraHits(r, r.StateAt.Add(150*time.Second)); rem != 10 {
		t.Fatalf("expected ExtraHits to decay from 20 to 10 halfway through 300s window, got %d", rem)
	}
	if rem := remainingExtraHits(r, r.StateAt.Add(301*time.Second)); rem != 0 {
		t.Fatalf("expected ExtraHits to expire to 0 after 300s, got %d", rem)
	}

	// Verify state persists across restarts.
	lim.setCooldown(120 * time.Second)
	lim2 := newTradeLimiter(stateFile)
	if lim2.getCooldown() == nil {
		t.Fatal("expected persisted cooldown to survive limiter restart")
	}
}

func TestBuildTrade2URLIncludesAllFilters(t *testing.T) {
	bp := catalog.Blueprints()[0]
	u := BuildTrade2URL("Conquerors of Wraeclast", bp.SellQuery)
	if !strings.HasPrefix(u, "https://www.pathofexile.com/trade2/search/poe2/Conquerors%20of%20Wraeclast?q=") {
		t.Fatalf("unexpected url prefix: %s", u)
	}
	parsed, err := url.Parse(u)
	if err != nil {
		t.Fatalf("url parse error: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(parsed.Query().Get("q")), &payload); err != nil {
		t.Fatalf("invalid q JSON: %v", err)
	}
	q := payload["query"].(map[string]any)
	status := q["status"].(map[string]any)
	if status["option"] != "securable" {
		t.Fatalf("expected securable status, got %v", status["option"])
	}
	filters := q["filters"].(map[string]any)
	if filters["trade_filters"] == nil || filters["misc_filters"] == nil {
		t.Fatalf("expected trade_filters and misc_filters in payload: %+v", filters)
	}
	if sortObj := payload["sort"].(map[string]any); sortObj["price"] != "asc" {
		t.Fatalf("expected sort price asc, got %v", sortObj)
	}
}
