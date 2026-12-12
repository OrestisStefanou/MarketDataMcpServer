package marketDataScraper

import (
	"fmt"
	"html"
	"market_data_mcp_server/pkg/domain"
	"regexp"
	"strings"
)

func scrapeStockProfile(symbol string) (domain.StockProfile, error) {
	nodes, err := fetchSvelteNodes(fmt.Sprintf("%s/stocks/%s/company/__data.json", stockAnalysisBaseUrl, symbol))
	if err != nil {
		return domain.StockProfile{}, err
	}
	page, err := svelteNode(nodes, 2)
	if err != nil {
		return domain.StockProfile{}, err
	}
	profile := mapField(page, "profile")
	if profile == nil {
		return domain.StockProfile{}, fmt.Errorf("unexpected payload: no company profile for %s", symbol)
	}

	// The company name lives in the shared stock header, node 1.
	var name string
	if header, err := svelteNode(nodes, 1); err == nil {
		info := mapField(header, "info")
		name = stringField(info, "nameFull")
		if name == "" {
			name = stringField(info, "name")
		}
	}

	var founded int
	if v, ok := floatField(profile, "founded"); ok {
		founded = int(v)
	}

	return domain.StockProfile{
		Name:        name,
		Description: htmlToText(stringField(page, "description")),
		Country:     stringField(profile, "country"),
		Founded:     founded,
		IpoDate:     stringField(profile, "ipoDate"),
		Industry:    stringField(mapField(profile, "industry"), "value"),
		Sector:      stringField(mapField(profile, "sector"), "value"),
		Ceo:         stringField(profile, "ceo"),
	}, nil
}

var (
	paragraphBreak = regexp.MustCompile(`(?i)</p>\s*<p[^>]*>|<br\s*/?>`)
	htmlTag        = regexp.MustCompile(`<[^>]*>`)
)

// htmlToText turns the profile's paragraph markup into plain text, keeping a
// blank line between paragraphs.
func htmlToText(s string) string {
	s = paragraphBreak.ReplaceAllString(s, "\n\n")
	s = htmlTag.ReplaceAllString(s, "")
	return strings.TrimSpace(html.UnescapeString(s))
}
