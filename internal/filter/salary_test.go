package filter

import "testing"

func TestParseSalary(t *testing.T) {
	tests := []struct {
		input     string
		min, max  int
		months    int
		hasSalary bool
	}{
		{"15-25K", 15, 25, 0, true},
		{"15-25K·13薪", 15, 25, 13, true},
		{"20-40K·14薪", 20, 40, 14, true},
		{"面议", 0, 0, 0, false},
	}

	for _, tt := range tests {
		got := ParseSalary(tt.input)
		if !tt.hasSalary {
			if got.MinK != nil || got.MaxK != nil {
				t.Fatalf("ParseSalary(%q) should be unknown", tt.input)
			}
			continue
		}
		if got.MinK == nil || got.MaxK == nil || *got.MinK != tt.min || *got.MaxK != tt.max {
			t.Fatalf("ParseSalary(%q) = %#v", tt.input, got)
		}
		if tt.months > 0 && (got.Months == nil || *got.Months != tt.months) {
			t.Fatalf("ParseSalary(%q) months = %#v", tt.input, got.Months)
		}
	}
}

func TestParseCompensationAndPrivateDigits(t *testing.T) {
	daily := ParseCompensation("180-280元/天")
	if daily.Unit != "day_cny" || daily.Min == nil || *daily.Min != 180 || daily.Max == nil || *daily.Max != 280 {
		t.Fatalf("unexpected daily compensation: %#v", daily)
	}
	if got := NormalizeBossDigits("\uE031\uE035-\uE032\uE037K"); got != "15-27K" {
		t.Fatalf("private digits = %q", got)
	}
	if !ContainsPrivateDigits("\uE031\uE035-\uE032\uE037K") || ContainsPrivateDigits("15-27K") {
		t.Fatal("private digit detection failed")
	}
}

func TestEducationAliases(t *testing.T) {
	if NormalizeEducation("中专") != "中专/中技" || !MatchesEducation("中技", "中专/中技") {
		t.Fatal("secondary education aliases were not normalized")
	}
	if MatchesEducation("大专", "本科") {
		t.Fatal("education matching must be exact")
	}
}

func TestMatchesCompensationBounds(t *testing.T) {
	daily := ParseCompensation("180-280元/天")
	if MatchesCompensation(daily, "day_cny", 250, "lower_bound", false) {
		t.Fatal("180-280 should not satisfy a 250 lower-bound threshold")
	}
	if !MatchesCompensation(daily, "day_cny", 250, "upper_bound", false) {
		t.Fatal("180-280 should satisfy a 250 upper-bound threshold")
	}
}
