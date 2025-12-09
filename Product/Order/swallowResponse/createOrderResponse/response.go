package createOrderResponse

type SwallowOrderResponse struct {
	Body       SwallowOrderBody `json:"body"`
	StatusCode int              `json:"statusCode"`
}

type SwallowOrderBody struct {
	PLU          map[string]string `json:"PLU"`
	Order        OrderDetails      `json:"order"`
	ErrorCode    string            `json:"errorCode"`
	ErrorMessage string            `json:"errorMessage"`
}

type OrderDetails struct {
	ID                       string          `json:"id"`
	Suppliers                string          `json:"suppliers"`
	PartnerOrderID           string          `json:"partnerOrderId"`
	PartnerOrderGroupID      string          `json:"partnerOrderGroupId"`
	OrderID                  int64           `json:"orderId"`
	PartnerOrderChannelCode  string          `json:"partnerOrderChannelCode"`
	PartnerOrderChannelName  string          `json:"partnerOrderChannelName"`
	OrderStatusCode          string          `json:"orderStatusCode"`
	TotalSelectedVariantsQty int             `json:"totalSelectedVariantsQuantity"`
	Customer                 CustomerInfo    `json:"customer"`
	ActualCustomer           CustomerInfo    `json:"actualCustomer"`
	OrderExpired             bool            `json:"orderExpired"`
	CreatedAt                string          `json:"createdAt"`
	UpdatedAt                string          `json:"updatedAt"`
	OodoSyncStatus           bool            `json:"oodoSyncStatus"`
	SelectVariants           []SelectVariant `json:"selectVariants"`
	OrderVariants            []OrderVariant  `json:"orderVariants"`
}

type CustomerInfo struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Tel   string `json:"tel"`
}

type SelectVariant struct {
	ProductID        int64  `json:"productId"`
	ProductVersion   int    `json:"productVersion"`
	VariantID        int64  `json:"variantId"`
	Date             string `json:"date"`
	Time             string `json:"time"`
	Currency         string `json:"currency"`
	CostPrice        int    `json:"costPrice"`
	PartnerSalePrice int    `json:"partnerSalePrice"`
	Quantity         int    `json:"quantity"`
}

type OrderVariant struct {
	OrderVariantID              int64               `json:"orderVariantId"`
	ProductID                   int64               `json:"productId"`
	ProductVersion              int                 `json:"productVersion"`
	VariantID                   int64               `json:"variantId"`
	VariantName                 string              `json:"variantName"`
	Date                        string              `json:"date"`
	Time                        string              `json:"time"`
	OrderVariantStatusTypeCode  string              `json:"orderVariantStatusTypeCode"`
	CancelStatusCode            string              `json:"cancelStatusCode"`
	CancelFailReasonCode        string              `json:"cancelFailReasonCode"`
	CancelRejectTypeCode        string              `json:"cancelRejectTypeCode"`
	CancelVariantSync           bool                `json:"cancelVariantSync"`
	OrderCancelTypeCode         string              `json:"orderCancelTypeCode"`
	ForceCancelTypeCode         string              `json:"forceCancelTypeCode"`
	Message                     string              `json:"message"`
	RefundInfo                  string              `json:"refundInfo"`
	RefundApprovalTypeCode      string              `json:"refundApprovalTypeCode"`
	UsedRestoreDateTime         string              `json:"usedRestoreDateTime"`
	UsedRestoreDateTimeOffset   string              `json:"usedRestoreDateTimeOffset"`
	UsedRestoreDateTimeTimezone string              `json:"usedRestoreDateTimeTimezone"`
	CanceledDateTime            string              `json:"canceledDateTime"`
	CanceledDateTimeOffset      string              `json:"canceledDateTimeOffset"`
	CanceledDateTimeTimezone    string              `json:"canceledDateTimeTimezone"`
	ValidityPeriod              ValidityPeriod      `json:"validityPeriod"`
	ReconciliationByDate        []ReconciliationDay `json:"reconciliationByDate"`
	OrderVariantItems           []OrderVariantItem  `json:"orderVariantItems"`
}

type OrderVariantItem struct {
	OrderVariantItemID   int64          `json:"orderVariantItemId"`
	OrderVariantItemName string         `json:"orderVariantItemName"`
	ValidityPeriod       ValidityPeriod `json:"validityPeriod"`
	Voucher              VoucherInfo    `json:"voucher"`
}

type VoucherInfo struct {
	VoucherCode              string `json:"voucherCode"`
	VoucherDisplayTypeCode   string `json:"voucherDisplayTypeCode"`
	VoucherProvideStatusCode string `json:"voucherProvideStatusCode"`
	VoucherSync              bool   `json:"voucherSync"`
}

type ValidityPeriod struct {
	StartDateTime string `json:"startDateTime"`
	EndDateTime   string `json:"endDateTime"`
	Timezone      string `json:"timezone"`
	Offset        string `json:"offset"`
}

type ReconciliationDay struct {
	ReconcileOrderStatusCode string `json:"reconcileOrderStatusCode"`
	ReconciliationDate       string `json:"reconciliationDate"`
}
