package cce

type UpdateInfo struct {
	AllowUpdate *bool   `json:"allowUpdate,omitempty"`
	Message     *string `json:"message,omitempty"`
}
