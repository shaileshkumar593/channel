package image

// UploadImage represents the request body for uploading an image
type UploadImage struct {
	ImageURL string `json:"imageUrl" binding:"required,max=1000"` // maximum 1000 characters
}
