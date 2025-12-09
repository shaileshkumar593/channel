package ProductList

type QueryProduct struct {
	Type      int    `json:"type" binding:"required" oneOf:"1 2"`
	ProductId string `json:"productId,omitempty"`
}
