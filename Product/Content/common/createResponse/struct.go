package createResponse

type SwallowContentResponse struct {
	Message string              `json:"message" validate:"required,oneof='product' 'package'"`
	Status  []ContentSyncStatus `json:"status"`
}

type ContentSyncStatus struct {
	SupplierProductId string `json:"supplierProductId"`
	SyncStatus        string `json:"syncStatus" validate:"required,oneof='Sync' 'NotSync'"`
}
