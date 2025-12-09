package ProductResponse

// ProductInquiryResponse is the top-level response wrapper.
type ProductInquiryResponse struct {
	Header Header `json:"header" binding:"required"`
	Body   []Body `json:"body" binding:"required,dive"`
}

// Header represents the response header.
type Header struct {
	ResultCode    string `json:"resultCode" binding:"required"`
	ResultMessage string `json:"resultMessage" binding:"required"`
}

// Body represents a simplified product with flattened variants.
type Body struct {
	ProductId       string `json:"productId" binding:"required"`
	ProductName     string `json:"productName" binding:"required"`
	ProductVersion  int    `json:"productVersion,omitempty"`
	ProductType     string `json:"productType" binding:"required"`
	PrimaryLanguage string `json:"primaryLanguage" binding:"required,oneof=zh-CN zh-HK en-US ko-KR ja-JP th-TH"`
	Status          string `json:"status" binding:"required,oneof=active inactive"`
	// Optional rollup (e.g., min cost across variants). Keep if you rely on them elsewhere.
	CostPrice                   string `json:"costPrice,omitempty"`
	CostPriceCurrency           string `json:"costPriceCurrency,omitempty"`
	IsRefundableAfterExpiration *bool  `json:"isRefundableAfterExpiration,omitempty"`

	// Flattened variants with price + variantItems fields promoted to top-level.
	Variants []Variant `json:"variants" binding:"required,min=1,dive"`
	// Flattened PLU map from PluDetails[].pluHash
	PluMap map[string]string `json:"pluMap,omitempty"`
}

// Variant is flattened: fields from `price{}` and `variantItems[]`
// are moved directly under Variant.
//
// Notes:
//   - Currency/SalePrice/CostPrice come from price{}.
//   - ValidityDays/IsVoucherUsed/VoucherDisplayTypeCode come from the (first) variantItems[] entry.
//   - If your source may include multiple variantItems with differing values, define
//     a deterministic rule upstream (e.g., first, max, or error).
type Variant struct {
	VariantId                   int64  `json:"variantId" binding:"required"`
	ProductId                   int64  `json:"productId" binding:"required"`
	VariantName                 string `json:"variantName" binding:"required"`
	RefundApprovalTypeCode      string `json:"refundApprovalTypeCode" binding:"required"` // e.g., DIRECT | ADMIN
	QuantityPerPerson           int64  `json:"quantityPerPerson"`
	QuantityPerPurchase         int64  `json:"quantityPerPurchase"`
	IsRefundableAfterExpiration bool   `json:"isRefundableAfterExpiration"`
	IsAvailableOnPurchaseDate   bool   `json:"isAvailableOnPurchaseDate"`
	RefundInfo                  string `json:"refundInfo,omitempty"`
	VariantStatusCode           string `json:"variantStatusCode,omitempty"`

	// Flattened from price{}
	Currency  string `json:"currency,omitempty"`
	SalePrice int64  `json:"salePrice,omitempty"`
	CostPrice int64  `json:"costPrice,omitempty"`

	// Flattened from variantItems[0]
	ValidityDays           int    `json:"validityDays,omitempty"`
	IsVoucherUsed          bool   `json:"isVoucherUsed,omitempty"`
	VoucherDisplayTypeCode string `json:"voucherDisplayTypeCode,omitempty"`

	// Keep sale period structured; flattening times would reduce clarity.
	SalePeriod SalePeriod `json:"salePeriod"`
}

// SalePeriod matches the incoming fields; keep as strings to avoid RFC3339 parsing issues at the edge.
type SalePeriod struct {
	StartDateTime string `json:"startDateTime" binding:"required,datetime=2006-01-02T15:04:05Z07:00"`
	EndDateTime   string `json:"endDateTime"   binding:"required,datetime=2006-01-02T15:04:05Z07:00"`
	Timezone      string `json:"timezone,omitempty"`
	Offset        string `json:"offset,omitempty"`
}
