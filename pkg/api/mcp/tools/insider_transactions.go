package tools

import (
	"context"
	"fmt"
	"market_data_mcp_server/pkg/domain"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

type GetInsiderTransactionsRequest struct {
	StockSymbol string `json:"stock_symbol" jsonschema_description:"Symbol of the stock to get data for"`
	Year        int    `json:"year" jsonschema_description:"Year of the insider transactions"`
}

type InsiderTransaction struct {
	TransactionDate       string  `json:"transaction_date"`
	Ticker                string  `json:"ticker"`
	Executive             string  `json:"executive"`
	ExecutiveTitle        string  `json:"executive_title"`
	SecurityType          string  `json:"security_type"`
	TransactionCode       string  `json:"transaction_code" jsonschema_description:"SEC Form 4 transaction code, e.g. P (purchase), S (sale), G (gift), F (shares withheld for tax), M (option exercise), A (grant)"`
	TransactionType       string  `json:"transaction_type" jsonschema_description:"Plain-language meaning of transaction_code. Only P and S are open-market trades"`
	AcquisitionOrDisposal string  `json:"acquisition_or_disposal" jsonschema_description:"A for acquired, D for disposed"`
	Shares                float64 `json:"shares"`
	SharePrice            float64 `json:"share_price" jsonschema_description:"Price per share. Zero for transactions with no price, such as gifts, grants and option exercises reported on the derivative table"`
}

type GetInsiderTransactionsResponse struct {
	Symbol              string               `json:"symbol" jsonschema_description:"Symbol of the stock"`
	Year                int                  `json:"year" jsonschema_description:"Year of the insider transactions"`
	InsiderTransactions []InsiderTransaction `json:"insider_transactions" jsonschema_description:"Insider transactions of the stock"`
	FilingsFound        int                  `json:"filings_found" jsonschema_description:"Number of Form 4 filings this company made in the requested year"`
	FilingsFetched      int                  `json:"filings_fetched" jsonschema_description:"Number of those filings actually read"`
	Truncated           bool                 `json:"truncated" jsonschema_description:"True when the year held more filings than a single request reads, so these transactions are only the most recent part of the year. Do not describe the year as quiet or complete when this is true."`
}

// InsiderTransactionsService takes the year because the underlying source stores one filing
// per transaction batch. Fetching a company's whole history to filter it here would mean
// hundreds of requests per call.
type InsiderTransactionsService interface {
	GetInsiderTransactions(symbol string, year int) (domain.InsiderTransactions, error)
}

type GetInsiderTransactionsTool struct {
	insiderTransactionsService InsiderTransactionsService
}

func NewGetInsiderTransactionsTool(insiderTransactionsService InsiderTransactionsService) (*GetInsiderTransactionsTool, error) {
	if insiderTransactionsService == nil {
		return nil, fmt.Errorf("insiderTransactionsService is required")
	}
	return &GetInsiderTransactionsTool{insiderTransactionsService: insiderTransactionsService}, nil
}

func (t *GetInsiderTransactionsTool) HandleGetInsiderTransactions(ctx context.Context, req mcp.CallToolRequest, args GetInsiderTransactionsRequest) (GetInsiderTransactionsResponse, error) {
	if args.StockSymbol == "" {
		return GetInsiderTransactionsResponse{}, fmt.Errorf("stock_symbol is required")
	}

	if args.Year == 0 {
		return GetInsiderTransactionsResponse{}, fmt.Errorf("year is required")
	}

	insiderTransactions, err := t.insiderTransactionsService.GetInsiderTransactions(args.StockSymbol, args.Year)
	if err != nil {
		return GetInsiderTransactionsResponse{}, err
	}

	// The service already scopes to the year. This is a safety net: a filing window has to
	// be slightly wider than the year itself, since a December transaction is often filed
	// in January.
	var filteredTransactions []domain.InsiderTransaction
	yearStr := fmt.Sprintf("%d", args.Year)
	for _, transaction := range insiderTransactions.Transactions {
		if strings.HasPrefix(transaction.TransactionDate, yearStr) {
			filteredTransactions = append(filteredTransactions, transaction)
		}
	}

	// Convert to InsiderTransaction
	insiderTransactionsResponse := make([]InsiderTransaction, 0)
	for _, transaction := range filteredTransactions {
		insiderTransactionsResponse = append(insiderTransactionsResponse, InsiderTransaction{
			TransactionDate:       transaction.TransactionDate,
			Ticker:                transaction.Ticker,
			Executive:             transaction.Executive,
			ExecutiveTitle:        transaction.ExecutiveTitle,
			SecurityType:          transaction.SecurityType,
			TransactionCode:       transaction.TransactionCode,
			TransactionType:       transaction.TransactionType,
			AcquisitionOrDisposal: transaction.AcquisitionOrDisposal,
			Shares:                transaction.Shares,
			SharePrice:            transaction.SharePrice,
		})
	}

	return GetInsiderTransactionsResponse{
		Symbol:              args.StockSymbol,
		Year:                args.Year,
		InsiderTransactions: insiderTransactionsResponse,
		Truncated:           insiderTransactions.Truncated,
		FilingsFound:        insiderTransactions.FilingsFound,
		FilingsFetched:      insiderTransactions.FilingsFetched,
	}, nil
}

func (t *GetInsiderTransactionsTool) GetTool() mcp.Tool {
	return mcp.NewTool("getInsiderTransactions",
		mcp.WithDescription("Get the insider transactions of the stock with the given symbol."),
		mcp.WithInputSchema[GetInsiderTransactionsRequest](),
		mcp.WithOutputSchema[GetInsiderTransactionsResponse](),
	)
}
