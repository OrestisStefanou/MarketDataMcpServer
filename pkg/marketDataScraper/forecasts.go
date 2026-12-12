package marketDataScraper

import (
	"fmt"
	"market_data_mcp_server/pkg/domain"
)

func scrapeStockForecast(symbol string) (domain.StockForecast, error) {
	nodes, err := fetchSvelteNodes(fmt.Sprintf("%s/stocks/%s/forecast/__data.json", stockAnalysisBaseUrl, symbol))
	if err != nil {
		return domain.StockForecast{}, err
	}
	page, err := svelteNode(nodes, 2)
	if err != nil {
		return domain.StockForecast{}, err
	}

	forecast := domain.StockForecast{
		Estimations: parseQuarterlyEstimates(mapField(mapField(mapField(page, "estimates"), "table"), "quarterly")),
	}

	targets := mapField(page, "targets")
	target := func(key string) float64 {
		v, _ := floatField(targets, key)
		return float64(v)
	}
	forecast.TargetPrice = domain.StockTargetPrc{
		Average: target("average"),
		High:    target("high"),
		Low:     target("low"),
		Median:  target("median"),
	}
	return forecast, nil
}

// parseQuarterlyEstimates reads the quarterly table, whose fields are parallel
// arrays indexed by period. Periods up to lastDate are reported results; the
// rest are analyst estimates, the furthest of them paywalled as "[PRO]".
func parseQuarterlyEstimates(table map[string]interface{}) []domain.StockEstimation {
	dates := sliceField(table, "dates")
	if len(dates) == 0 {
		return []domain.StockEstimation{}
	}
	firstEstimate := 0
	if last, ok := floatField(table, "lastDate"); ok {
		firstEstimate = int(last) + 1
	}

	// The EPS series is "eps" on GAAP-basis pages and "adjustedEps" on
	// normalized-basis ones.
	epsKey, epsGrowthKey := "eps", "epsGrowth"
	if sliceField(table, epsKey) == nil {
		epsKey, epsGrowthKey = "adjustedEps", "adjustedEpsGrowth"
	}

	at := func(key string, i int) (float64, bool) {
		series := sliceField(table, key)
		if i >= len(series) {
			return 0, false
		}
		v, ok := series[i].(float64)
		return v, ok
	}
	str := func(key string, i int) string {
		series := sliceField(table, key)
		if i >= len(series) {
			return ""
		}
		s, _ := series[i].(string)
		return s
	}

	estimations := make([]domain.StockEstimation, 0)
	for i := firstEstimate; i < len(dates); i++ {
		eps, hasEps := at(epsKey, i)
		revenue, hasRevenue := at("revenue", i)
		if !hasEps && !hasRevenue {
			continue
		}
		epsGrowth, _ := at(epsGrowthKey, i)
		revenueGrowth, _ := at("revenueGrowth", i)
		estimations = append(estimations, domain.StockEstimation{
			Date:          str("dates", i),
			Eps:           eps,
			EpsGrowth:     epsGrowth,
			FiscalQuarter: str("fiscalQuarter", i),
			FiscalYear:    str("fiscalYear", i),
			Revenue:       revenue,
			RevenueGrowth: revenueGrowth,
		})
	}
	return estimations
}
