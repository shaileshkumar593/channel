package query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"swallow-channel/Product/Order/Balance/balanceResponse"
)

// BalanceQueryByVendorID queries the PostgresSQL database for balance by vendor ID.
func BalanceQueryByVendorID(ctx context.Context, db *sql.DB, vendorID string) (*balanceResponse.DbBalanceResponse, error) {
	query := `
		SELECT rp.credit_limit_currency_id, rp.credit_limit_balance_amount, rc.name
		FROM res_partner rp
		INNER JOIN res_currency rc ON rc.id = rp.credit_limit_currency_id
		WHERE rp.ref = $1;
	`

	// Prepare the response structure
	var resp balanceResponse.DbBalanceResponse

	// Use QueryRowContext to fetch a single record
	err := db.QueryRowContext(ctx, query, vendorID).Scan(&resp.CurrencyID, &resp.Balance, &resp.CurrencyName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Handle case when no rows are found
			return nil, fmt.Errorf("no balance data found for vendor ID %s: %w", vendorID, err)
		}
		// Handle other errors
		return nil, fmt.Errorf("query execution failed: %w", err)
	}

	return &resp, nil
}
