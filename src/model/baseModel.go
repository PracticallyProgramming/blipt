package model

type HttpResponse struct {
	Status   string      `json:"status"`
	ErrorMsg string      `json:"errorMsg,omitempty"`
	Payload  interface{} `json:"payload,omitempty"`
}
