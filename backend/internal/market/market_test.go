package market

import "testing"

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
