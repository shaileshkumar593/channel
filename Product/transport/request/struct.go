package request

import (
	"encoding/json"
)

// IncomingRequest represents the full incoming request structure.
type IncomingRequest struct {
	Header        IncomingHeader `json:"header" binding:"required"`
	EncryptedBody string         `json:"body" binding:"required"`
}

// IncomingHeader represents the request header
type IncomingHeader struct {
	AccountID   string `json:"accountId" binding:"required"`
	ServiceName string `json:"serviceName" binding:"required"`
	RequestTime string `json:"requestTime" binding:"required"`
	Version     string `json:"version" binding:"required"`
	Sign        string `json:"sign" binding:"required"`
}

type SwallowRequest struct {
	Header        SwallowHeader `json:"header" binding:"required"`
	DecryptedBody string        `json:"body" binding:"required"`
}

type SwallowHeader struct {
	ServiceName string `json:"serviceName" binding:"required"`
	RequestTime string `json:"requestTime" binding:"required"`
}

type NotifyRequest struct {
	Message       string   `json:"message"`
	SequenceIdGen string   `json:"sequenceIdGen"`
	TripResp      TripResp `json:"TripResp"`
}

type TripResp struct {
	Items ItemDetail  `json:"items"`
	Order OrderDetail `json:"order"`
}

type ItemDetail struct {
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
type OrderDetail struct {
	ID                            string         `json:"id"`
	PartnerOrderId                string         `json:"partnerOrderId"`
	PartnerOrderGroupId           string         `json:"partnerOrderGroupId"`
	OrderId                       int64          `json:"orderId"`
	PartnerOrderChannelCode       string         `json:"partnerOrderChannelCode"`
	PartnerOrderChannelName       string         `json:"partnerOrderChannelName"`
	TotalSelectedVariantsQuantity int            `json:"totalSelectedVariantsQuantity"`
	OrderStatusCode               string         `json:"orderStatusCode"`
	Customer                      CustomerDetail `json:"customer"`
	ActualCustomer                CustomerDetail `json:"actualCustomer"`
	SelectVariants                []Variant      `json:"selectVariants"`
	OrderVariants                 []OrderVariant `json:"orderVariants"`
	CreatedAt                     string         `json:"createdAt"`
	UpdatedAt                     string         `json:"updatedAt"`
}

type CustomerDetail struct {
	Name  string `json:"name"`
	Tel   string `json:"tel"`
	Email string `json:"email"`
}

type Variant struct {
	ProductId        int64   `json:"productId"`
	ProductVersion   int     `json:"productVersion"`
	VariantId        int64   `json:"variantId"`
	Date             string  `json:"date"`
	Time             string  `json:"time"`
	Quantity         int     `json:"quantity"`
	Currency         string  `json:"currency"`
	PartnerSalePrice float64 `json:"partnerSalePrice"`
	CostPrice        float64 `json:"costPrice"`
}

type OrderVariant struct {
	OrderVariantId              int64              `json:"orderVariantId"`
	ProductId                   int64              `json:"productId"`
	ProductVersion              int                `json:"productVersion"`
	VariantId                   int64              `json:"variantId"`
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
}

type ValidityPeriod struct {
	StartDateTime string `json:"startDateTime"`
	EndDateTime   string `json:"endDateTime"`
	Timezone      string `json:"timezone"`
	Offset        string `json:"offset"`
}

type OrderVariantItem struct {
	OrderVariantItemId   int64          `json:"orderVariantItemId"`
	OrderVariantItemName string         `json:"orderVariantItemName"`
	ValidityPeriod       ValidityPeriod `json:"validityPeriod"`
	Voucher              Voucher        `json:"voucher"`
}

type Voucher struct {
	VoucherProvideStatusCode string `json:"voucherProvideStatusCode"`
	VoucherCode              string `json:"voucherCode"`
	VoucherDisplayTypeCode   string `json:"voucherDisplayTypeCode"`
	PdfUrl                   string `json:"voucherPdfUrl"`
}

type Reconciliation struct {
	ReconciliationDate       string `json:"reconciliationDate"`
	ReconcileOrderStatusCode string `json:"reconcileOrderStatusCode"`
}

type SyncPriceInventories struct {
	Message string        `json:"message"`
	Data    []Inventories `json:"data"`
}
type Inventories struct {
	VariantInventories []InventoryDetail `json:"variantInventories"`
}
type InventoryDetail struct {
	ProductID                  int64                      `json:"productId"`
	ProductVersion             int32                      `json:"productVersion"`
	VariantID                  int64                      `json:"variantId"`
	InventoryTypeCode          string                     `json:"inventoryTypeCode"`
	QuantityPerPerson          int                        `json:"quantityPerPerson"`
	QuantityPerPurchase        int                        `json:"quantityPerPurchase"`
	Quantity                   int                        `json:"quantity"`
	IsSchedule                 bool                       `json:"isSchedule,omitempty" ` // Is Schedule
	IsRound                    bool                       `json:"isRound,omitempty"`
	Price                      VariantPrice               `json:"price"`
	VariantScheduleInventories []VariantScheduleInventory `json:"variantScheduleInventories,omitempty"`
}

type VariantScheduleInventory struct {
	Date                    string                  `json:"date"`
	Quantity                int                     `json:"quantity"`
	VariantRoundInventories []VariantRoundInventory `json:"variantRoundInventories,omitempty"`
}
type VariantRoundInventory struct {
	Time     string `json:"time"`
	Quantity int    `json:"quantity"`
}

type VariantPrice struct {
	Currency          string  `json:"currency"`
	RetailPrice       float64 `json:"retailPrice,omitempty"`
	DiscountSalePrice float64 `json:"discountSalePrice"`
	SalePrice         float64 `json:"salePrice"`
	CostPrice         float64 `json:"costPrice"`
}

type ContentSyncRequest struct {
	Message string          `json:"message" binding:"required"`
	Data    json.RawMessage `json:"data" binding:"required"`
}

type TripMessageForSync struct {
	Message string              `json:"message" validate:"required,oneof='image' product' 'package'"`
	Status  []ContentSyncStatus `json:"status"`
}

type ContentSyncStatus struct {
	SupplierProductId string `json:"supplierProductId"`
	SyncStatus        string `json:"syncStatus" validate:"required,oneof='Sync' 'NotSync'"`
}
