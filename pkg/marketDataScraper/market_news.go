package marketDataScraper

import (
	"fmt"
	"market_data_mcp_server/pkg/domain"
	"strings"
	"time"
	_ "time/tzdata" // stock news times are US Eastern; don't depend on the host's zoneinfo
)

const stockAnalysisBaseUrl = "https://stockanalysis.com"

func scrapeMarketNews() ([]domain.NewsArticle, error) {
	nodes, err := fetchSvelteNodes(stockAnalysisBaseUrl + "/news/__data.json")
	if err != nil {
		return nil, err
	}
	page, err := svelteNode(nodes, 1)
	if err != nil {
		return nil, err
	}
	items := sliceField(page, "data")
	if items == nil {
		return nil, fmt.Errorf("unexpected payload: market news has no 'data' list")
	}
	return parseNewsArticles(items), nil
}

func scrapeStockNews(symbol string) ([]domain.NewsArticle, error) {
	nodes, err := fetchSvelteNodes(fmt.Sprintf("%s/stocks/%s/__data.json", stockAnalysisBaseUrl, symbol))
	if err != nil {
		return nil, err
	}
	page, err := svelteNode(nodes, 2)
	if err != nil {
		return nil, err
	}
	items := sliceField(mapField(page, "news"), "data")
	if items == nil {
		return nil, fmt.Errorf("unexpected payload: no news list for %s", symbol)
	}
	return parseNewsArticles(items), nil
}

// parseNewsArticles reads every article that has at least a URL and a title.
// Image and summary are optional: some syndicated articles carry neither.
func parseNewsArticles(items []interface{}) []domain.NewsArticle {
	articles := make([]domain.NewsArticle, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		url := stringField(m, "url")
		title := stringField(m, "title")
		if url == "" || title == "" {
			continue
		}

		source := stringField(m, "source")
		switch {
		// stockanalysis.com's own articles are linked by path, and the general
		// feed puts the author's name in "source".
		case strings.HasPrefix(url, "/"):
			url = stockAnalysisBaseUrl + url
			source = "StockAnalysis"
		// Video items carry a bare YouTube video id.
		case stringField(m, "type") == "Video" && !strings.Contains(url, "/"):
			url = "https://www.youtube.com/watch?v=" + url
		case !strings.HasPrefix(url, "http"):
			continue
		}

		articles = append(articles, domain.NewsArticle{
			Url:    url,
			Image:  stringField(m, "img"),
			Title:  title,
			Text:   stringField(m, "text"),
			Source: source,
			Time:   normalizeNewsTime(stringField(m, "time")),
		})
	}
	return articles
}

var easternTime = mustLoadLocation("America/New_York")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// normalizeNewsTime returns RFC 3339. The general feed serves ISO timestamps
// while per-stock feeds serve "Dec 11, 2026, 11:03 AM EST"; a value in none of
// the known forms is returned unchanged.
func normalizeNewsTime(raw string) string {
	raw = strings.TrimSpace(raw)
	// Syndicated items sometimes keep their feed's RFC 1123 date.
	for _, layout := range []string{time.RFC3339, time.RFC1123Z, time.RFC1123} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	if t, err := time.ParseInLocation("Jan 2, 2006, 3:04 PM MST", raw, easternTime); err == nil {
		return t.UTC().Format(time.RFC3339)
	}
	return raw
}
