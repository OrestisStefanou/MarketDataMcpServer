package domain

type StockProfile struct {
	Name        string
	Description string
	Country     string
	Founded     int
	IpoDate     string
	Industry    string
	Sector      string
	Ceo         string
}

type StockEstimation struct {
	Date          string
	Eps           float64
	EpsGrowth     float64
	FiscalQuarter string
	FiscalYear    string
	Revenue       float64
	RevenueGrowth float64
}

type StockTargetPrc struct {
	Average float64
	High    float64
	Low     float64
	Median  float64
}

type StockForecast struct {
	Estimations []StockEstimation
	TargetPrice StockTargetPrc
}

type Ticker struct {
	Symbol      string
	CompanyName string
}
