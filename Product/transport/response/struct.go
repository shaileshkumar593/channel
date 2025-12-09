package response

// EncryptedResponse represents the pre-order creation response body
type EncryptedResponse struct {
	Header ResultHeader `json:"header" binding:"required"`
	Body   string       `json:"body"`
}

// ResultHeader represents the response header
type ResultHeader struct {
	ResultCode    string `json:"resultCode"`
	ResultMessage string `json:"resultMessage"`
}

type NotifyHeader struct {
	AccountId   string `json:"accountId"`
	ServiceName string `json:"serviceName"`
	RequestTime string `json:"requestTime"`
	Version     string `json:"version"`
	Sign        string `json:"sign"`
}

type SyncHeader struct {
	ContentType   string `json:"Content-Type"`
	AccountId     string `json:"AccountId"`
	Authorization string `json:"Authorization"`
	SequenceId    string `json:"SequenceId"`
}

type NotifyResponse struct {
	Header NotifyHeader `json:"header"`
	Body   string       `json:"body"`
}

type SyncResponse struct {
	Header SyncHeader `json:"header"`
	Body   string     `json:"body"`
}

type TripServerResponse struct {
	Header ResultHeader `json:"header"`
}

type InvalidSignature struct {
	Header ResultHeader `json:"header"`
}

type InvalidAccount struct {
	Header ResultHeader `json:"header"`
}

type InvalidVendorId struct {
	Header ResultHeader `json:"header"`
}

// TripErrorResponse to be used for sending error response
type TripErrorResponse struct {
	Header ResultHeader `json:"header"`
}
