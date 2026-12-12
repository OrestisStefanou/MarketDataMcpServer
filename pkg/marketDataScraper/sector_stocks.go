package marketDataScraper

import (
	"fmt"
	"market_data_mcp_server/pkg/domain"
)

func scrapeSectorStocks(sector string) ([]domain.SectorStock, error) {
	nodes, err := fetchSvelteNodes(fmt.Sprintf("%s/stocks/sector/%s/__data.json", stockAnalysisBaseUrl, sector))
	if err != nil {
		return nil, err
	}
	page, err := svelteNode(nodes, 2)
	if err != nil {
		return nil, err
	}

	// The screener table is {columns: ["s", "n", "marketCap", ...], rows: [[...], ...]}.
	table := mapField(page, "data")
	columns := sliceField(table, "columns")
	rows := sliceField(table, "rows")
	if columns == nil || rows == nil {
		return nil, fmt.Errorf("unexpected payload: sector %q has no stock table", sector)
	}

	col := make(map[string]int, len(columns))
	for i, c := range columns {
		if name, ok := c.(string); ok {
			col[name] = i
		}
	}
	symbolCol, okSymbol := col["s"]
	nameCol, okName := col["n"]
	if !okSymbol || !okName {
		return nil, fmt.Errorf("unexpected payload: sector table lacks symbol or name column (columns %v)", columns)
	}
	marketCapCol, hasMarketCap := col["marketCap"]

	stocks := make([]domain.SectorStock, 0, len(rows))
	for _, r := range rows {
		row, ok := r.([]interface{})
		if !ok {
			continue
		}
		cell := func(i int) interface{} {
			if i < len(row) {
				return row[i]
			}
			return nil
		}
		symbol, _ := cell(symbolCol).(string)
		if symbol == "" {
			continue
		}
		name, _ := cell(nameCol).(string)
		var marketCap float64
		if hasMarketCap {
			if v, ok := cell(marketCapCol).(float64); ok {
				marketCap = float64(v)
			}
		}
		stocks = append(stocks, domain.SectorStock{
			Symbol:      symbol,
			CompanyName: name,
			MarketCap:   marketCap,
		})
	}
	return stocks, nil
}
