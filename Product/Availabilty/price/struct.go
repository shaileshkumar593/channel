package price

type PriceBody struct {
	SequenceId       string      `json:"sequenceId" validate:"required"` // channel's Batch Number
	OtaOptionId      int         `json:"otaOptionId,omitempty"`          // Trip resource ID (optional if SupplierOptionId is provided)
	SupplierOptionId string      `json:"supplierOptionId,omitempty"`     // channel PLU (optional if OtaOptionId is provided)
	DateType         string      `json:"dateType" validate:"required"`   // Date Type DATE_REQUIRED or DATE_NOT_REQUIRED
	Prices           []PriceNode `json:"prices" validate:"required"`     // Price node array
}

// PriceNode represents the price details
type PriceNode struct {
	Date      string  `json:"date,omitempty"`      // Date in yyyy-MM-dd format (required when DateType is DATE_REQUIRED)
	SalePrice float64 `json:"salePrice,omitempty"` // Offer price
	CostPrice float64 `json:"costPrice,omitempty"` // Settlement price
}
