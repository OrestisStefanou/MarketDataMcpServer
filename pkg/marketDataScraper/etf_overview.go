package marketDataScraper

import (
	"fmt"
	"market_data_mcp_server/pkg/domain"
	"regexp"
	"strings"
)

func scrapeEtfOverview(symbol string) (domain.EtfOverview, error) {
	nodes, err := fetchSvelteNodes(fmt.Sprintf("%s/etf/%s/__data.json", stockAnalysisBaseUrl, strings.ToLower(symbol)))
	if err != nil {
		return domain.EtfOverview{}, err
	}
	page, err := svelteNode(nodes, 2)
	if err != nil {
		return domain.EtfOverview{}, err
	}

	performance := mapField(page, "performance")
	perf := func(key string) float64 {
		v, _ := floatField(performance, key)
		return v
	}
	var numberOfHoldings int32
	if v, ok := floatField(page, "holdings"); ok {
		numberOfHoldings = int32(v)
	}
	dps, dividendYield := splitDividend(stringField(page, "dividend"))

	etfOverview := domain.EtfOverview{
		Symbol:           symbol,
		Description:      stringField(page, "description"),
		Aum:              stringField(page, "aum"),
		ExpenseRatio:     stringField(page, "expenseRatio"),
		PeRatio:          stringField(page, "peRatio"),
		Dps:              dps,
		DividendYield:    dividendYield,
		PayoutRatio:      stringField(page, "payoutRatio"),
		OneMonthReturn:   perf("tr1m"),
		OneYearReturn:    perf("tr1y"),
		YearToDateReturn: perf("trYTD"),
		FiveYearReturn:   perf("cagr5y"),
		TenYearReturn:    perf("cagr10y"),
		InceptionReturn:  perf("cagrMAX"),
		Beta:             stringField(page, "beta"),
		NumberOfHoldings: numberOfHoldings,
		Website:          stringField(page, "etf_website"),
		TopHoldings:      make([]domain.EtfHolding, 0),
	}

	for _, h := range sliceField(mapField(page, "holdingsTable"), "holdings") {
		holding, ok := h.(map[string]interface{})
		if !ok {
			continue
		}
		etfOverview.TopHoldings = append(etfOverview.TopHoldings, domain.EtfHolding{
			// Holding symbols come back link-prefixed, e.g. "$LLY"
			Symbol: strings.TrimPrefix(stringField(holding, "s"), "$"),
			Name:   stringField(holding, "n"),
			Weight: stringField(holding, "as"),
		})
	}

	for _, r := range sliceField(page, "infoTable") {
		cells, ok := r.([]interface{})
		if !ok || len(cells) < 2 {
			continue
		}
		label, _ := cells[0].(string)
		value, _ := cells[1].(string)
		switch label {
		case "Asset Class":
			etfOverview.AssetClass = value
		case "Category":
			etfOverview.Category = value
		}
	}

	return etfOverview, nil
}

var dividendPattern = regexp.MustCompile(`^\s*(\S+)\s*\(([^)]+)\)\s*$`)

// splitDividend splits the page's combined "$7.43 (1.15%)" into the annual
// dividend per share and the yield. A fund that pays nothing shows "n/a".
func splitDividend(s string) (dps string, yield string) {
	if m := dividendPattern.FindStringSubmatch(s); m != nil {
		return m[1], m[2]
	}
	return "", ""
}
