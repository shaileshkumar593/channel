package payment

type SwallowPrePaymentResponse struct {
	TraceID     string `json:"traceId"`
	Body        Body   `json:"body"`
	Page        Page   `json:"page"`
	Collection  bool   `json:"collection"`
	ContentType string `json:"contentType"`
}

type Body struct {
	Items            OrderItems `json:"items"`
	Order            Order      `json:"order"`
	DuplicateMessage string     `json:"message,omitempty"`
	ErrorCode        string     `json:"errorCode,omitempty"`
	ErrorMessage     string     `json:"errorMessage,omitempty"`
}

type OrderItems struct {
	ID        string `json:"id"`
	OrderID   int    `json:"orderId"`
	Items     []Item `json:"items"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type Item struct {
	ItemID string `json:"itemId"`
	PLU    string `json:"plu"`
}

type Order struct {
	ID                            string         `json:"id"`
	Suppliers                     string         `json:"suppliers"`
	PartnerOrderID                string         `json:"partnerOrderId"`
	PartnerOrderGroupID           string         `json:"partnerOrderGroupId"`
	OrderID                       int            `json:"orderId"`
	PartnerOrderChannelCode       string         `json:"partnerOrderChannelCode"`
	PartnerOrderChannelName       string         `json:"partnerOrderChannelName"`
	TotalSelectedVariantsQuantity int            `json:"totalSelectedVariantsQuantity"`
	OrderStatusCode               string         `json:"orderStatusCode"`
	Customer                      Customer       `json:"customer"`
	ActualCustomer                Customer       `json:"actualCustomer"`
	SelectVariants                []Variant      `json:"selectVariants"`
	OrderVariants                 []OrderVariant `json:"orderVariants"`
	OrderExpired                  bool           `json:"orderExpired"`
	CreatedAt                     string         `json:"createdAt"`
	UpdatedAt                     string         `json:"updatedAt"`
}

type Variant struct {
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

type OrderVariant struct {
	OrderVariantID       int                `json:"orderVariantId"`
	ProductID            int                `json:"productId"`
	ProductVersion       int                `json:"productVersion"`
	VariantID            int                `json:"variantId"`
	VariantName          string             `json:"variantName"`
	Date                 string             `json:"date"`
	Time                 string             `json:"time"`
	ValidityPeriod       ValidityPeriod     `json:"validityPeriod"`
	OrderVariantStatus   string             `json:"orderVariantStatusTypeCode"`
	RefundApprovalType   string             `json:"refundApprovalTypeCode"`
	OrderVariantItems    []OrderVariantItem `json:"orderVariantItems"`
	ReconciliationByDate []Reconciliation   `json:"reconciliationByDate"`
	ForceCancelTypeCode  string             `json:"forceCancelTypeCode"`
}

type OrderVariantItem struct {
	OrderVariantItemID   int            `json:"orderVariantItemId"`
	OrderVariantItemName string         `json:"orderVariantItemName"`
	ValidityPeriod       ValidityPeriod `json:"validityPeriod"`
	Voucher              Voucher        `json:"voucher"`
}

type ValidityPeriod struct {
	StartDateTime string `json:"startDateTime"`
	EndDateTime   string `json:"endDateTime"`
	Timezone      string `json:"timezone"`
	Offset        string `json:"offset"`
}

type Voucher struct {
	VoucherProvideStatusCode string `json:"voucherProvideStatusCode"`
	VoucherCode              string `json:"voucherCode"`
	VoucherDisplayTypeCode   string `json:"voucherDisplayTypeCode"`
}

type Reconciliation struct {
	ReconciliationDate       string `json:"reconciliationDate"`
	ReconcileOrderStatusCode string `json:"reconcileOrderStatusCode"`
}

type Customer struct {
	Name  string `json:"name"`
	Tel   string `json:"tel"`
	Email string `json:"email"`
}

type Page struct {
	Number            int `json:"number"`
	Size              int `json:"size"`
	TotalPageCount    int `json:"totalPageCount"`
	TotalElementCount int `json:"totalElementCount"`
}
