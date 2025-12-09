package preOrderCancelResponse

type PreOrderCancel struct {
	Header ResponseHeader `json:"header" binding:"required"`
}

type ResponseHeader struct {
	ResultCode    string `json:"resultCode"`
	ResultMessage string `json:"resultMessage"`
}
