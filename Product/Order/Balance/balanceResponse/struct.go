package balanceResponse

type SupplierBalanceResponse struct {
	Header Header `json:"header" binding:"required"`
	Body   string `json:"body"`
}

// Header represents the response header
type Header struct {
	ResultCode    string `json:"resultCode"`
	ResultMessage string `json:"resultMessage"`
}
type AccountBalanceInfo struct {
	VendorID                      int64    `json:"vendorId" binding:"required"`
	PrepaidAccountBalance         *float64 `json:"prepaidAccountBalance,omitempty"`         // Optional, only required for suppliers with a prepaid account
	PrepaidAccountBalanceCurrency string   `json:"prepaidAccountBalanceCurrency,omitempty"` // Optional, required when PrepaidAccountBalance has a value
	CreditAccountBalance          *float64 `json:"creditAccountBalance,omitempty"`          // Optional, only required for suppliers with a credit account
	CreditAccountBalanceCurrency  string   `json:"creditAccountBalanceCurrency,omitempty"`  // Optional, required when CreditAccountBalance has a value
}

type DbBalanceResponse struct {
	CurrencyID   int    `json:"currency_id"`
	Balance      string `json:"balance"`
	CurrencyName string `json:"currency_name"`
}
