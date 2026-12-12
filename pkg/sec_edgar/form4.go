package secedgar

import (
	"encoding/xml"
	"strconv"
	"strings"

	"market_data_mcp_server/pkg/domain"
)

// valueField wraps the <value> element Form 4 uses for almost every leaf, since each one
// can also carry a footnote reference alongside the value.
type valueField struct {
	Value string `xml:"value"`
}

type reportingOwner struct {
	Id struct {
		Name string `xml:"rptOwnerName"`
	} `xml:"reportingOwnerId"`
	Relationship struct {
		IsDirector        string `xml:"isDirector"`
		IsOfficer         string `xml:"isOfficer"`
		IsTenPercentOwner string `xml:"isTenPercentOwner"`
		IsOther           string `xml:"isOther"`
		OfficerTitle      string `xml:"officerTitle"`
	} `xml:"reportingOwnerRelationship"`
}

// form4Transaction covers both the non-derivative and derivative tables, which share the
// fields we care about.
type form4Transaction struct {
	SecurityTitle   valueField `xml:"securityTitle"`
	TransactionDate valueField `xml:"transactionDate"`
	Coding          struct {
		Code string `xml:"transactionCode"`
	} `xml:"transactionCoding"`
	Amounts struct {
		Shares               valueField `xml:"transactionShares"`
		PricePerShare        valueField `xml:"transactionPricePerShare"`
		AcquiredDisposedCode valueField `xml:"transactionAcquiredDisposedCode"`
	} `xml:"transactionAmounts"`
}

type ownershipDocument struct {
	XMLName xml.Name `xml:"ownershipDocument"`
	Issuer  struct {
		Name          string `xml:"issuerName"`
		TradingSymbol string `xml:"issuerTradingSymbol"`
	} `xml:"issuer"`
	ReportingOwners []reportingOwner `xml:"reportingOwner"`
	// Holdings (nonDerivativeHolding, derivativeHolding) are deliberately excluded: they
	// report a standing position rather than a transaction.
	NonDerivativeTransactions []form4Transaction `xml:"nonDerivativeTable>nonDerivativeTransaction"`
	DerivativeTransactions    []form4Transaction `xml:"derivativeTable>derivativeTransaction"`
}

// parseForm4 turns the raw XML of a single Form 4 filing into insider transactions.
func parseForm4(raw []byte) ([]domain.InsiderTransaction, error) {
	var document ownershipDocument
	if err := xml.Unmarshal(raw, &document); err != nil {
		return nil, err
	}

	executive, executiveTitle := ownerDetails(document.ReportingOwners)
	ticker := strings.TrimSpace(document.Issuer.TradingSymbol)

	all := append(document.NonDerivativeTransactions, document.DerivativeTransactions...)
	transactions := make([]domain.InsiderTransaction, 0, len(all))
	for _, transaction := range all {
		date := strings.TrimSpace(transaction.TransactionDate.Value)
		if date == "" {
			continue
		}

		code := strings.TrimSpace(transaction.Coding.Code)
		transactions = append(transactions, domain.InsiderTransaction{
			TransactionDate:       date,
			TransactionCode:       code,
			TransactionType:       transactionCodeDescriptions[code],
			Ticker:                ticker,
			Executive:             executive,
			ExecutiveTitle:        executiveTitle,
			SecurityType:          strings.TrimSpace(transaction.SecurityTitle.Value),
			AcquisitionOrDisposal: strings.TrimSpace(transaction.Amounts.AcquiredDisposedCode.Value),
			Shares:                parseFloat(transaction.Amounts.Shares.Value),
			SharePrice:            parseFloat(transaction.Amounts.PricePerShare.Value),
		})
	}

	return transactions, nil
}

// transactionCodeDescriptions spells out the SEC's Form 4 transaction codes. The
// acquired/disposed flag alone cannot tell an open-market sale (S) from a gift (G)
// or shares withheld for tax (F), which all report as a disposal.
var transactionCodeDescriptions = map[string]string{
	"P": "Open market or private purchase",
	"S": "Open market or private sale",
	"V": "Transaction voluntarily reported earlier than required",
	"A": "Grant or award from the company",
	"D": "Disposition to the company",
	"F": "Shares withheld to pay exercise price or tax",
	"I": "Discretionary transaction",
	"M": "Exercise or conversion of a derivative security",
	"C": "Conversion of a derivative security",
	"E": "Expiration of a short derivative position",
	"H": "Expiration or cancellation of a long derivative position",
	"O": "Exercise of an out-of-the-money derivative security",
	"X": "Exercise of an in-the-money or at-the-money derivative security",
	"G": "Gift",
	"L": "Small acquisition",
	"W": "Acquisition or disposition by will or the laws of descent and distribution",
	"Z": "Deposit into or withdrawal from a voting trust",
	"J": "Other acquisition or disposition",
	"K": "Equity swap or similar instrument",
	"U": "Disposition due to a tender of shares in a change of control",
}

// ownerDetails collapses the reporting owners into a single name and title. A Form 4 is
// usually filed by one person, but joint filings do happen.
func ownerDetails(owners []reportingOwner) (string, string) {
	names := make([]string, 0, len(owners))
	titles := make([]string, 0, len(owners))

	for _, owner := range owners {
		if name := strings.TrimSpace(owner.Id.Name); name != "" {
			names = append(names, name)
		}
		if title := ownerTitle(owner); title != "" {
			titles = append(titles, title)
		}
	}

	return strings.Join(names, ", "), strings.Join(titles, ", ")
}

// ownerTitle prefers the free-text officer title, falling back to the relationship flags so
// that directors and ten percent owners are still described.
func ownerTitle(owner reportingOwner) string {
	relationship := owner.Relationship

	if title := strings.TrimSpace(relationship.OfficerTitle); title != "" {
		return title
	}

	roles := make([]string, 0, 4)
	if isFlagSet(relationship.IsOfficer) {
		roles = append(roles, "Officer")
	}
	if isFlagSet(relationship.IsDirector) {
		roles = append(roles, "Director")
	}
	if isFlagSet(relationship.IsTenPercentOwner) {
		roles = append(roles, "10% Owner")
	}
	if isFlagSet(relationship.IsOther) {
		roles = append(roles, "Other")
	}

	return strings.Join(roles, ", ")
}

// isFlagSet handles the two spellings EDGAR uses for booleans.
func isFlagSet(value string) bool {
	value = strings.TrimSpace(value)
	return value == "1" || strings.EqualFold(value, "true")
}

// parseFloat returns 0 for the values Form 4 legitimately leaves blank, such as the price
// of a gifted or inherited share.
func parseFloat(value string) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0
	}
	return parsed
}
