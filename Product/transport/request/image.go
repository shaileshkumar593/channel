package request

type ImagePayload struct {
	ID        string `json:"id"`
	ProductId int64  `json:"productId"`
	Url       string `json:"url"`
	Status    string `json:"status,omitempty"`
	ImageId   string `json:"imageId"`
}
