package marketDataScraper

import "testing"

func TestNormalizeNewsTime(t *testing.T) {
	cases := map[string]string{
		"2026-12-12T10:00:38.000Z":        "2026-12-12T10:00:38Z",
		"Dec 11, 2026, 11:03 AM EST":      "2026-12-11T16:03:00Z",
		"Jul 1, 2026, 9:30 AM EDT":        "2026-07-01T13:30:00Z",
		"Wed, 09 Dec 2026 12:17:02 -0500": "2026-12-09T17:17:02Z",
		"not a date":                      "not a date",
	}
	for raw, want := range cases {
		if got := normalizeNewsTime(raw); got != want {
			t.Errorf("normalizeNewsTime(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestParseNewsArticlesNormalisesLinks(t *testing.T) {
	items := []interface{}{
		map[string]interface{}{"url": "/news/some-story/", "title": "Own story", "source": "Kris Gunnars"},
		map[string]interface{}{"url": "JQBUv2zvEIU", "title": "A video", "source": "Bloomberg", "type": "Video"},
		map[string]interface{}{"url": "https://example.com/a", "title": "No image", "source": "Reuters"},
		map[string]interface{}{"url": "garbage", "title": "Unlinkable"},
		map[string]interface{}{"title": "No url"},
	}
	articles := parseNewsArticles(items)
	if len(articles) != 3 {
		t.Fatalf("got %d articles, want 3: %+v", len(articles), articles)
	}
	if articles[0].Url != "https://stockanalysis.com/news/some-story/" || articles[0].Source != "StockAnalysis" {
		t.Errorf("own story: got %q from %q", articles[0].Url, articles[0].Source)
	}
	if articles[1].Url != "https://www.youtube.com/watch?v=JQBUv2zvEIU" {
		t.Errorf("video: got %q", articles[1].Url)
	}
	if articles[2].Image != "" {
		t.Errorf("missing image should be empty, got %q", articles[2].Image)
	}
}
