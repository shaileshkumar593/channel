package imageResponse

type TripImageResponse struct {
	Header ResultHeader `json:"header"`
	Data   ImageData    `json:"data"`
}

type ImageData struct {
	TripImageID string `json:"tripImageId" binding:"required"` // Trip.com image ID
}

type ResultHeader struct {
	ResultCode    string `json:"resultCode"`
	ResultMessage string `json:"resultMessage"`
}

type ResponseToSwallow struct {
	Body []SwallowImageData `json:"body"`
}

type SwallowImageData struct {
	ID        string `json:"id"`
	ProductId int64  `json:"productId"`
	Url       string `json:"url"`
	Status    string `json:"status,omitempty"`
	ImageId   string `json:"imageId"`
}
