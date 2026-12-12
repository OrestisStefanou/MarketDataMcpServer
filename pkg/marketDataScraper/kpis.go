package marketDataScraper

import (
	"fmt"
	"market_data_mcp_server/pkg/domain"
	"strconv"
	"strings"
)

func scrapeCompanyKpiMetrics(stockSymbol string) (domain.CompanyKpiMetrics, error) {
	url := fmt.Sprintf("%s/stocks/%s/financials/metrics/__data.json", stockAnalysisBaseUrl, strings.ToLower(stockSymbol))
	nodes, err := fetchSvelteNodes(url)
	if err != nil {
		return domain.CompanyKpiMetrics{}, err
	}
	page, err := svelteNode(nodes, 2)
	if err != nil {
		return domain.CompanyKpiMetrics{}, err
	}
	return parseCompanyKpiMetrics(stockSymbol, page)
}

func parseCompanyKpiMetrics(stockSymbol string, page map[string]interface{}) (domain.CompanyKpiMetrics, error) {
	financialData := mapField(page, "financialData")
	if financialData == nil {
		return domain.CompanyKpiMetrics{}, fmt.Errorf("no KPI metrics available for %s", stockSymbol)
	}
	datekeys := sliceField(financialData, "datekey")
	fiscalYears := sliceField(financialData, "fiscalYear")
	categoryNames := sliceField(financialData, "categoryNames")
	categories := mapField(financialData, "categories")
	if categories == nil {
		return domain.CompanyKpiMetrics{}, fmt.Errorf("unexpected payload: KPI metrics for %s have no categories", stockSymbol)
	}

	// "map" lists every metric in display order with its title and category.
	type metricDef struct{ id, title string }
	metricsByCategory := map[string][]metricDef{}
	for _, entry := range sliceField(page, "map") {
		m, ok := entry.(map[string]interface{})
		if !ok {
			continue
		}
		id, category := stringField(m, "id"), stringField(m, "category")
		if id == "" || category == "" {
			continue
		}
		title := stringField(m, "title")
		if title == "" {
			title = id
		}
		metricsByCategory[category] = append(metricsByCategory[category], metricDef{id, title})
	}

	// Column i of every metric is the period at fiscalYears[i]. The trailing
	// twelve months column carries the fiscal year it falls in, which would
	// pass a partial year off as a full one, so it is left out.
	years := make([]int, len(fiscalYears))
	for i, fy := range fiscalYears {
		if i < len(datekeys) && datekeys[i] == "TTM" {
			years[i] = -1
			continue
		}
		s, _ := fy.(string)
		year, err := strconv.Atoi(s)
		if err != nil {
			years[i] = -1
			continue
		}
		years[i] = year
	}

	kpiCategories := make([]domain.KpiCategory, 0, len(categoryNames))
	for _, rawName := range categoryNames {
		name, _ := rawName.(string)
		data := mapField(categories, name)
		if data == nil {
			continue
		}
		category := domain.KpiCategory{Name: name, Metrics: make([]domain.KpiMetric, 0)}
		for _, def := range metricsByCategory[name] {
			series, ok := data[def.id].([]interface{})
			if !ok {
				continue
			}
			values := make([]domain.KpiMetricValue, 0, len(series))
			for i, raw := range series {
				// nil is a period with no figure; "[PRO]" is paywalled.
				v, ok := raw.(float64)
				if !ok || i >= len(years) || years[i] < 0 {
					continue
				}
				values = append(values, domain.KpiMetricValue{Year: years[i], Value: v})
			}
			if len(values) == 0 {
				continue
			}
			category.Metrics = append(category.Metrics, domain.KpiMetric{Title: def.title, Values: values})
		}
		if len(category.Metrics) > 0 {
			kpiCategories = append(kpiCategories, category)
		}
	}

	metadata := map[string]any{}
	details := mapField(page, "details")
	for from, to := range map[string]string{
		"source":           "source",
		"lastTrailingDate": "lastUpdated",
		"fiscalYear":       "fiscalYearPeriod",
		"currency":         "currency",
	} {
		if v, ok := details[from]; ok && v != nil {
			metadata[to] = v
		}
	}

	return domain.CompanyKpiMetrics{
		StockSymbol:   strings.ToUpper(stockSymbol),
		KpiCategories: kpiCategories,
		Metadata:      metadata,
	}, nil
}
