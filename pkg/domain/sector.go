package domain

type Sector struct {
	Name             string
	UrlName          string
	NumberOfStocks   int
	MarketCap        float64
	DividendYieldPct float64
	PeRatio          float64
	ProfitMarginPct  float64
	OneYearChangePct float64
}

type SectorStock struct {
	Symbol      string
	CompanyName string
	MarketCap   float64
}
