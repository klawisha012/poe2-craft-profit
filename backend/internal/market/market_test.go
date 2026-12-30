package market

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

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

func TestParseRateLimitAndRetryAfter(t *testing.T) {
	rules := parseRateLimit("5:10:60,15:60:300,30:300:1800", "3:10:0,9:60:0,10:300:0")
	if len(rules) != 3 || rules[0].maxHits != 5 || rules[0].curHits != 3 || rules[2].maxHits != 30 {
		t.Fatalf("unexpected parsed rules: %+v", rules)
	}
	if sec := parseRetryAfterSeconds("", []byte(`{"error":{"message":"Rate limit exceeded; Please wait 1797 seconds before trying again."}}`)); sec != 1797 {
		t.Fatalf("expected 1797s from body, got %d", sec)
	}
	if sec := parseRetryAfterSeconds("42", nil); sec != 42 {
		t.Fatalf("expected 42s from header, got %d", sec)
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
