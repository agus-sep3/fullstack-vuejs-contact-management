package model

// WebResponse represents a web response
type WebResponse struct {
	Data   interface{} `json:"data,omitempty"`
	Errors string      `json:"errors,omitempty"`
	Paging *Paging     `json:"paging,omitempty"`
}