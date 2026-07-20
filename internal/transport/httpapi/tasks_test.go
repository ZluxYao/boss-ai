package httpapi

import (
	"net/url"
	"testing"

	domain "boss-ai/internal/domain/collection"
)

func TestBossSearchURLUsesNativeFiltersWithoutChangingKeyword(t *testing.T) {
	raw := bossSearchURL(domain.SearchPlan{Keyword: "golang", CityCode: "101280100", JobType: "internship", Experience: "应届生", Education: "本科"})
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	values := parsed.Query()
	if parsed.Path != "/web/geek/jobs" || values.Get("query") != "golang" {
		t.Fatalf("keyword or path was changed: %s", raw)
	}
	expected := map[string]string{"city": "101280100", "jobType": "1902", "experience": "102", "degree": "203"}
	for key, value := range expected {
		if values.Get(key) != value {
			t.Fatalf("%s = %q, expected %q in %s", key, values.Get(key), value, raw)
		}
	}
}
