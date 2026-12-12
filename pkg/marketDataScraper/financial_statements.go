package marketDataScraper

import (
	"encoding/json"
	"errors"
	"fmt"
	"market_data_mcp_server/pkg/domain"
)

// scrapeFinancialStatementData returns one record per period, keyed by the
// payload's field ids. aliases fills a field the payload leaves empty from the
// first of its listed alternatives that has a value.
func scrapeFinancialStatementData(url string, aliases map[string][]string) ([]map[string]interface{}, error) {
	nodes, err := fetchSvelteNodes(url)
	if err != nil {
		return nil, err
	}
	page, err := svelteNode(nodes, 2)
	if err != nil {
		return nil, err
	}
	financialData := mapField(page, "financialData")
	if financialData == nil {
		return nil, errors.New("no financial data in response")
	}

	periods := len(sliceField(financialData, "datekey"))
	records := make([]map[string]interface{}, periods)
	for i := range records {
		records[i] = make(map[string]interface{}, len(financialData))
	}
	for field, raw := range financialData {
		values, ok := raw.([]interface{})
		if !ok {
			continue
		}
		for i := 0; i < periods && i < len(values); i++ {
			records[i][field] = values[i]
		}
	}

	for _, record := range records {
		applyStatementAliases(record, aliases)
	}
	return records, nil
}

func applyStatementAliases(record map[string]interface{}, aliases map[string][]string) {
	for field, alternatives := range aliases {
		if record[field] != nil {
			continue
		}
		for _, alt := range alternatives {
			if v := record[alt]; v != nil {
				record[field] = v
				break
			}
		}
	}
}

// Banks, REITs and utilities report on industry templates whose line items
// carry a suffix (liabilitiesBank, totalLiabilitiesRE, operatingIncomeUti).
// These map them onto the general template's fields, which would otherwise
// read zero for every company in those industries.
var balanceSheetAliases = map[string][]string{
	"liabilities":                {"liabilitiesBank", "totalLiabilitiesRE"},
	"accountsReceivable":         {"accountsReceivableUti"},
	"inventory":                  {"inventoryUti"},
	"othercurrent":               {"otherCurrentAssetsBank", "otherCurrentAssetsRE", "otherCurrentAssetsUti"},
	"investmentsnc":              {"longTermInvestmentsRE", "longTermInvestmentsUti"},
	"otherIntangibles":           {"otherIntanBank", "otherIntangiblesUti"},
	"othernoncurrent":            {"otherLongTermAssetsBank", "otherLongTermAssetsRE", "otherLongTermAssetsUti"},
	"accountsPayable":            {"accountsPayableBank", "accountsPayableRE", "accountsPayableUti"},
	"accruedExpenses":            {"accruedExpensesBank", "accruedExpensesRE", "accruedExpensesUti"},
	"debtc":                      {"shortTermDebtBank", "shortTermDebtUti"},
	"currentPortDebt":            {"currentPortDebtBank", "currentPortLongTermDebtRE", "currentPortLongTermDebtUti"},
	"otherCurrentLiabilities":    {"otherCurrentLiabilitiesBank", "otherCurrentLiabilitiesRE", "otherCurrentLiabilitiesUti"},
	"debtnc":                     {"longTermDebtBank", "longTermDebtRE", "longTermDebtUti"},
	"otherliabilitiesnoncurrent": {"otherLongTermLiabilitiesBank", "otherLongTermLiabilitiesRE", "otherLongTermLiabilitiesUti"},
	"otherEquity":                {"otherEquityBank", "otherEquityRE", "otherEquityUti"},
}

var incomeStatementAliases = map[string][]string{
	"revenue":           {"revenueBank", "revenueRE"},
	"sgna":              {"sgaBank", "sgnaRE"},
	"opex":              {"totalOperatingExpensesRE", "totalOperatingExpensesUti"},
	"opinc":             {"operatingIncomeRE", "operatingIncomeUti"},
	"interestExpense":   {"interestExpenseRE", "interestExpenseUti"},
	"otherNonOperating": {"otherNonOperatingUti"},
	"pretax":            {"ebtBank"},
	"depAmorEbitda":     {"depAmorRE", "depAmorUti"},
}

var cashFlowAliases = map[string][]string{
	"totalDepAmorCF":           {"totalDepAmorCFBank", "totalDepAmorCFUti"},
	"changeAR":                 {"changeAccountsReceivableRE"},
	"changeOtherNetOperAssets": {"changeOtherNetOperatingAssetsBank", "changeOtherNetOperAssetsRE"},
	"otheroperating":           {"otherOperatingActivitiesBank", "otherOperatingActivitiesRE"},
	"capex":                    {"capexUti"},
	"investInSecurities":       {"investInSecuritiesRE"},
	"otherinvesting":           {"otherInvestActSupplBank", "otherInvestingActivitiesRE", "otherInvestingActivitiesUti"},
	"netDebtIssued":            {"netDebtIssuedBank"},
	"commonRepurchased":        {"commonRepurchasedBank"},
	"preferredIssued":          {"preferredIssuedBank"},
	"preferredRepurchased":     {"preferredRepurchasedBank"},
	"otherfinancing":           {"otherFinancingActivitiesBank", "otherFinancingActivitiesRE"},
}

func scrapeBalanceSheets(symbol string) ([]domain.BalanceSheet, error) {
	url := fmt.Sprintf("https://stockanalysis.com/stocks/%s/financials/balance-sheet/__data.json?p=quarterly", symbol)
	balanceSheetData, err := scrapeFinancialStatementData(url, balanceSheetAliases)
	if err != nil {
		return []domain.BalanceSheet{}, err
	}

	balanceSheets := make([]domain.BalanceSheet, 0, len(balanceSheetData))
	for i := 0; i < len(balanceSheetData); i++ {
		record := balanceSheetData[i]
		// Marshal the map to JSON
		jsonData, err := json.Marshal(record)
		if err != nil {
			return []domain.BalanceSheet{}, err
		}
		// Unmarshal the JSON data into an instance of balanceSheet
		var balanceSheetRecord domain.BalanceSheet
		err = json.Unmarshal(jsonData, &balanceSheetRecord)
		if err != nil {
			return []domain.BalanceSheet{}, err
		}
		balanceSheets = append(balanceSheets, balanceSheetRecord)
	}
	return balanceSheets, nil
}

func scrapeCashFlows(symbol string) ([]domain.CashFlow, error) {
	url := fmt.Sprintf("https://stockanalysis.com/stocks/%s/financials/cash-flow-statement/__data.json?p=quarterly", symbol)
	cashFlowData, err := scrapeFinancialStatementData(url, cashFlowAliases)
	if err != nil {
		return []domain.CashFlow{}, err
	}

	cashFlows := make([]domain.CashFlow, 0, len(cashFlowData))
	for i := 0; i < len(cashFlowData); i++ {
		record := cashFlowData[i]
		// Marshal the map to JSON
		jsonData, err := json.Marshal(record)
		if err != nil {
			return []domain.CashFlow{}, err
		}
		// Unmarshal the JSON data into an instance of balanceSheet
		var cashFlowRecord domain.CashFlow
		err = json.Unmarshal(jsonData, &cashFlowRecord)
		if err != nil {
			return []domain.CashFlow{}, err
		}
		cashFlows = append(cashFlows, cashFlowRecord)
	}
	return cashFlows, nil
}

func scrapeIncomeStatements(symbol string) ([]domain.IncomeStatement, error) {
	// /financials/ now serves the "overview" statement, which carries no financialData
	url := fmt.Sprintf("https://stockanalysis.com/stocks/%s/financials/income-statement/__data.json?p=quarterly", symbol)
	incomeStatementData, err := scrapeFinancialStatementData(url, incomeStatementAliases)
	if err != nil {
		return []domain.IncomeStatement{}, err
	}

	incomeStatements := make([]domain.IncomeStatement, 0, len(incomeStatementData))
	for i := 0; i < len(incomeStatementData); i++ {
		record := incomeStatementData[i]
		// Marshal the map to JSON
		jsonData, err := json.Marshal(record)
		if err != nil {
			return []domain.IncomeStatement{}, err
		}
		// Unmarshal the JSON data into an instance of balanceSheet
		var incomeStatementRecord domain.IncomeStatement
		err = json.Unmarshal(jsonData, &incomeStatementRecord)
		if err != nil {
			return []domain.IncomeStatement{}, err
		}
		incomeStatements = append(incomeStatements, incomeStatementRecord)
	}
	return incomeStatements, nil
}

func scrapeFinancialRatios(symbol string) ([]domain.FinancialRatios, error) {
	url := fmt.Sprintf("https://stockanalysis.com/stocks/%s/financials/ratios/__data.json?p=quarterly", symbol)
	financialRatiosData, err := scrapeFinancialStatementData(url, nil)
	if err != nil {
		return []domain.FinancialRatios{}, err
	}

	financialRatios := make([]domain.FinancialRatios, 0, len(financialRatiosData))
	for i := 0; i < len(financialRatiosData); i++ {
		record := financialRatiosData[i]
		// Marshal the map to JSON
		jsonData, err := json.Marshal(record)
		if err != nil {
			return []domain.FinancialRatios{}, err
		}
		// Unmarshal the JSON data into an instance of balanceSheet
		var financialRatiosRecord domain.FinancialRatios
		err = json.Unmarshal(jsonData, &financialRatiosRecord)
		if err != nil {
			return []domain.FinancialRatios{}, err
		}
		financialRatios = append(financialRatios, financialRatiosRecord)
	}

	return financialRatios, nil
}
