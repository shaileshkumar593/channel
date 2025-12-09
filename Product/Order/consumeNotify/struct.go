package consumeNotify

type OrderConsumeNotify struct {
	SequenceID      string            `json:"sequenceId" binding:"required"`      // channel’s Batch Number, Format: yyyyMMdd + 32-bit GUID
	OTAOrderID      string            `json:"otaOrderId" binding:"required"`      // Trip order number
	SupplierOrderID string            `json:"supplierOrderId" binding:"required"` // channel order number
	Items           []OrderItemDetail `json:"items" binding:"required,dive"`      // Array of order line item nodes
	Remark          string            `json:"remark,omitempty"`                   // Optional remark information
	Discount        *DiscountDetail   `json:"discount,omitempty"`                 // Preferential information node
}

// OrderItemDetail represents the details of an order line item.
type OrderItemDetail struct {
	ItemID       string              `json:"itemId" binding:"required"`                                      // Order line item number
	UseStartDate string              `json:"useStartDate,omitempty" binding:"omitempty,datetime=2006-01-02"` // Actual valid date
	UseEndDate   string              `json:"useEndDate,omitempty" binding:"omitempty,datetime=2006-01-02"`   // Actual expiry date
	Quantity     int                 `json:"quantity,omitempty" binding:"omitempty,gt=0"`                    // Total number of orders
	UseQuantity  *int                `json:"useQuantity,omitempty" binding:"omitempty,min=0"`                // Total number of consumed orders (required if consumed)
	Passengers   []ConsumedPassenger `json:"passengers,omitempty" binding:"omitempty,dive"`                  // Array of passengers for consumed orders
	Vouchers     []ConsumedVoucher   `json:"vouchers,omitempty" binding:"omitempty,dive"`                    // Array of vouchers for consumed orders
}

// ConsumedPassenger represents the passenger details for consumed orders.
type ConsumedPassenger struct {
	PassengerID string `json:"passengerId" binding:"required"` // Passenger number
}

// ConsumedVoucher represents the voucher details for consumed orders.
type ConsumedVoucher struct {
	VoucherID string `json:"voucherId" binding:"required"` // Voucher number
}

// DiscountDetail represents the discount details for the order.
type DiscountDetail struct {
	PolicyList []DiscountPolicy `json:"policyList,omitempty" binding:"omitempty,dive"` // Array of discount policy nodes
}

// DiscountPolicy represents a single station * day discount policy.
type DiscountPolicy struct {
	Date               string  `json:"date" binding:"required,datetime=2006-01-02"`  // Offer date
	Quantity           int     `json:"quantity" binding:"required,gt=0"`             // Preferential quantity
	LostAmount         float64 `json:"lostAmount" binding:"required,min=0"`          // The actual amount of loss
	LostAmountCurrency string  `json:"lostAmountCurrency" binding:"required,eq=CNY"` // Currency symbol (only "CNY" supported)
}
