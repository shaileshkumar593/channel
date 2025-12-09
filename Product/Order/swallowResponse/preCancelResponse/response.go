package preCancelResponse

import (
	"time"
)

// PreCancelResponse represents the top-level JSON structure.
type SwallowPreCancelResponse struct {
	TraceID     string  `json:"traceId"`
	Body        Body    `json:"body"`
	Page        Page    `json:"page"`
	Collection  bool    `json:"collection"`
	ContentType *string `json:"contentType"` // pointer to distinguish between null and empty string
}

// Body contains the order details.
type Body struct {
	ID                            string          `json:"id"`
	Suppliers                     string          `json:"suppliers"`
	PartnerOrderID                string          `json:"partnerOrderId"`
	PartnerOrderGroupID           string          `json:"partnerOrderGroupId"`
	OrderID                       int             `json:"orderId"`
	PartnerOrderChannelCode       string          `json:"partnerOrderChannelCode"`
	PartnerOrderChannelName       string          `json:"partnerOrderChannelName"`
	TotalSelectedVariantsQuantity int             `json:"totalSelectedVariantsQuantity"`
	OrderStatusCode               string          `json:"orderStatusCode"`
	Customer                      Customer        `json:"customer"`
	ActualCustomer                Customer        `json:"actualCustomer"`
	SelectVariants                []SelectVariant `json:"selectVariants"`
	OrderVariants                 []OrderVariant  `json:"orderVariants"`
	OrderExpired                  bool            `json:"orderExpired"`
	OodoSyncStatus                bool            `json:"oodoSyncStatus"`
	CreatedAt                     string          `json:"createdAt"`
	UpdatedAt                     string          `json:"updatedAt"`
	ErrorCode                     string          `json:"errorCode"`
	ErrorMessage                  string          `json:"errorMessage"`
}

// Customer represents customer details.
type Customer struct {
	Name  string `json:"name"`
	Tel   string `json:"tel"`
	Email string `json:"email"`
}

// SelectVariant represents a selected variant in the order.
type SelectVariant struct {
	ProductID        int    `json:"productId"`
	ProductVersion   int    `json:"productVersion"`
	VariantID        int    `json:"variantId"`
	Date             string `json:"date"`
	Time             string `json:"time"`
	Quantity         int    `json:"quantity"`
	Currency         string `json:"currency"`
	PartnerSalePrice int    `json:"partnerSalePrice"`
	CostPrice        int    `json:"costPrice"`
}

// OrderVariant represents details for each order variant.
type OrderVariant struct {
	OrderVariantID              int                `json:"orderVariantId"`
	ProductID                   int                `json:"productId"`
	ProductVersion              int                `json:"productVersion"`
	VariantID                   int                `json:"variantId"`
	VariantName                 string             `json:"variantName"`
	Date                        string             `json:"date"`
	Time                        string             `json:"time"`
	ValidityPeriod              ValidityPeriod     `json:"validityPeriod"`
	OrderVariantStatusTypeCode  string             `json:"orderVariantStatusTypeCode"`
	RefundApprovalTypeCode      string             `json:"refundApprovalTypeCode"`
	UsedRestoreDateTime         string             `json:"usedRestoreDateTime"`
	UsedRestoreDateTimeTimezone string             `json:"usedRestoreDateTimeTimezone"`
	UsedRestoreDateTimeOffset   string             `json:"usedRestoreDateTimeOffset"`
	CanceledDateTime            string             `json:"canceledDateTime"`
	CanceledDateTimeTimezone    string             `json:"canceledDateTimeTimezone"`
	CanceledDateTimeOffset      string             `json:"canceledDateTimeOffset"`
	CancelStatusCode            string             `json:"cancelStatusCode"`
	RefundInfo                  string             `json:"refundInfo"`
	OrderCancelTypeCode         string             `json:"orderCancelTypeCode"`
	CancelRejectTypeCode        string             `json:"cancelRejectTypeCode"`
	Message                     string             `json:"message"`
	CancelFailReasonCode        string             `json:"cancelFailReasonCode"`
	OrderVariantItems           []OrderVariantItem `json:"orderVariantItems"`
	ReconciliationByDate        []Reconciliation   `json:"reconciliationByDate"`
	ForceCancelTypeCode         string             `json:"forceCancelTypeCode"`
	CancelVariantSync           bool               `json:"cancelVariantSync"`
}

// ValidityPeriod defines the validity period for a variant or voucher.
type ValidityPeriod struct {
	StartDateTime time.Time `json:"startDateTime"`
	EndDateTime   time.Time `json:"endDateTime"`
	Timezone      string    `json:"timezone"`
	Offset        string    `json:"offset"`
}

// OrderVariantItem represents an item within an order variant.
type OrderVariantItem struct {
	OrderVariantItemID   int            `json:"orderVariantItemId"`
	OrderVariantItemName string         `json:"orderVariantItemName"`
	ValidityPeriod       ValidityPeriod `json:"validityPeriod"`
	Voucher              Voucher        `json:"voucher"`
}

// Voucher contains voucher information for an order variant item.
type Voucher struct {
	VoucherProvideStatusCode string `json:"voucherProvideStatusCode"`
	VoucherCode              string `json:"voucherCode"`
	VoucherDisplayTypeCode   string `json:"voucherDisplayTypeCode"`
	VoucherSync              bool   `json:"voucherSync"`
}

// Reconciliation represents the reconciliation details by date.
type Reconciliation struct {
	ReconciliationDate       string `json:"reconciliationDate"`
	ReconcileOrderStatusCode string `json:"reconcileOrderStatusCode"`
}

// Page contains pagination information.
type Page struct {
	Number            int `json:"number"`
	Size              int `json:"size"`
	TotalPageCount    int `json:"totalPageCount"`
	TotalElementCount int `json:"totalElementCount"`
}
