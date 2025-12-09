package inventory

type SyncInventoryBody struct {
	SequenceId       string              `json:"sequenceId" validate:"required"` // channel's Batch Number
	OtaOptionId      int                 `json:"otaOptionId,omitempty"`          // Trip resource ID (optional if SupplierOptionId is provided)
	SupplierOptionId string              `json:"supplierOptionId,omitempty"`     // channel PLU (optional if OtaOptionId is provided)
	DateType         string              `json:"dateType" validate:"required"`   // Date Type
	Inventorys       []SyncInventoryNode `json:"inventorys" validate:"required"` // Inventory node array
}

// SyncInventoryNode represents the price details
type SyncInventoryNode struct {
	Date     string `json:"date,omitempty"`     // Date in yyyy-MM-dd format (required when DateType is DATE_REQUIRED)
	Quantity int    `json:"quantity,omitempty"` // quantity
}
